package app

import (
	"bytes"
	"strconv"

	"github.com/ninoleto/rf433-button-manager/internal/receiver"
)

// Some installations select only button decoders. Inspect existing normal-mode
// pulse dumps without changing that selection. Never synthesize an RF event.
// Nexus-like timing has no unique transmitter identity or integrity guarantee.
func pulseEstimate(p receiver.PulsePacket) (sensorReading, bool) {
	var none sensorReading
	if !p.OOK || p.Progress || p.Final || p.Cleanup || p.Error != "" || p.ErrorCode != "" ||
		p.Pulses < 147 || p.Pulses > 600 || len(p.Data) > 16384 {
		return none, false
	}
	var word, candidate uint64
	var count, repeats, rows int
	needSync := false
	data := p.Data
	for len(data) > 0 {
		var line []byte
		line, data, _ = bytes.Cut(data, []byte("\n"))
		line = bytes.TrimSpace(line)
		if len(line) == 0 || line[0] == ';' {
			continue
		}
		fields := bytes.Fields(line)
		if len(fields) != 2 {
			return none, false
		}
		width, werr := strconv.Atoi(string(fields[0]))
		gap, gerr := strconv.Atoi(string(fields[1]))
		if werr != nil || gerr != nil || width < 300 || width > 750 {
			return none, false
		}
		rows++
		switch {
		case gap >= 800 && gap <= 1200:
			word <<= 1
		case gap >= 1750 && gap <= 2250:
			word = word<<1 | 1
		case gap >= 3500 && gap <= 4500 || rows == p.Pulses && gap > 4500:
			if count != 0 || (!needSync && rows != 1) {
				return none, false
			}
			needSync = false
			continue
		default:
			return none, false
		}
		if needSync {
			return none, false
		}
		count++
		if count == 36 {
			if repeats > 0 && candidate != word {
				return none, false
			}
			candidate = word
			needSync = true
			repeats++
			count, word = 0, 0
		}
	}
	// Exactly one separator per repeat boundary (+ optional leading/trailing sync).
	if rows != p.Pulses || repeats < 4 || count != 0 || rows < 37*repeats-1 || rows > 37*repeats+1 {
		return none, false
	}
	return nexusEstimate(candidate)
}

// Field layout and overlapping Rubicson format per rtl_433 nexus.c/rubicson.c.
// Reject CRC-valid Rubicson frames where the low byte is not humidity.
func nexusEstimate(word uint64) (sensorReading, bool) {
	flags := uint8(word >> 24)
	id := uint8(word >> 28)
	channel := (flags & 3) + 1
	t := int(word>>12) & 4095
	if t >= 2048 {
		t -= 4096
	}
	rh := int(word & 255)
	if word>>36 != 0 || word>>8&15 != 15 || channel > 3 || flags&4 != 0 || t < -500 || t > 1000 || rh > 100 {
		return sensorReading{}, false
	}
	crc := byte(0x6c)
	for _, b := range []byte{id, byte(word >> 20), byte(word >> 12), 0xf0, byte(rh)} {
		crc ^= b
		for range 8 {
			if crc&128 != 0 {
				crc = crc<<1 ^ 0x31
			} else {
				crc <<= 1
			}
		}
	}
	if crc == 0 {
		return sensorReading{}, false
	}
	ok := flags&8 != 0
	v := sensorReading{ID: uint32(id), Channel: channel, BatteryOK: &ok, Model: "Nexus-T", Source: "estimate"}
	temp := float64(t) / 10
	v.C = &temp
	if rh != 0 {
		v.Model, v.RH = "Nexus-TH", &rh
	}
	return v, true
}
