# Passive sensors · 0.5.0-dev.1

This is a development build. Keep the 0.4.0 package and a private configuration
export. Follow [Upgrading](UPGRADING.md) for a trial and return to 0.4.0.
No button should require learning again. If a button, profile, URL or enabled
state differs, stop and check the update report before editing anything.

## Watch a reading

Open **Sensors**. Leave the receiver in normal operation. You can close the
browser. Learning and inspection pause new sensor observations. Neither a
second USB reader nor a new decoder selection is required. Existing settings
still control which native decoders run. If protocol filters exclude Nexus,
you may see only pulse estimates. Do not clear existing decoder settings.

- **rtl_433** means the running decoder produced a Nexus-T or Nexus-TH
  reading. A model, transmitter ID and channel identify a series. IDs can
  collide or change after a battery replacement. Source and placement are
  unknown. Readings are unverified and unsuitable for safety decisions.
- **Pulse estimate** means at least four consistent 36-bit words in one
  bounded normal-mode OOK burst with matching timings and plausible fields.
  Similar devices may share that pattern. Short bursts, unrelated protocols
  and ambiguous CRC-valid Rubicson packets are excluded from this fallback.
  Estimated readings stay in the dashboard. No button or webhook is created.
- Signal strength in dBFS appears when supplied. Reports within one second
  are grouped. Native readings take precedence over estimates for ten minutes.
  Switching between native and estimated series resets the trend.
- The service keeps up to 32 series in memory. Graphs show the latest value
  per ten-minute UTC interval for up to 24 hours (144 points). A ten-minute
  silence or a disconnected receiver marks readings stale. The display drops
  entries after 24 hours. Restarting clears the sensor cache. Existing button
  storage, backup schema 2 and controller settings are unchanged.

## Optional Home Assistant polling

The dashboard needs no extra credential. For Home Assistant, set up a
**separate read-only token**. Never reuse the management token. On the managed
Linux server, before a planned service restart, the following creates a private
file only if it does not exist. Keep the value private. Use a protected local
connection, preferably loopback or trusted HTTPS.

```sh
sudo -u rfbutton python3 - <<'PY'
import os, secrets
os.umask(0o077)
with open('/var/lib/rf433-button-manager/sensors.token', 'x') as out:
    out.write(secrets.token_hex(32) + '\n')
PY
```

The service reads the file on startup. A missing or invalid file leaves
read-only access disabled. Rotate or remove the file and restart the service
to replace or revoke this access. Only the exact GET /api/sensors route
accepts this token. It contains current native readings for all detected
supported sensors, including a stale flag. Never share the token or commit it.

Set `rf433_sensor_auth` in Home Assistant's private secrets.yaml to the
string `Bearer YOUR_SENSOR_TOKEN` using the contents of sensors.token.
Use the address reachable from the Home Assistant process. The example uses
loopback and assumes a shared network namespace. A bridged container has its
own loopback. Replace the illustrative key Nexus-TH-22-2 everywhere with a
native key shown in Sensors. Merge this into any existing rest list.

```yaml
rest:
  - resource: http://127.0.0.1:8787/api/sensors
    scan_interval: 60
    timeout: 5
    headers:
      Authorization: !secret rf433_sensor_auth
    sensor:
      - name: RF temperature
        unique_id: rf433_nexus_th_22_2_temperature
        device_class: temperature
        state_class: measurement
        unit_of_measurement: "°C"
        availability: "{{ not value_json.get('Nexus-TH-22-2', {}).get('stale', true) }}"
        value_template: "{{ value_json.get('Nexus-TH-22-2', {}).get('temperature_C') }}"
      - name: RF humidity
        unique_id: rf433_nexus_th_22_2_humidity
        device_class: humidity
        state_class: measurement
        unit_of_measurement: "%"
        availability: "{{ not value_json.get('Nexus-TH-22-2', {}).get('stale', true) }}"
        value_template: "{{ value_json.get('Nexus-TH-22-2', {}).get('humidity') }}"
```

Use only temperature for Nexus-T. Verify the YAML before reloading. The
sensor endpoint never calls Home Assistant or sends a webhook. Automatic
MQTT discovery, long-term on-disk history and device location are outside
this build.

## Verification

Run the development checks in DEVELOPMENT.md. Use
`python3 scripts/test-version-roundtrip.py OLD_BINARY NEW_BINARY` with
trusted builds to exercise a temporary demo database across both versions.
This test deliberately never opens the installed data directory or the radio.
Protocol references: [rtl_433 Nexus](https://github.com/merbanan/rtl_433/blob/23.11/src/devices/nexus.c)
and [Rubicson](https://github.com/merbanan/rtl_433/blob/23.11/src/devices/rubicson.c).
