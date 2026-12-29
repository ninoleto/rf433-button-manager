package app

import (
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/ninoleto/rf433-button-manager/internal/receiver"
)

const sampleWeather = `{"model":"Nexus-TH","id":22,"channel":2,"temperature_C":-1.5,"humidity":54,"battery_ok":1,"rssi":-27.5}`

func TestSensorIsolationAndLiveButton(t *testing.T) {
	a, c := testApp(t)
	id := remote(t, a).Buttons[0].ID
	learn(t, a, c, id, signalA)
	before := a.Backup()
	a.SetReceiver(receiver.Status{State: "connected"})
	a.Receive([]byte(sampleWeather))
	s := a.sensorSnapshot(true)["Nexus-TH-22-2"]
	if s.C == nil || *s.C != -1.5 || s.RH == nil || *s.RH != 54 || s.BatteryOK == nil || !*s.BatteryOK || s.Stale || s.Levels == nil || *s.Levels.RSSI != -27.5 {
		t.Fatalf("unexpected sensor: %+v", s)
	}
	for _, bad := range []string{
		strings.Replace(sampleWeather, "54", "101", 1),
		strings.Replace(sampleWeather, "-1.5", "null", 1),
		strings.Replace(sampleWeather, "Nexus-TH", "", 1),
		strings.Replace(sampleWeather, "22", "256", 1),
	} {
		if _, ok := decodeSensor([]byte(bad)); ok {
			t.Fatal("invalid reading accepted")
		}
	}
	if !reflect.DeepEqual(before, a.Backup()) || len(a.inFlight) != 0 || len(a.reception.Buttons) != 0 {
		t.Fatal("sensor observation changed button state")
	}
	c.advance(11 * time.Minute)
	if !a.sensorSnapshot(false)["Nexus-TH-22-2"].Stale {
		t.Fatal("old data presented as current")
	}
	a.Receive(signalA)
	if a.reception.Buttons[id].Presses != 1 {
		t.Fatal("ordinary button no longer recognized")
	}
}

func weatherPacket(value uint64) receiver.PulsePacket {
	var data strings.Builder
	data.WriteString(";pulse data\n;version 1\n;timescale 1us\n;ook 147 pulses\n")
	for i := range 4 {
		if i > 0 {
			data.WriteString("500 4000\n")
		}
		for bit := 35; bit >= 0; bit-- {
			fmt.Fprintf(&data, "500 %d\n", 1000+1000*((value>>bit)&1))
		}
	}
	data.WriteString(";end\n")
	return receiver.PulsePacket{OOK: true, Pulses: 147, Data: []byte(data.String())}
}

func TestBoundedPassivePulseEstimates(t *testing.T) {
	a, c := testApp(t)
	const key = "Nexus-TH-22-2"
	p := weatherPacket(0x169ff1f36) // Synthetic, -1.5 C, channel two.
	a.ReceivePulse(1, p)
	bad := p
	bad.Cleanup = true
	a.ReceivePulse(0, bad)
	bad = p
	bad.Data = []byte(strings.Replace(string(p.Data), "500 1000", "500 2000", 1))
	a.ReceivePulse(0, bad)
	if len(a.sensorSnapshot(true)) != 0 {
		t.Fatal("stale, malformed or cleanup packet accepted")
	}
	a.ReceivePulse(0, p)
	s := a.sensorSnapshot(true)[key]
	if s.Source != "estimate" || s.C == nil || *s.C != -1.5 || *s.RH != 54 || len(a.sensorSnapshot(false)) > 0 {
		t.Fatal("estimate missing or forwarded to Home Assistant")
	}
	a.Receive([]byte(sampleWeather))
	a.ReceivePulse(0, p)
	s = a.sensorSnapshot(true)[key]
	if s.Source != "rtl_433" || s.Count != 1 || len(s.History) != 1 {
		t.Fatal("duplicate observation or estimate replaced native data")
	}
	for range 200 {
		c.advance(10 * time.Minute)
		a.Receive([]byte(sampleWeather))
	}
	if n := len(a.sensorSnapshot(true)[key].History); n != historyLimit {
		t.Fatalf("unexpected history length: %d", n)
	}
	for i := range 40 {
		c.advance(time.Second)
		a.Receive([]byte(fmt.Sprintf(`{"model":"Nexus-T","id":%d,"channel":1,"temperature_C":0,"battery_ok":0}`, i)))
	}
	if len(a.sensorSnapshot(false)) != sensorLimit {
		t.Fatal("unbounded sensor list")
	}
	c.advance(24 * time.Hour)
	if len(a.sensorSnapshot(true)) != 0 {
		t.Fatal("expired readings retained in API")
	}
}

func TestReadOnlySensorAccess(t *testing.T) {
	a, _ := testApp(t)
	dir := t.TempDir()
	key := strings.Repeat("a", 64)
	if err := os.WriteFile(filepath.Join(dir, "sensors.token"), []byte(key), 0600); err != nil {
		t.Fatal(err)
	}
	if a.LoadSensorToken(dir, func(string) bool { return true }) == nil {
		t.Fatal("accepted duplicate of management token")
	}
	if err := a.LoadSensorToken(dir, func(string) bool { return false }); err != nil {
		t.Fatal(err)
	}
	a.Receive([]byte(sampleWeather))
	h := a.Handler("admin", fstest.MapFS{})
	for _, tc := range []struct {
		method, path, token string
		want                int
	}{
		{"GET", "/api/sensors", "", 401},
		{"GET", "/api/sensors", key, 200},
		{"GET", "/api/sensors?history=1", key, 401},
		{"GET", "/api/sensors?history=1", "admin", 200},
		{"POST", "/api/sensors", key, 401},
		{"GET", "/api/state", key, 401},
		{"GET", "/api/backup", key, 401},
	} {
		req := httptest.NewRequest(tc.method, tc.path, nil)
		req.Header.Set("Authorization", "Bearer "+tc.token)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != tc.want || (w.Code == 200 && !strings.Contains(w.Body.String(), "Nexus-TH-22-2")) {
			t.Fatalf("%s %s: %d", tc.method, tc.path, w.Code)
		}
	}
}
