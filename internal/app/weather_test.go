package app

import (
	"encoding/json"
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

const weatherFixture = `{"model":"Emax-EM3551H","id":1234,"channel":4,"temperature_F":49.6,"humidity":80,"battery_ok":1,"wind_avg_km_h":0,"wind_max_km_h":3.6,"wind_dir_deg":86,"rain_mm":15.8,"snr":13.6}`
const weatherFixtureKey = "Emax-EM3551H-1234-4"

func TestWeatherAndDiscovery(t *testing.T) {
	a, c := testApp(t)
	a.SetReceiver(receiver.Status{State: "connected"})
	button := remote(t, a).Buttons[0]
	learn(t, a, c, button.ID, signalA)
	before := a.Backup()
	a.Receive([]byte(weatherFixture))
	c.advance(30 * time.Second)
	a.Receive([]byte(weatherFixture))
	s := a.sensorSnapshot(true)[weatherFixtureKey]
	if s.Count != 2 || *s.C != 9.8 || *s.RH != 80 || *s.Wind != 0 || *s.Gust != 3.6 || *s.Rain != 15.8 || *s.Direction != 86 || *s.Dew != 6.5 {
		t.Fatalf("bad station: %+v", s)
	}
	if len(a.sensorSnapshot(false)) != 0 || len(a.weatherFeed()) != 0 || !reflect.DeepEqual(before, a.Backup()) || len(a.inFlight) != 0 {
		t.Fatal("weather changed mappings or shared data without opt-in")
	}
	a.Receive(signalA)
	if a.reception.Buttons[button.ID].Presses != 1 || len(a.inventory()["devices"].([]discoveredDevice)) != 2 {
		t.Fatal("inventory or original button failed")
	}
	for i := range 132 {
		a.Receive([]byte(fmt.Sprintf(`{"model":"Synthetic-Device","id":%d}`, i)))
	}
	if len(a.inventory()["devices"].([]discoveredDevice)) != 128 {
		t.Fatal("discovery retention")
	}
	c.advance(25 * time.Hour)
	if len(a.inventory()["devices"].([]discoveredDevice)) != 0 {
		t.Fatal("discovery expiry")
	}
}

func TestDynamicMeasurements(t *testing.T) {
	s, ok := decodeSensor([]byte(`{"model":"Garden","id":4567,"moisture":0,"wind_avg_m_s":1.5,"pressure_hPa":1010.2,"light_lux":0,"uvi":1}`))
	if !ok || *s.Moisture != 0 || *s.Wind != 5.4 || *s.Pressure != 1010.2 || *s.Light != 0 || *s.UV != 1 || s.C != nil || s.BatteryOK != nil {
		t.Fatal("lost zero or fabricated missing values")
	}
	for _, bad := range []string{
		`{"model":"X","temperature_C":2}`,
		`{"model":"X","id":3,"temperature_C":2,"button":1}`,
		`{"model":"X","id":2,"moisture":128}`,
		`{"model":"X","id":3,"temperature_C":2,"button1":"ON"}`,
		`{"model":"X","id":3,"wind_dir_deg":361}`,
		strings.Replace(weatherFixture, "1234", "4096", 1),
		strings.Replace(weatherFixture, "49.6", "null", 1),
	} {
		if _, ok := decodeSensor([]byte(bad)); ok {
			t.Fatal("invalid data accepted", bad)
		}
	}
}

func TestSelectiveWeatherFeed(t *testing.T) {
	a, c := testApp(t)
	dir := t.TempDir()
	if err := a.OpenWeather(dir); err != nil {
		t.Fatal(err)
	}
	a.SetReceiver(receiver.Status{State: "connected"})
	a.Receive([]byte(weatherFixture))
	a.ReceivePulse(0, weatherPacket(0x169ff1f36))
	h := a.Handler("admin", fstest.MapFS{})
	call := func(method, path, token, body string, status int) string {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != status {
			t.Fatalf("%s %s: %d want %d", method, path, w.Code, status)
		}
		return w.Body.String()
	}
	const route = "/api/weather/stations/outdoor"
	const selection = `{"key":"Emax-EM3551H-1234-4","fields":["temperature_C","wind_avg_km_h"]}`
	call("PUT", route, "admin", strings.Replace(selection, "temperature_C", "id", 1), 400)
	call("PUT", route, "admin", `{"key":"Nexus-TH-22-2","fields":["temperature_C"]}`, 400)
	call("PUT", route, "admin", selection, 200)
	var response map[string]string
	if err := json.Unmarshal([]byte(call("POST", "/api/weather/token", "admin", "", 200)), &response); err != nil {
		t.Fatal(err)
	}
	key := response["token"]
	raw, err := os.ReadFile(filepath.Join(dir, "weather-settings.json"))
	if err != nil || len(key) != 64 || strings.Contains(string(raw), key) {
		t.Fatal("weather key storage")
	}
	for _, path := range []string{"/api/weather?history=1", "/api/state", "/api/discovery", "/api/sensors", "/api/backup"} {
		call("GET", path, key, "", 401)
	}
	call("DELETE", route, key, "", 401)
	call("POST", "/api/weather/token", key, "", 401)
	feed := call("GET", "/api/weather", key, "", 200)
	if !strings.Contains(feed, `"temperature_C":9.8`) || !strings.Contains(feed, `"wind_avg_km_h":0`) || strings.Contains(feed, "humidity") || strings.Contains(feed, "Emax") {
		t.Fatal(feed)
	}
	a.SetReceiver(receiver.Status{State: "disconnected"})
	a.SetReceiver(receiver.Status{State: "connected"})
	if !a.sensorSnapshot(true)[weatherFixtureKey].Stale || strings.Contains(call("GET", "/api/weather", key, "", 200), "temperature_C") {
		t.Fatal("reconnection revived an old value")
	}
	a.Receive([]byte(weatherFixture))
	if a.sensorSnapshot(true)[weatherFixtureKey].Stale {
		t.Fatal("new data was not marked fresh")
	}
	c.advance(10 * time.Minute)
	if strings.TrimSpace(call("GET", "/api/weather", key, "", 200)) != `{"outdoor":{"stale":true}}` {
		t.Fatal("expired values still available")
	}
	b, _ := testApp(t)
	if err := b.OpenWeather(dir); err != nil || b.weather.Stations["outdoor"].Key != weatherFixtureKey {
		t.Fatal("preference not persisted")
	}
	if !strings.Contains(call("GET", "/api/discovery", "admin", "", 200), "outdoor") {
		t.Fatal("missing export settings")
	}
	a.Receive([]byte(sampleWeather))
	call("PUT", route, "admin", `{"key":"Nexus-TH-22-2","fields":["temperature_C"]}`, 200)
	if !strings.Contains(call("GET", "/api/weather", key, "", 200), `"temperature_C":-1.5`) {
		t.Fatal("replacement failed")
	}
	call("DELETE", route, "admin", "", 200)
	if len(a.weatherFeed()) != 0 {
		t.Fatal("removal failed")
	}
	call("DELETE", "/api/weather/token", "admin", "", 200)
	call("GET", "/api/weather", key, "", 401)
}
