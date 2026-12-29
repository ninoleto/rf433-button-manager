# RF433 Button Manager for Home Assistant

Turn the readings you choose in RF433 Button Manager into local Home Assistant
devices. Each export name becomes one device. The integration only reads the
weather feed. Your remote buttons and webhook automations keep working separately.

## Before you start

- Home Assistant 2026.12 or later with [HACS installed](https://www.hacs.xyz/docs/use/).
- A running RF433 Button Manager with **Sensors → Home Assistant** (first
  available in Linux **0.5.0-dev.2**). The Linux 0.4.0 package lacks this feed.
  HACS 0.4.1 installs the Home Assistant integration only.
- An administrator account in Home Assistant.

## Connect using the two dashboards

1. **Home Assistant** — [Open the repository in HACS](https://my.home-assistant.io/redirect/hacs_repository/?owner=ninoleto&repository=rf433-button-manager&category=integration).
   Confirm the repository, select **Download** and choose **v0.4.1**.
   Restart Home Assistant from **Settings → System → Power → Restart Home Assistant**.
   If the link doesn't open, go to **HACS → ⋮ → Custom repositories**.
   Add `https://github.com/ninoleto/rf433-button-manager` as **Integration**.
   Open RF433 Button Manager in HACS and download it.
2. **RF433 dashboard** — Open **Sensors → Home Assistant**. Choose a decoded
   station, keep the name `outdoor`, tick the readings you want, then select
   **Save selection**. Skip this step if your selections are already saved.
   Ignore the legacy YAML download prompt.
3. **RF433 dashboard** — Choose **Create read-only token**. Keep the tab open
   and copy the complete line that appears. If you have the existing token,
   reuse it. **Replace token** immediately revokes the previous weather token
   for every client. Keep this line private. The dashboard login token is a
   separate credential and will be rejected.
4. **Home Assistant** — [Add RF433 Button Manager](https://my.home-assistant.io/redirect/config_flow_start/?domain=rf433_button_manager)
   or open **Settings → Devices & services → Add integration** and search for
   **RF433 Button Manager**. If the local manager is found, paste the copied
   line and submit. For a remote manager, see below.
5. **Dashboard** — Open **RF Outdoor** in the integration's devices. Select
   the readings you want for your dashboard and use **Add to dashboard**.
   If you see only the reception sensor, wait for a fresh report.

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

- Change or add shared stations in **RF433 → Sensors → Home Assistant**.
  Reusing an export name after replacing a station keeps the entity IDs.
  Sharing a new name creates a separate Home Assistant device.
- In **Home Assistant → Settings → Devices & services → RF433 Button Manager**,
  use **Configure** to set the interval (10–300 seconds, default 30) and
  automatic removal. After three successful polls without a shared field,
  automatic removal drops its entity. Disable it if your station reports
  some fields intermittently. Use **Reconfigure** to change the server,
  certificate or token. A revoked token triggers a sign-in prompt.
- If the receiver disconnects or no report arrives for ten minutes, the manager
  marks the station stale. Measurements become unavailable and **Receiving
  reports** turns off. An unreachable manager makes all entities unavailable.
  The next successful reading restores them. **Rain counter** is cumulative
  and can reset when the station restarts.
- If you already imported the older REST configuration, running both methods
  will create two sets of sensors. Use one set in your dashboard.
- To disconnect, delete the integration entry in Home Assistant. Optionally
  revoke the weather token in RF433 if no other clients use it. Remove the
  downloaded integration from HACS and restart Home Assistant. This leaves
  the receiver, saved buttons and webhook assignments alone.

## Releasing from this shared repository

HACS checks regular releases of the entire repository. Carry `hacs.json` and
`custom_components/rf433_button_manager/` into future regular Linux tags, or
move the integration to its own repository before publishing those tags.
Older Linux releases through v0.4.0 cannot be used as HACS downgrades.
The integration is tested with a synthetic feed on an isolated network in
the Home Assistant 2026.12.3 container. Hardware and dashboard acceptance
require a running installation.
