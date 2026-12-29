# RF433 Button Manager

## What's new in v0.5.0?

RF433 Button Manager was originally designed to receive signals from wireless 433 MHz buttons and remotes and use them to trigger Home Assistant automations.

**Version 0.5.0 expands the application's capabilities beyond buttons and remotes by introducing automatic sensor discovery and native Home Assistant integration for sensors.**

RF433 Button Manager can now receive, decode and display measurements from compatible devices that transmit sensor data over 433 MHz, using the same USB receiver already used for wireless buttons.

Depending on the devices within reception range, the application can receive data from:

- Weather stations
- Wireless thermometers and humidity sensors
- Wind and rain sensors
- Soil moisture sensors
- Tire pressure sensors (TPMS)
- Electricity and energy monitors
- Air quality sensors
- Water leak, motion and door contact sensors
- Other compatible devices supported by `rtl_433`

### No pairing. No learning. No additional receiver.

Unlike wireless buttons, sensors do not require a learning procedure.

Many wireless sensors periodically broadcast their measurements over radio. RF433 Button Manager listens for these transmissions, identifies compatible sensor data and automatically displays the available readings in the **Sensors** tab.

Simply connect your receiver, start the application and wait for compatible transmissions to arrive.

You may even discover nearby sensors you didn't know existed.

### Native Home Assistant integration

Version 0.5.0 introduces native Home Assistant integration through **HACS / Marketplace**.

From the RF433 Button Manager dashboard, you can:

- Discover available sensors automatically.
- Choose which sensors to share with Home Assistant.
- Select individual measurements to share.
- Give each sensor a recognizable name.
- Display live readings on your Home Assistant dashboards.
- Use sensor readings in your automations.

No MQTT broker, YAML configuration or additional USB receiver is required.

Sensor discovery is automatic. Sharing with Home Assistant is entirely optional and under your control.

### What about my existing buttons?

Your existing buttons, remotes and webhook automations continue working exactly as before. No relearning or reconfiguration is required.

**Native Home Assistant integration currently supports sensors only.** Native support for wireless buttons and remotes is planned for a future release.

### Compatibility

RF433 Button Manager currently listens on **433.92 MHz** and uses the open-source `rtl_433` decoder. Device compatibility depends on the transmission format, available decoders and supported measurements.

Not every 433 MHz device can be decoded, and not every detected transmission represents a supported sensor.

## Choose your setup

### [1. Install the Linux app and rtl_433](docs/GETTING-STARTED.md)

Everyone starts here. Plug in an RTL-SDR USB receiver, install the separate radio decoder, then install RF433 Button Manager on the same computer. The guide covers the first login.

### [2. Add sensors to Home Assistant](docs/HOME_ASSISTANT.md)

Choose readings in RF433 and install the sensor integration in Home Assistant. For local readings only, open **Sensors → Readings**. [Check supported measurements](docs/SENSORS.md).

### [3. Connect a button to a light](docs/GETTING-STARTED.md#learn-a-button-and-connect-home-assistant)

Skip step 2 for buttons. Learn a signal and link it to a Home Assistant automation through a webhook.

**Already installed?** [Update in place](docs/UPGRADING.md) · [Download v0.5.0](https://github.com/ninoleto/rf433-button-manager/releases/tag/v0.5.0) · [Changelog](CHANGELOG.md)

**Want help from Gemini, ChatGPT or another AI assistant?** [Copy this installation prompt and troubleshooting guide](docs/AI-INSTALL.md). It checks for missing software, including `rtl_433`, before you install.

## What do I need?

- An always-on **64-bit Intel or AMD Linux computer** with systemd and udev. The supplied ZIP is for x86_64. Home Assistant can run on a different machine, including a Raspberry Pi.
- A compatible **RTL-SDR USB receiver**, an antenna and a supported 433.92 MHz button or sensor. [Check compatibility before buying](docs/COMPATIBILITY.md).
- Two programs on the receiver computer. Install [rtl_433](https://github.com/merbanan/rtl_433) first to decode signals. Install **RF433 Button Manager** next. It starts the decoder for you and keeps running when you close the browser.
- For Home Assistant sensors, use **Home Assistant 2026.12 or later** with Marketplace (formerly HACS). For buttons, any service accepting a suitable HTTP webhook can receive actions.

## Which files do I download?

**Linux computer** · Download [rf433-button-manager-0.5.0-linux-amd64.zip](https://github.com/ninoleto/rf433-button-manager/releases/download/v0.5.0/rf433-button-manager-0.5.0-linux-amd64.zip) and [rf433-button-manager-0.5.0-linux-amd64.zip.sha256](https://github.com/ninoleto/rf433-button-manager/releases/download/v0.5.0/rf433-button-manager-0.5.0-linux-amd64.zip.sha256). The second file checks the download. Skip GitHub's automatic **Source code** downloads. [Follow the Linux steps](docs/GETTING-STARTED.md).

**Home Assistant** · If you want sensors, install **RF433 Button Manager v0.5.0** through **Settings → Marketplace → Add from link**. If your menu says **HACS**, use **HACS → Browse → Add from link**. Paste this exact GitHub address.

```text
https://github.com/ninoleto/rf433-button-manager
```

HACS installs only the integration. The Linux service and the integration share a version number and update separately. [Finish connecting the two dashboards](docs/HOME_ASSISTANT.md).

## Try it

**For a light** · In **Remotes**, create a remote, choose **Learn signal** and follow the prompts for three separate presses. In Home Assistant, create an automation with a **Webhook** trigger. Paste its private URL into the learned button, save, test when safe, then turn on **Enabled** and save again.

**For a sensor** · In **Sensors → Discovery**, find a supported sensor and choose **Set up in Home Assistant**. Name it `garden`, select readings and click **Save selection**. Once connected, look for **RF Garden** in Home Assistant. A second sensor needs its own name. New radio traffic stays local until you choose what to share.

| If you see… | Check this first |
| --- | --- |
| A login prompt | [Find the management token](docs/GETTING-STARTED.md#find-your-management-token-and-log-in) on the Linux computer. Keep it private. |
| Receiver disconnected | Check [USB selection](docs/RECEIVERS.md), [permissions and other receiver software](docs/OPERATIONS.md). |
| Connected, but the button does nothing | Check **Activity** for a matching press. Review [learning](docs/LEARNING.md) and the saved **Enabled** switch. |
| A device in Discovery with no setup button | One transmission can match several decoders. Only [supported sensor reports](docs/SENSORS.md) qualify. Remotes use webhooks. |
| No readings in Home Assistant | Check the selected fields, **Last report**, network address and [read-only sensor token](docs/HOME_ASSISTANT.md). |

## What has been tested?

The maintainer has used physical buttons and webhooks on Zorin OS and seen Emax EM3551H and Nexus-TH readings in Home Assistant during development. A report decoded as a tire pressure sensor also appeared in the Linux dashboard. Other sensor types have software test coverage. Actual reception depends on the device, decoder and antenna. Occasional missed button presses have been observed. [See the hardware record](docs/HARDWARE-TESTS.md).

Radio signals can be misidentified or repeated. Use this for convenience. Avoid safety-critical actions and security decisions. Keep the dashboard on a trusted network and never share tokens, webhook URLs or backups.

## For contributors and AI assistants

This AI-assisted community project is open to review and fixes. Start with [the handoff](HANDOFF.md) and [AGENTS.md](AGENTS.md). See [development and tests](docs/DEVELOPMENT.md), [architecture](docs/ARCHITECTURE.md), [API](docs/API.md), [network setup](docs/NETWORK.md), [contributing](CONTRIBUTING.md) and [security](SECURITY.md).

[MIT license](LICENSE) © Nino Milin. The Linux ZIP includes source, Git history and third-party notices. The separately installed `rtl_433` project has its own license.
