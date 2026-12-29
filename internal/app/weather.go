package app

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"time"
)

// Sensor selections and the read-only credential are independent of Config,
// the legacy Nexus token, and the database understood by older executables.
type weatherStation struct {
	Key    string   `json:"key"`
	Fields []string `json:"fields"`
}

type weatherSettings struct {
	path     string
	Hash     string                    `json:"hash"`
	Stations map[string]weatherStation `json:"stations"`
}

var aliasPattern = regexp.MustCompile(`^[a-z][a-z0-9_]{0,30}$`)

func weatherFields(v sensorReading) map[string]any {
	out := make(map[string]any)
	data, _ := json.Marshal(v.sensorPoint)
	_ = json.Unmarshal(data, &out)
	delete(out, "at")
	delete(out, "measurements")
	for key, value := range v.Extra {
		out[key] = value
	}
	if v.BatteryOK != nil {
		out["battery_ok"] = *v.BatteryOK
	}
	if v.Levels != nil {
		if v.Levels.RSSI != nil {
			out["rssi_dbfs"] = *v.Levels.RSSI
		}
		if v.Levels.SNR != nil {
			out["snr_db"] = *v.Levels.SNR
		}
	}
	return out
}

func (a *App) OpenWeather(dir string) error {
	path := filepath.Join(dir, "weather-settings.json")
	cfg := weatherSettings{path: path, Stations: make(map[string]weatherStation)}
	info, err := os.Lstat(path)
	if !os.IsNotExist(err) {
		if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 || info.Size() > 65536 {
			return errors.New("expected a private, regular sensor settings file")
		}
		raw, err := os.ReadFile(path)
		if err != nil || json.Unmarshal(raw, &cfg) != nil || len(cfg.Stations) > sensorLimit || cfg.Stations == nil {
			return errors.New("cannot load sensor settings")
		}
		if hash, err := hex.DecodeString(cfg.Hash); err != nil || cfg.Hash != "" && len(hash) != sha256.Size {
			return errors.New("invalid sensor credential")
		}
		for alias, station := range cfg.Stations {
			if !aliasPattern.MatchString(alias) || station.Key == "" || len(station.Fields) == 0 || len(station.Fields) > 20 {
				return errors.New("invalid sensor selection")
			}
		}
	}
	a.weather = cfg
	return nil
}

func (a *App) saveWeatherLocked(next weatherSettings) error {
	if a.closed || a.demo || next.path == "" {
		return errors.New("sensor settings unavailable")
	}
	f, err := os.CreateTemp(filepath.Dir(next.path), ".weather-*")
	if err != nil {
		return errors.New("cannot create private sensor settings")
	}
	defer os.Remove(f.Name())
	err = json.NewEncoder(f).Encode(next)
	if err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err != nil || closeErr != nil || os.Rename(f.Name(), next.path) != nil {
		return errors.New("could not save sensor settings")
	}
	a.weather = next
	return nil
}

func (a *App) setStation(alias string, s weatherStation, remove bool) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if !aliasPattern.MatchString(alias) {
		return errors.New("use a lowercase name starting with a letter, up to 31 characters")
	}
	next := a.weather
	next.Stations = make(map[string]weatherStation)
	for name, current := range a.weather.Stations {
		if name != alias {
			next.Stations[name] = current
		}
	}
	if !remove {
		v := a.sensors[s.Key]
		if v == nil || v.Source != "rtl_433" || a.now().Sub(v.At) >= 24*time.Hour {
			return errors.New("choose a decoded sensor from the last 24 hours")
		}
		if len(next.Stations) >= sensorLimit || len(s.Fields) == 0 || len(s.Fields) > 20 {
			return errors.New("choose readings for up to 32 exports")
		}
		values := weatherFields(v.sensorReading)
		for i, field := range s.Fields {
			if _, ok := values[field]; !ok || slices.Contains(s.Fields[:i], field) {
				return errors.New("choose distinct measurements currently reported by this sensor")
			}
		}
		next.Stations[alias] = s
	}
	return a.saveWeatherLocked(next)
}

func (a *App) changeWeatherToken(revoke bool) (string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	next := a.weather
	next.Hash = ""
	token := ""
	if !revoke {
		var buf [32]byte
		if _, err := rand.Read(buf[:]); err != nil {
			return "", errors.New("cannot generate a sensor credential")
		}
		token = hex.EncodeToString(buf[:])
		hash := sha256.Sum256([]byte(token))
		next.Hash = hex.EncodeToString(hash[:])
	}
	if err := a.saveWeatherLocked(next); err != nil {
		return "", err
	}
	return token, nil
}

func (a *App) weatherReader(r *http.Request, token string) bool {
	if r.Method != http.MethodGet || r.URL.Path != "/api/weather" || r.URL.RawQuery != "" || len(token) != 64 {
		return false
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	hash := sha256.Sum256([]byte(token))
	return subtle.ConstantTimeCompare([]byte(hex.EncodeToString(hash[:])), []byte(a.weather.Hash)) == 1
}

func (a *App) weatherFeed() map[string]any {
	a.mu.Lock()
	defer a.mu.Unlock()
	out := make(map[string]any)
	now := a.now()
	for alias, s := range a.weather.Stations {
		entry := map[string]any{"stale": true}
		out[alias] = entry
		v := a.sensors[s.Key]
		if v == nil || v.Stale || v.Source != "rtl_433" || a.receiver.State != "connected" ||
			now.Before(v.At) || now.Sub(v.At) >= 10*time.Minute {
			continue
		}
		entry["at"], entry["stale"] = v.At, false
		values := weatherFields(v.sensorReading)
		for _, k := range s.Fields {
			if value, ok := values[k]; ok {
				entry[k] = value
			}
		}
	}
	return out
}
