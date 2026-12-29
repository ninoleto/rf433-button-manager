# Sensors and Home Assistant · 0.5.0-dev.4

This is a development build. Keep your previous ZIP, its checksum and a private
button configuration export. See [trial and rollback](UPGRADING.md#trial-from-050-dev3).
The button database still uses schema 2. Sensor discovery requires no new
receiver process and no changes to learned codes or decoder settings.

## Check what is arriving

Open **Sensors → Readings** during normal reception. Close the browser if you
like. The service keeps receiving while the page is closed. Learning and
inspection temporarily pause sensor observation. Do not start a second
rtl_433 process on the same USB device.

- **Readings** shows up to 32 sensor series. Native readings come from
  rtl_433. Each key combines model, ID and channel (0 if absent).
  IDs can collide or change after a battery replacement. You cannot infer
  ownership, location or outdoor placement from reception alone.
- **Discovery** shows up to 128 recent groups by decoded model, ID and channel.
  It includes supported remote protocols and devices without recognized
  measurements. A group without an ID may combine multiple transmitters.
  The mean interval uses all reports, including repeated frames. Undecoded
  noise is not counted as a device. Your configured decoder selection still
  determines what appears. Discovery never learns or enables a button.
- **Pulse estimate** indicates an unconfirmed Nexus-like burst. The estimate
  requires at least four consistent 36-bit words, with timing and plausibility
  checks. Estimates are always excluded from both read-only feeds.
- History shows the latest value in each ten-minute UTC interval for up to
  24 hours. Charts need two intervals. Restarting clears charts and discovery.
  The service marks data stale after ten minutes of silence or a receiver
  disconnect. It needs a fresh report after reconnecting.

## Weather measurements

Emax EM3551H reports on channel 4 include temperature, humidity, average wind,
gust, wind direction, rain counter and battery condition when present. The
calm wind value 0 is valid. Wind direction in calm conditions can reflect the
last position of the vane. The cumulative rain counter may reset. It does
not measure rain since midnight. Keep the same physical station for continuous
rain totals, since a switch can produce a jump or reset.

Other supported reports include Nexus-T and Nexus-TH. For additional models,
the app recognizes common rtl_433 fields for temperature, humidity, wind,
rain, pressure, light, UV and soil moisture. It uses Celsius and km/h, converting
Fahrenheit and m/s when needed. The dew point is an estimate calculated from
temperature and relative humidity. Missing values stay missing. No battery
state is inferred without a battery flag. IDs may be unsigned 32-bit integers or short text identifiers.
The original Nexus and Emax decoders still require numeric IDs. Unsupported reports can still appear in Discovery
or Activity. Treat measurements as unverified, especially for safety decisions.

## Additional sensors in dev.4

The receiver must already be tuned to the transmitter’s frequency and the
installed rtl_433 decoder must report supported fields. A decoder name alone
cannot establish the model. The same radio and decoder settings are used.
There is no frequency hopping or automatic enrollment.

| Reading | Recognized input |
|---|---|
| Probes 1–6 | Numbered temperature fields in °C or °F. Displayed in °C |
| Depth | `depth_cm`, including TS-FT002. No tank volume calculation |
| Pressure | `pressure_kPa` or `pressure_PSI` normalized to kPa. Separate from air pressure in hPa |
| Electricity | Watts, channels 0–2, amps, volts and accumulated Wh or kWh. Includes CurrentCost power, Efergy-e2CT current and Ikea-Sparsnas power |
| Air quality | CO₂ in ppm and PM1, PM2.5 and PM10 in µg/m³ |
| Battery level | Percentage when explicitly reported or supported by the decoder |
| Binary states | Explicit `motion_detected`, `contact_open` and `water_leak`. DSC-Security closed contact is inverted. WH55 and Bresser-Leakage alarms indicate water |

Missing values remain unavailable. A binary sensor shows the last reported
state and can miss short changes between polls. Silence never means dry,
closed or clear. Do not rely on these signals for life safety or security.
Commands, generic alarm codes and unsupported fields are excluded from sharing.
Check **Activity → Decoded data** locally to inspect an unrecognized report.
New measurements are opt-in. Updating both applications preserves the existing
selection, token and Home Assistant entity IDs. Do not replace a working token.

## Install with HACS

Use Home Assistant 2026.12 or later with [HACS installed](https://www.hacs.xyz/docs/use/download/download/).
The RF433 dashboard has a step-by-step guide just below **Download Home Assistant YAML**.
You can skip that download for HACS.

1. In **RF433 → Sensors → Discovery**, select **Set up in Home Assistant**
   on a supported sensor. Choose readings and **Save selection**. You can
   also do this from **Sensors → Home Assistant**. The first export defaults
   to `outdoor`. Give each additional sensor a unique name, such as `nexus`.
2. In **Home Assistant → HACS → Browse → Add from link**, paste
   `https://github.com/ninoleto/rf433-button-manager` and click **Add**.
   The dashboard's **Copy GitHub link** button copies exactly that URL.
   Older versions use **HACS → ⋮ → Custom repositories → Integration**.
3. Download **RF433 Button Manager** in HACS. Select the integration release
   **v0.4.2**. Restart Home Assistant if prompted.
4. Open **Settings → Devices & services → Add integration** in Home Assistant,
   search for **RF433 Button Manager**, and select it. A local manager is
   detected on the same host with host networking. For remote HTTPS and
   certificate setup, see the [connection guide](https://github.com/ninoleto/rf433-button-manager/blob/v0.4.2/docs/HOME_ASSISTANT.md).
5. In **RF433 → Sensors → Home Assistant**, click **Create read-only token**,
   then **Copy token**. Paste the token into **Read-only sensor token** in
   Home Assistant, submit, then choose **Hide and clear** in RF433. Keep the
   line private. Replacing a token immediately invalidates the old one.
6. On the integration's device page, open **RF Outdoor** for the `outdoor`
   export. Check **Receiving reports** and **Last report**. For additional
   sensors, repeat step 1 with a different export name. Home Assistant picks
   up changes on its next poll (default 30 seconds). Reuse your current token.

Discovery lists decoder matches. A single transmission can match several
decoders. A protocol name alone cannot identify a device or confirm an alarm.
Only supported sensor readings can be shared. Discovery shortcuts
prepare a selection for review and never save it automatically.

## Alternative manual REST setup

Use only one method to avoid duplicate entities.

1. On the RF433 dashboard open **Sensors → Home Assistant**. Choose a decoded
   sensor. Reopen this view to refresh the list after new reports arrive.
2. Keep the export name `outdoor` or enter another lowercase name. Check
   the fields to share and choose **Save selection**. Each name represents
   one sensor. To change the source later, save another sensor under the
   same name and confirm. Use the same fields to retain the same entity IDs.
   Save a different name to add another sensor. **Remove** stops that export.
3. Choose **Create read-only token**. Click **Copy YAML secret** and paste the line into Home
   Assistant's private `secrets.yaml`, then choose **Hide and clear**.
   Never post the token or use the dashboard management credential here.
   The sensor token only reads `GET /api/weather`. Replacing or revoking
   it immediately invalidates the old token for subsequent requests.
4. Choose **Download Home Assistant YAML**. Merge `rf433-sensors.yaml` into
   `configuration.yaml`. If you already have a `rest:` section, append
   the new resource to its list instead of creating a second section.
   Regenerate after changing fields or adding/removing names. Remove obsolete
   YAML entries. See the [REST integration](https://www.home-assistant.io/integrations/rest/).
5. Check the resource URL from Home Assistant's network. The file uses the
   browser origin. A bridged container has its own loopback. A certificate
   trusted by your browser may also need to be trusted by Home Assistant.
   Use trusted HTTPS or a protected loopback connection. Do not disable
   certificate verification or expose the dashboard publicly.
6. Validate the Home Assistant configuration and reload the REST integration
   or restart Home Assistant. Look for **RF outdoor Temperature** and other
   selected entities. Check actual entity IDs before adding them to a panel.
   Polling is every 30 seconds. When the source is stale, selected values
   are omitted and the templates mark them unavailable.

No MQTT broker is required for this REST option. It does not configure
Home Assistant, publish via MQTT or modify a panel automatically. All sharing
is opt-in. The server stores selections and a token digest in the private
`weather-settings.json` beside the application database. The stopped updater
snapshot includes it. The button JSON export does not. A damaged or insecure
sensor settings file disables sharing without preventing normal button use.

## Existing dev.1 installations

The optional earlier `sensors.token` continues to read the Nexus-only
`GET /api/sensors` feed independently. Removing a new sensor selection does
not revoke that older access. To retire it, remove the old private token file
and restart the service at a convenient time. The new token never grants
access to the legacy feed, raw events, history or management.

## Verification

Run the software checks in [Development](DEVELOPMENT.md). The round-trip
script uses a disposable database in demo mode with no live radio. Physical
checks still include existing button operation, Emax reception, sensor
freshness and a real Home Assistant connection.

Decoder references include [Emax](https://github.com/merbanan/rtl_433/blob/master/src/devices/emax.c)
and [Nexus](https://github.com/merbanan/rtl_433/blob/master/src/devices/nexus.c).
