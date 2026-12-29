package app

import (
	"net/http/httptest"
	"reflect"
	"testing"
	"time"

	"github.com/ninoleto/rf433-button-manager/internal/receiver"
)

func TestSensorMeasurementTypes(t *testing.T) {
	for _, test := range []struct {
		packet string
		want   map[string]any
	}{
		{`{"model":"Thermopro-TP12","id":7,"temperature_1_C":200,"temperature_2_F":32,"alarm_high_1_C":210}`, map[string]any{"temperature_1_C": 200.0, "temperature_2_C": 0.0}},
		{`{"model":"Schrader","id":"00ABCD1","type":"TPMS","pressure_kPa":227.5,"temperature_C":22}`, map[string]any{"pressure_kPa": 227.5}},
		{`{"model":"Synthetic","id":0,"pressure_PSI":32}`, map[string]any{"pressure_kPa": 220.6}},
		{`{"model":"TS-FT002","id":123,"depth_cm":0,"battery_ok":1}`, map[string]any{"depth_cm": 0.0}},
		{`{"model":"Fineoffset-WH45","id":3,"battery_ok":0.6,"co2_ppm":450,"pm2_5_ug_m3":0.4,"pm10_ug_m3":1.2}`, map[string]any{"battery_pct": 60.0, "co2_ppm": 450.0, "pm2_5_ug_m3": 0.4, "pm10_ug_m3": 1.2}},
		{`{"model":"Ikea-Sparsnas","id":20,"effect":0,"cumulative_kWh":4.5}`, map[string]any{"power_W": 0.0, "energy_kWh": 4.5}},
		{`{"model":"Synthetic","id":2,"power_W":-30,"energy_Wh":500,"current_A":2.5,"voltage_V":230}`, map[string]any{"power_W": -30.0, "energy_kWh": 0.5, "current_A": 2.5, "voltage_V": 230.0}},
		{`{"model":"CurrentCost-TX","id":8,"power0_W":0,"power1_W":11,"power2_W":4}`, map[string]any{"power0_W": 0.0, "power1_W": 11.0, "power2_W": 4.0}},
		{`{"model":"Efergy-e2CT","id":3,"current":1.2}`, map[string]any{"current_A": 1.2}},
		{`{"model":"Bresser-Leakage","id":1,"alarm":0}`, map[string]any{"water_leak": false}},
		{`{"model":"Fineoffset-WH55","id":1,"alarm":1,"battery_ok":0.4}`, map[string]any{"water_leak": true, "battery_pct": 40.0}},
		{`{"model":"DSC-Security","id":42,"closed":1}`, map[string]any{"contact_open": false}},
		{`{"model":"Synthetic","id":14,"contact_open":true,"motion_detected":0,"water_leak":false}`, map[string]any{"contact_open": true, "motion_detected": false, "water_leak": false}},
	} {
		s, ok := decodeSensor([]byte(test.packet))
		if !ok || !reflect.DeepEqual(s.Extra, test.want) {
			t.Errorf("%s got %#v want %#v", test.packet, s.Extra, test.want)
		}
	}
}

func TestSensorRejectsUnrecognizedOrControlData(t *testing.T) {
	for _, packet := range []string{
		`{"model":"Smoke-GS558","id":1,"alarm":1,"battery_pct":10}`,
		`{"model":"Remote","id":2,"command":1,"energy_kWh":2}`,
		`{"model":"Remote","id":2,"button2":1,"voltage_V":2}`,
		`{"model":"RFB-PWM-fixture","id":2,"pressure_kPa":10}`,
		`{"model":"Synthetic","id":2,"state":"open","contact_open":true}`,
		`{"model":"Synthetic","id":2,"alarm":1,"closed":0,"effect":40,"current":3}`,
		`{"model":"Synthetic","id":2,"water_leak":"false","motion_detected":-1,"battery_pct":101}`,
		`{"model":"Synthetic","id":2,"power_W":true,"temperature_1_C":999,"depth_cm":-1,"energy_Wh":null}`,
		`{"model":"Synthetic","id":2,"measurements":{"contact_open":true,"power_W":10}}`,
		`{"model":"Synthetic","id":"../x","power_W":10}`,
		`{"model":"Synthetic","id":null,"pressure_kPa":75}`,
	} {
		if _, ok := decodeSensor([]byte(packet)); ok {
			t.Error("unexpected sensor", packet)
		}
	}
}

func TestExtendedSensorFeedIsSelective(t *testing.T) {
	a, clock := testApp(t)
	if err := a.OpenWeather(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	a.SetReceiver(receiver.Status{State: "connected"})
	button := remote(t, a).Buttons[0]
	learn(t, a, clock, button.ID, signalA)
	before := a.Backup()
	a.Receive([]byte(`{"model":"Test","id":"07","depth_cm":3,"water_leak":false,"serial":"private","power_W":0}`))
	a.Receive([]byte(`{"model":"Test","id":7,"depth_cm":42}`))
	snapshot := a.sensorSnapshot(true)
	if len(snapshot) != 2 || snapshot["Test-7-0"].Extra["depth_cm"] != 42.0 || len(a.weatherFeed()) != 0 {
		t.Fatal("merged identities or automatic sharing")
	}
	key := "Test-s:07-0"
	for _, invalid := range []string{"serial", "measurements", "id"} {
		if a.setStation("lab", weatherStation{Key: key, Fields: []string{invalid}}, false) == nil {
			t.Fatal("unexpected export", invalid)
		}
	}
	if err := a.setStation("lab", weatherStation{Key: key, Fields: []string{"water_leak", "power_W"}}, false); err != nil {
		t.Fatal(err)
	}
	entry := a.weatherFeed()["lab"].(map[string]any)
	if len(entry) != 4 || entry["water_leak"] != false || entry["power_W"] != 0.0 {
		t.Fatal(entry)
	}
	clock.advance(10 * time.Minute)
	if !reflect.DeepEqual(a.weatherFeed()["lab"], map[string]any{"stale": true}) {
		t.Fatal("expired measurement available")
	}
	if !reflect.DeepEqual(before, a.Backup()) || len(a.inFlight) != 0 {
		t.Fatal("sensor processing changed buttons")
	}
	a.Receive(signalA)
	if a.reception.Buttons[button.ID].Presses != 1 {
		t.Fatal("button recognition changed")
	}
}

func TestSensorUpgradeKeepsPreviousSelectionAndToken(t *testing.T) {
	dir := t.TempDir()
	a, _ := testApp(t)
	if err := a.OpenWeather(dir); err != nil {
		t.Fatal(err)
	}
	a.SetReceiver(receiver.Status{State: "connected"})
	a.Receive([]byte(weatherFixture))
	if err := a.setStation("outdoor", weatherStation{Key: weatherFixtureKey, Fields: []string{"temperature_C"}}, false); err != nil {
		t.Fatal(err)
	}
	token, err := a.changeWeatherToken(false)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := testApp(t)
	if err := b.OpenWeather(dir); err != nil {
		t.Fatal(err)
	}
	b.SetReceiver(receiver.Status{State: "connected"})
	b.Receive([]byte(weatherFixture))
	b.Receive([]byte(`{"model":"Test","id":9,"depth_cm":20}`))
	if err := b.setStation("tank", weatherStation{Key: "Test-9-0", Fields: []string{"depth_cm"}}, false); err != nil {
		t.Fatal(err)
	}
	feed := b.weatherFeed()
	if len(feed) != 2 || feed["tank"].(map[string]any)["depth_cm"] != 20.0 || feed["outdoor"].(map[string]any)["temperature_C"] != 9.8 {
		t.Fatal("adding a sensor changed the previous export")
	}
	c, _ := testApp(t)
	if err := c.OpenWeather(dir); err != nil {
		t.Fatal(err)
	}
	if len(c.weather.Stations) != 2 || !c.weatherReader(httptest.NewRequest("GET", "/api/weather", nil), token) {
		t.Fatal("lost saved sensor settings or credential")
	}
}
