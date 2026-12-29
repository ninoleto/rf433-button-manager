# Changelog

## [v0.5.0](https://github.com/ninoleto/rf433-button-manager/releases/tag/v0.5.0) · 29 December 2026

**One release for Linux and Home Assistant.** [Update Linux](docs/UPGRADING.md) and, if you use sensor sharing, [update the integration in HACS](docs/HOME_ASSISTANT.md). Both show 0.5.0.

### Linux

- Added **Sensors → Readings**, **Discovery** and **Home Assistant**. See received values and up to 24 hours of in-memory history. Restarting clears readings and charts.
- Added support for 37 selectable measurements and states across compatible devices, including temperature probes, humidity, wind, rain, pressure, soil moisture, air quality, depth, power, energy, contact, motion and water leaks. [Check the field list and limits](docs/SENSORS.md).
- Added opt-in sharing by name and field with a separate read-only sensor token. The dashboard includes HACS instructions and an optional manual REST download.
- The updater now saves a private configuration export before pausing actions and checks restored mappings and enabled flags within the rollback window.

### Home Assistant

- The integration now ships from the same tag as the Linux application. Existing v0.4.1 and v0.4.2 users can update in place. Keep your integration entry, sensor token and export names.
- The default **Battery low** label becomes **Battery status**. Low and Normal keep their meaning. **Battery level** shows a percentage when received. Existing unique IDs are preserved.
- Buttons still use webhooks. No new button integration or re-learning is required.

### Known limits

Only compatible reports decoded at 433.92 MHz are eligible. Multiple decoder matches can refer to one transmitter. A sensor goes stale after ten minutes without a report or on receiver disconnect. Polling can miss brief changes. Only Emax and Nexus readings have been observed on physical sensor equipment in this development cycle. Occasional missed remote presses remain under investigation.

## Previous releases

- [v0.4.2](https://github.com/ninoleto/rf433-button-manager/releases/tag/v0.4.2) · HACS only. Added more numeric readings and binary states.
- [v0.4.1](https://github.com/ninoleto/rf433-button-manager/releases/tag/v0.4.1) · HACS only. Introduced the Home Assistant sensor integration.
- [v0.4.0](https://github.com/ninoleto/rf433-button-manager/releases/tag/v0.4.0) · Linux only. [Button manager release notes](docs/RELEASE-0.4.0.md).
