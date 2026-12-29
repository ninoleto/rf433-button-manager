package app

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/ninoleto/rf433-button-manager/internal/receiver"
)

var modelLabel = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_. +()/:-]{0,62}$`)

func validModel(model string) bool { return modelLabel.MatchString(model) }

type discoveredDevice struct {
	Model   string                 `json:"model"`
	ID      string                 `json:"id,omitempty"`
	Channel string                 `json:"channel,omitempty"`
	Key     string                 `json:"sensor,omitempty"`
	First   time.Time              `json:"first"`
	Last    time.Time              `json:"last"`
	Reports uint64                 `json:"reports"`
	Levels  *receiver.SignalLevels `json:"levels,omitempty"`
}

func discoveryPart(raw json.RawMessage) string {
	s := strings.Trim(string(raw), `"`)
	if len(s) <= 24 && modelLabel.MatchString(s) {
		return s
	}
	return ""
}

// An entry without an ID is a protocol group, not a unique device. Never
// derive identities from command payloads or treat inventory as learned codes.
func (a *App) discoverLocked(raw []byte, model string, v sensorReading, weather bool) {
	if a.closed || a.demo || a.learning != nil || a.captureSuppressed || a.receiverGeneration != a.receiverApplied || len(raw) > 8192 {
		return
	}
	var id struct {
		ID      json.RawMessage `json:"id"`
		Channel json.RawMessage `json:"channel"`
	}
	if json.Unmarshal(raw, &id) != nil {
		return
	}
	now := a.now().UTC()
	device, channel := discoveryPart(id.ID), discoveryPart(id.Channel)
	key := fmt.Sprintf("%s|%s|%s", model, device, channel)
	if len(id.ID) > 0 && id.ID[0] == '"' {
		key += "|text"
	}
	if a.discovery == nil {
		a.discovery = make(map[string]discoveredDevice)
	}
	d, exists := a.discovery[key]
	if !exists && len(a.discovery) >= 128 {
		var oldest string
		for k, item := range a.discovery {
			if oldest == "" || item.Last.Before(a.discovery[oldest].Last) {
				oldest = k
			}
		}
		delete(a.discovery, oldest)
	}
	if !exists || now.Before(d.Last) || now.Sub(d.Last) >= 24*time.Hour {
		d = discoveredDevice{Model: model, ID: device, Channel: channel, First: now}
	}
	if weather {
		d.Key = v.key()
	}
	d.Last, d.Levels = now, receiver.ParseSignalLevels(raw)
	d.Reports++
	a.discovery[key] = d
}

func (a *App) inventory() map[string]any {
	a.mu.Lock()
	defer a.mu.Unlock()
	now := a.now().UTC()
	items := make([]discoveredDevice, 0, len(a.discovery))
	for _, d := range a.discovery {
		if now.Sub(d.Last) < 24*time.Hour {
			items = append(items, d)
		}
	}
	return map[string]any{
		"devices":   items,
		"stations":  a.weather.Stations,
		"has_token": a.weather.Hash != "",
		"available": a.weather.path != "",
	}
}
