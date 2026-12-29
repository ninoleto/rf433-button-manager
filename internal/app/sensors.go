package app

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/ninoleto/rf433-button-manager/internal/receiver"
)

// Private to this process. No changes to Config, button identities, or SQLite.
const sensorLimit = 32
const historyLimit = 144

type sensorPoint struct {
	At time.Time `json:"at"`
	C  float64   `json:"temperature_C"`
	RH *int      `json:"humidity,omitempty"`
}

type sensorReading struct {
	sensorPoint
	Model     string                 `json:"model"`
	ID        uint8                  `json:"id"`
	Channel   uint8                  `json:"channel"`
	BatteryOK bool                   `json:"battery_ok"`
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

// Only accept explicit supported rtl_433 models with their expected fields.
// Generic button codes and inspection reports are never interpreted as JSON telemetry.
func decodeSensor(raw []byte) (sensorReading, bool) {
	var v struct {
		Model   string   `json:"model"`
		ID      *uint8   `json:"id"`
		Channel uint8    `json:"channel"`
		Battery *uint8   `json:"battery_ok"`
		Temp    *float64 `json:"temperature_C"`
		RH      *int     `json:"humidity"`
	}
	if len(raw) > 4096 || json.Unmarshal(raw, &v) != nil || v.ID == nil || v.Battery == nil || *v.Battery > 1 ||
		v.Channel < 1 || v.Channel > 3 || v.Temp == nil || *v.Temp < -50 || *v.Temp > 100 {
		return sensorReading{}, false
	}
	switch v.Model {
	case "Nexus-T":
		if v.RH != nil {
			return sensorReading{}, false
		}
	case "Nexus-TH":
		if v.RH == nil || *v.RH < 1 || *v.RH > 100 {
			return sensorReading{}, false
		}
	default:
		return sensorReading{}, false
	}
	return sensorReading{
		sensorPoint: sensorPoint{C: *v.Temp, RH: v.RH},
		Model:       v.Model,
		ID:          *v.ID,
		Channel:     v.Channel,
		BatteryOK:   *v.Battery == 1,
		Levels:      receiver.ParseSignalLevels(raw),
		Source:      "rtl_433",
	}, true
}

func (a *App) observeSensorLocked(v sensorReading) {
	if a.closed || a.demo || a.learning != nil || a.captureSuppressed || a.receiverGeneration != a.receiverApplied {
		return
	}
	if a.sensors == nil {
		a.sensors = make(map[string]*sensorSeries)
	}
	now := a.now().UTC()
	key := fmt.Sprintf("%s-%d-%d", v.Model, v.ID, v.Channel)
	s := a.sensors[key]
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
		s.Stale = now.Before(s.At) || now.Sub(s.At) >= 10*time.Minute || a.receiver.State != "connected"
		s.History = nil
		if history {
			for _, point := range saved.History {
				if now.Sub(point.At) < 24*time.Hour {
					s.History = append(s.History, point)
				}
			}
		} else if s.Source != "rtl_433" {
			continue
		}
		result[key] = s
	}
	return result
}
