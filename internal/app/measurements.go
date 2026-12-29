package app

import (
	"encoding/json"
	"math"
	"regexp"
	"strings"
)

// Preserve leading zeros. Text and numeric IDs have different series keys.
var sensorTextID = regexp.MustCompile(`^[a-zA-Z0-9_]{1,24}$`)

func sensorIdentity(raw json.RawMessage) (any, bool) {
	if len(raw) == 0 || string(raw) == "null" {
		return nil, false
	}
	if raw[0] == '"' {
		var s string
		if json.Unmarshal(raw, &s) != nil || !sensorTextID.MatchString(s) {
			return nil, false
		}
		return s, true
	}
	var id uint32
	ok := json.Unmarshal(raw, &id) == nil
	return id, ok
}

// Keys are the normalized output units. Never export the raw packet.
var numericSensors = map[string][2]float64{
	"temperature_1_C": {-80, 550},
	"temperature_2_C": {-80, 550},
	"temperature_3_C": {-80, 550},
	"temperature_4_C": {-80, 550},
	"temperature_5_C": {-80, 550},
	"temperature_6_C": {-80, 550},
	"depth_cm":        {0, 100000},
	"pressure_kPa":    {0, 3000},
	"power_W":         {-10000000, 10000000},
	"power0_W":        {-10000000, 10000000},
	"power1_W":        {-10000000, 10000000},
	"power2_W":        {-10000000, 10000000},
	"energy_kWh":      {0, 1000000000000},
	"current_A":       {-10000, 10000},
	"voltage_V":       {0, 10000},
	"co2_ppm":         {0, 1000000},
	"pm1_ug_m3":       {0, 100000},
	"pm2_5_ug_m3":     {0, 100000},
	"pm10_ug_m3":      {0, 100000},
	"battery_pct":     {0, 100},
}

func readNumber(raw json.RawMessage) (float64, bool) {
	var n float64
	if len(raw) == 0 || string(raw) == "null" || json.Unmarshal(raw, &n) != nil {
		return 0, false
	}
	return n, true
}

func readFlag(raw json.RawMessage) (bool, bool) {
	switch string(raw) {
	case "1", "true":
		return true, true
	case "0", "false":
		return false, true
	}
	return false, false
}

func sensorExtras(model string, fields map[string]json.RawMessage) map[string]any {
	values := make(map[string]any)
	for name, bounds := range numericSensors {
		raw := fields[name]
		if len(raw) == 0 {
			switch {
			case name == "energy_kWh":
				raw = fields["cumulative_kWh"]
			case name == "power_W" && model == "Ikea-Sparsnas":
				raw = fields["effect"]
			case name == "current_A" && model == "Efergy-e2CT":
				raw = fields["current"]
			}
		}
		n, ok := readNumber(raw)
		if !ok && len(raw) == 0 {
			switch {
			case strings.HasPrefix(name, "temperature_"):
				n, ok = readNumber(fields[strings.TrimSuffix(name, "_C")+"_F"])
				n = math.Round((n-32)*50/9) / 10
			case name == "pressure_kPa":
				n, ok = readNumber(fields["pressure_PSI"])
				n = math.Round(n*6.894757*10) / 10
			case name == "energy_kWh":
				n, ok = readNumber(fields["energy_Wh"])
				n /= 1000
			}
		}
		if ok && n >= bounds[0] && n <= bounds[1] {
			values[name] = n
		}
	}

	// Never guess the meaning of a generic alarm, event or command.
	for _, name := range []string{"water_leak", "contact_open", "motion_detected"} {
		if b, ok := readFlag(fields[name]); ok {
			values[name] = b
		}
	}
	switch model {
	case "Bresser-Leakage", "Fineoffset-WH55":
		if wet, ok := readFlag(fields["alarm"]); ok {
			values["water_leak"] = wet
		}
	case "DSC-Security":
		if closed, ok := readFlag(fields["closed"]); ok {
			values["contact_open"] = !closed
		}
	}
	return values
}
