package app

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/ninoleto/rf433-button-manager/internal/receiver"
)

// Private to this process. No changes to Config, button identities, or SQLite.
const sensorLimit = 32
const historyLimit = 144

type sensorPoint struct {
	At        time.Time `json:"at"`
	C         *float64  `json:"temperature_C,omitempty"`
	RH        *int      `json:"humidity,omitempty"`
	Wind      *float64  `json:"wind_avg_km_h,omitempty"`
	Gust      *float64  `json:"wind_max_km_h,omitempty"`
	Direction *float64  `json:"wind_dir_deg,omitempty"`
	Rain      *float64  `json:"rain_mm,omitempty"`
	Pressure  *float64  `json:"pressure_hPa,omitempty"`
	Light     *float64  `json:"light_lux,omitempty"`
	UV        *float64  `json:"uvi,omitempty"`
	Moisture  *float64  `json:"moisture,omitempty"`
	Dew       *float64  `json:"dew_point_C,omitempty"`
}

type sensorReading struct {
	sensorPoint
	Model     string                 `json:"model"`
	ID        uint32                 `json:"id"`
	Channel   uint8                  `json:"channel"`
	BatteryOK *bool                  `json:"battery_ok,omitempty"`
	Levels    *receiver.SignalLevels `json:"levels,omitempty"`
	Source    string                 `json:"source"`
}

type sensorSeries struct {
	sensorReading
	First   time.Time     `json:"first_seen"`
	Count   uint64        `json:"count"`
	History []sensorPoint `json:"history,omitempty"`
	Stale   bool          `json:"stale"`
}

// A type or unit is never inferred from an arbitrary number. Only explicitly
// named fields qualify. Receiver timestamps and derived values are local.
func decodeSensor(raw []byte) (sensorReading, bool) {
	var v struct {
		sensorPoint
		Model   string   `json:"model"`
		ID      *uint32  `json:"id"`
		Channel uint8    `json:"channel"`
		Battery *uint8   `json:"battery_ok"`
		F       *float64 `json:"temperature_F"`
		WindMS  *float64 `json:"wind_avg_m_s"`
		GustMS  *float64 `json:"wind_max_m_s"`
	}
	var fields map[string]json.RawMessage
	if len(raw) > 4096 || json.Unmarshal(raw, &v) != nil || v.ID == nil || !validModel(v.Model) ||
		json.Unmarshal(raw, &fields) != nil || v.Battery != nil && *v.Battery > 1 {
		return sensorReading{}, false
	}
	for _, k := range []string{"command", "cmd", "button", "code", "codes", "action", "state", "data"} {
		if fields[k] != nil {
			return sensorReading{}, false
		}
	}
	// Some supported remotes use button1, button2 etc. in mixed reports.
	for key := range fields {
		if strings.HasPrefix(key, "button") {
			return sensorReading{}, false
		}
	}
	convert := func(value, other *float64, offset, scale float64) *float64 {
		if value == nil && other != nil {
			f := math.Round((*other-offset)*scale*10) / 10
			return &f
		}
		return value
	}
	v.C = convert(v.C, v.F, 32, 5.0/9)
	v.Wind = convert(v.Wind, v.WindMS, 0, 3.6)
	v.Gust = convert(v.Gust, v.GustMS, 0, 3.6)
	v.Dew = nil
	if v.C == nil && v.RH == nil && v.Wind == nil && v.Gust == nil && v.Direction == nil && v.Rain == nil &&
		v.Pressure == nil && v.UV == nil && v.Light == nil && v.Moisture == nil {
		return sensorReading{}, false
	}
	outside := func(x *float64, low, high float64) bool { return x != nil && (*x < low || *x > high) }
	if outside(v.C, -80, 120) || v.RH != nil && (*v.RH < 0 || *v.RH > 100) ||
		outside(v.Wind, 0, 500) || outside(v.Gust, 0, 500) || outside(v.Direction, 0, 360) ||
		outside(v.Rain, 0, 1000000) || outside(v.Pressure, 100, 1200) || outside(v.Light, 0, 500000) ||
		outside(v.UV, 0, 50) || outside(v.Moisture, 0, 100) {
		return sensorReading{}, false
	}
	switch v.Model {
	case "Nexus-T", "Nexus-TH":
		if *v.ID > 255 || v.Channel < 1 || v.Channel > 3 || v.Battery == nil || v.C == nil ||
			outside(v.C, -50, 100) || (v.Model == "Nexus-TH") != (v.RH != nil) || v.RH != nil && *v.RH == 0 {
			return sensorReading{}, false
		}
	case "Emax-EM3551H":
		if *v.ID > 4095 || v.Channel != 4 || v.C == nil || v.RH == nil || v.Battery == nil {
			return sensorReading{}, false
		}
	}
	if v.C != nil && v.RH != nil && *v.RH > 0 && !outside(v.C, -45, 60) {
		temp := *v.C
		gamma := math.Log(float64(*v.RH)/100) + 17.62*temp/(243.12+temp)
		dew := math.Round(10*243.12*gamma/(17.62-gamma)) / 10
		v.Dew = &dew
	}
	var battery *bool
	if v.Battery != nil {
		ok := *v.Battery == 1
		battery = &ok
	}
	return sensorReading{
		sensorPoint: v.sensorPoint,
		Model:       v.Model,
		ID:          *v.ID,
		Channel:     v.Channel,
		BatteryOK:   battery,
		Levels:      receiver.ParseSignalLevels(raw),
		Source:      "rtl_433",
	}, true
}

func (v sensorReading) key() string { return fmt.Sprintf("%s-%d-%d", v.Model, v.ID, v.Channel) }

func (a *App) observeSensorLocked(v sensorReading) {
	if a.closed || a.demo || a.learning != nil || a.captureSuppressed || a.receiverGeneration != a.receiverApplied {
		return
	}
	if a.sensors == nil {
		a.sensors = make(map[string]*sensorSeries)
	}
	now := a.now().UTC()
	key := v.key()
	s := a.sensors[key]
	if s != nil && now.Sub(s.At) >= 24*time.Hour {
		*s = sensorSeries{First: now}
	}
	if s == nil {
		if len(a.sensors) >= sensorLimit {
			var oldest string
			for k, item := range a.sensors {
				if oldest == "" || item.At.Before(a.sensors[oldest].At) {
					oldest = k
				}
			}
			delete(a.sensors, oldest)
		}
		s = &sensorSeries{First: now}
		a.sensors[key] = s
	}
	// The same burst may arrive as native JSON and as a pulse dump in either
	// order. Never let a pulse estimate replace a recent native reading.
	if s.Source == "rtl_433" && v.Source != s.Source && now.Sub(s.At) < 10*time.Minute {
		return
	}
	if s.Source != "" && v.Source != s.Source {
		// Avoid plotting estimates as native history, even after long gaps.
		*s = sensorSeries{First: now}
	}
	v.At = now
	if s.Count == 0 || now.Sub(s.At) >= time.Second || now.Before(s.At) {
		s.Count++
	}
	s.sensorReading = v
	s.Stale = false
	n := len(s.History)
	switch {
	case n > 0 && now.Before(s.History[n-1].At):
		s.History = []sensorPoint{v.sensorPoint}
	case n > 0 && now.Truncate(10*time.Minute).Equal(s.History[n-1].At.Truncate(10*time.Minute)):
		s.History[n-1] = v.sensorPoint
	default:
		if n == historyLimit {
			s.History = s.History[1:]
		}
		s.History = append(s.History, v.sensorPoint)
	}
}

// Snapshot under the receiver lock, then encode after releasing it.
func (a *App) sensorSnapshot(history bool) map[string]sensorSeries {
	a.mu.Lock()
	defer a.mu.Unlock()
	now := a.now().UTC()
	result := make(map[string]sensorSeries, len(a.sensors))
	for key, saved := range a.sensors {
		if now.Sub(saved.At) >= 24*time.Hour {
			continue
		}
		s := *saved
		s.Stale = s.Stale || now.Before(s.At) || now.Sub(s.At) >= 10*time.Minute || a.receiver.State != "connected"
		s.History = nil
		if history {
			for _, point := range saved.History {
				if now.Sub(point.At) < 24*time.Hour {
					s.History = append(s.History, point)
				}
			}
		} else if s.Source != "rtl_433" || s.Model != "Nexus-T" && s.Model != "Nexus-TH" {
			continue
		}
		if !history {
			// Keep the original read-only Nexus API limited to its original fields.
			s.sensorPoint = sensorPoint{At: s.At, C: s.C, RH: s.RH}
		}
		result[key] = s
	}
	return result
}
