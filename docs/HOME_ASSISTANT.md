# Show RF433 sensors in Home Assistant

You need a running [Linux manager v0.5.0](GETTING-STARTED.md), **Home Assistant 2026.12 or later**, and a Home Assistant administrator account with access to [Marketplace](https://www.home-assistant.io/integrations/marketplace/) (formerly HACS). Keep both dashboards open. The integration reads selected sensor values. [Buttons use webhooks](GETTING-STARTED.md#learn-a-button-and-connect-home-assistant) and work independently.

**Already connected?** [Update in place](UPGRADING.md#update-home-assistant-sensors). To add another sensor, repeat step 1 with a different name. The existing connection picks it up automatically, usually within 30 seconds.

## 1. RF433 dashboard · Choose what to share

1. Open **Sensors → Discovery**. Find a sensor with the readings you expect and click **Set up in Home Assistant**. You can also open **Sensors → Home Assistant** and choose a **Decoded sensor**. Reopen the tab if a new sensor is missing.
2. Enter a short **Export name**, for example `garden`. Use lowercase letters, digits and underscores, beginning with a letter. Pick a separate name for each device.
3. Select the readings you want, then click **Save selection**. Check that the name appears in the saved list. Skip the YAML download.

**No setup button?** Remotes, protocol groups and pulse estimates stay local. For a sensor, check **Readings** and the [supported measurements](SENSORS.md). Seeing radio activity alone is insufficient.

## 2. Home Assistant · Download the integration

In Home Assistant, open **Settings → Marketplace → Add from link**. If your menu says **HACS**, open **HACS → Browse → Add from link**. Connect GitHub if prompted. Paste this exact address into **GitHub link**.

```text
https://github.com/ninoleto/rf433-button-manager
```

Click **Add**. Choose **Integration** if asked. Older versions use **HACS → ⋮ → Custom repositories**. A link starting with `my.home-assistant.io` belongs in a browser address bar. HACS expects the GitHub address above.

Open **RF433 Button Manager**, select **Install** or **Download**, check **v0.5.0** and confirm. If the connection screen opens, continue with step 3. If prompted to restart, choose **Settings → System → Power → Restart Home Assistant**. Wait for Home Assistant to return and refresh the browser.

## 3. Connect the two dashboards

1. **Home Assistant** · If the connection screen is closed, open **Settings → Devices & services → Add integration**. Search for **RF433 Button Manager** and select it. If prompted for an address, [choose the address below](#a-manager-on-a-different-computer).
2. **RF433** · Under **Sensors → Home Assistant**, click **Create read-only token** and **Copy token**. The value appears once. If you have an active token, reuse it. **Replace token** invalidates the old token for every connected client.
3. **Home Assistant** · Paste into **Read-only sensor token** and submit. Use only the sensor token. Keep your RF433 management login and webhook URLs private.
4. **RF433** · Click **Hide and clear**. One sensor token covers all saved exports.

## 4. Check your first device

In **Settings → Devices & services → RF433 Button Manager**, open **Devices**. The name `garden` creates **RF Garden**. Look for **Receiving reports · Connected**, a recent **Last report** and the selected readings. Wait for the next transmission and poll if needed. Use **Add to dashboard** to display the readings.

**Battery status** shows Normal or Low when the sensor sends a battery flag. **Battery level** shows a percentage only if available. A device can still report readings with a low battery.

## A manager on a different computer

The local check uses `http://127.0.0.1:8787`. This also works for a Home
Assistant container using host networking on the manager's computer. For a
different machine or an isolated container, use the HTTPS address reachable
from Home Assistant. If needed, choose **Use another server instead**.

For private HTTPS, get **Download local HTTPS trust certificate** in the
manager's Settings over a trusted connection. Paste the entire public PEM
certificate into the optional trust field. Use the hostname or IP listed on
that certificate. Never upload a private key. Plain HTTP is limited to loopback.

## Day-to-day changes

- Change or add shared sensors in **RF433 → Sensors → Home Assistant**.
  Reusing an export name after replacing a sensor keeps the entity IDs.
  Sharing a new name creates a separate Home Assistant device.
- In **Home Assistant → Settings → Devices & services → RF433 Button Manager**,
  use **Configure** to set the interval (10–300 seconds, default 30) and
  automatic removal. After three successful polls without a shared field,
  automatic removal drops its entity. Disable it if your sensor reports
  some fields intermittently. Use **Reconfigure** to change the server,
  certificate or token. A revoked token triggers a sign-in prompt.
- If the receiver disconnects or no report arrives for ten minutes, the manager
  marks the sensor stale. Measurements become unavailable and **Receiving
  reports** turns off. An unreachable manager makes all entities unavailable.
  The next successful reading restores them. **Rain counter** is cumulative
  and can reset when the sensor restarts.
- If you already imported the older REST configuration, running both methods
  will create two sets of sensors. Use one set in your dashboard.
- To disconnect, delete the integration entry in Home Assistant. Optionally
  revoke the sensor token in RF433 if no other clients use it. Remove the
  downloaded integration from HACS and restart Home Assistant. This leaves
  the receiver, saved buttons and webhook assignments alone.

## If a connection fails

| Symptom | Next step |
| --- | --- |
| No integration in search | Confirm HACS downloaded v0.5.0, restart Home Assistant and refresh the browser. |
| Cannot connect | Check the Linux service, address and certificate above. Linux 0.4.0 has no sensor feed. |
| Token rejected | Verify that you copied the sensor token. If lost, replace it once and update every client through **Reconfigure**. |
| Connected but no device | Confirm the saved export and selected fields. Wait for a fresh decoded report and a poll. |
| Duplicate devices | Check for a second export name or a manual REST setup. Check dashboard and automation references before removing duplicates. |

Short changes can occur between polls. Never rely on these readings for safety or security decisions. See [sensor limits](SENSORS.md).
