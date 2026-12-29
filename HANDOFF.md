# RF433 Button Manager · Maintainer and AI handoff

## Start with the user's goal

For installation help use [the installation assistant guide](docs/AI-INSTALL.md). It includes a read-only Linux check and a decision for each missing prerequisite.

The release is **v0.5.0** for both the Linux service and the Home Assistant integration. Read [AGENTS.md](AGENTS.md) before making changes. Use [the README](README.md) for user-facing instructions. The older progress reports record history. They grant no permission to operate a machine or publish changes.

| Request | First check | Next step |
| --- | --- | --- |
| “Install this” | Is a manager already running? Which computer has the USB receiver? | New x86_64 Linux host → [first installation](docs/GETTING-STARTED.md). Existing systemd install → [update](docs/UPGRADING.md). HACS alone cannot receive radio signals. |
| “Connect my button” | Does **Activity** show a matching press? | [Learn and save](docs/GETTING-STARTED.md#learn-a-button-and-connect-home-assistant), configure a private webhook, then save **Enabled**. Never send a live test without permission. |
| “What did it detect?” | Compare timestamps and model names in **Discovery** and **Readings**. | Multiple decoders may match one signal. A decoder label does not prove device identity, location or an alarm. Avoid identifying people or homes. |
| “Add sensors” | Is the desired measurement present in **Readings**? | Share a selection under a unique export name. [Install via HACS](docs/HOME_ASSISTANT.md) once per manager. Add further sensors through the RF433 dashboard. Skip YAML for HACS users. |
| “My light came on” | Compare the time zone, HA automation trace, manager match and webhook result for the same instant. | A directly paired relay may respond independently. Without correlated evidence leave the cause open. Do not clear pairings, change button mappings or blame a nearby sensor. |
| “Restore a backup” | Determine whether this is an application downgrade, a button export or a stopped-state recovery. | [Follow the matching recovery path](docs/UPGRADING.md#rollback). Avoid overwriting a running database. A logical import disables actions and excludes sensor sharing. |

Give one path at a time. State where to click or run each command and what success looks like. Ask for the version, exact failing step and a redacted error only when needed. Never request live credentials, RF identifiers, private exports or full logs.

## Contracts to preserve

- **Linux** · One live `rtl_433` child, supervised by the Go app. Web UI assets are embedded. Buttons use schema 2 in SQLite. Keep learned identities, decoder profiles, receiver selection, webhook fields, debounce and enabled flags. Keep the existing service account, environment and network settings.
- **Sensors** · Read `internal/app/sensors.go`, `measurements.go`, `discovery.go` and `weather.go`. History and discovery are bounded in memory. `weather-settings.json` stores export choices and a token digest separately. Preserve the legacy names `GET /api/weather` and `rf433_weather_auth` for existing clients. The sensor token cannot control the manager.
- **Home Assistant** · `custom_components/rf433_button_manager/` is the only integration. `config_flow.py` handles configuration, `api.py` validates the feed, `entity.py` manages registration and removal. Keep domain, config entry, export alias and field key stable. Changing a translated label must preserve the unique ID. Missing readings stay unavailable. The binary battery state inverts `battery_ok`.
- **Sensor changes** · Review decoder model, ID and units. Treat missing values, zero and false separately. Exclude commands and unknown alarms. Test the Go mapping, field selector, optional REST export, HA limits and descriptions, translations, stale data and removal. Update [the sensor guide](docs/SENSORS.md). Avoid broad matches that could consume a remote press.

## Verification and release

1. Check `git status --short --branch` and inspect the desired ref. Use `develop` for new work. `main` tracks published source. The old `dev/v0.5.0-sensors` and `ha/integration` branches are historical.
2. Run `python3 scripts/check-release.py`, then follow [development](docs/DEVELOPMENT.md). Run both CI workflows for the exact release commit. Linux CI includes a bundle rebuild, browser tests and upgrade/rollback with nine synthetic assignments. Home Assistant CI uses a real container and a simulated feed. Neither operates a physical receiver.
3. For a fix, update both versions together and add a dated [changelog](CHANGELOG.md) entry. [Release procedure](docs/RELEASING.md) covers packaging, publication and verification. Never move an old tag or overwrite a distributed ZIP.
4. Record what changed, tested commit, checks run, missing hardware evidence and rollback route. Publishing does not install anything on a user's machine.

## Open field checks

The maintainer observed Emax and Nexus readings in Home Assistant during development. Verify other device types as hardware becomes available. Track intermittent missed button presses, multi-tuner selection, USB recovery and extended uptime separately. See [physical observations](docs/HARDWARE-TESTS.md) and [the test record](docs/TEST-REPORT.md).
