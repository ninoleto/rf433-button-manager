# Update to v0.5.0

| What you have | What to update |
| --- | --- |
| Linux 0.4.0, an earlier managed install or 0.5.0-dev.1 through dev.4 | Run the Linux steps below once. Leave the service running for the dry run. |
| HACS 0.4.1 or 0.4.2 | Update in HACS after the Linux update. Keep the existing entry and token. |
| Linux 0.5.0 and no sensor integration | For buttons you are done. For sensors follow [Home Assistant setup](HOME_ASSISTANT.md). |
| No Linux installation | Use [First installation](GETTING-STARTED.md). |

## Apply the supplied package

1. On the RF433 dashboard, finish learning or inspection and confirm or cancel any pending network change. Save a private **Settings → Download backup** export and keep the previous verified package. The button export excludes sensor settings, credentials and network files. The updater also makes a private stopped-service snapshot.
2. Close editors. Avoid physical button presses while the service restarts. Saved actions pause briefly. Do not start a second receiver.
3. Download **rf433-button-manager-0.5.0-linux-amd64.zip** and **rf433-button-manager-0.5.0-linux-amd64.zip.sha256** from [release v0.5.0](https://github.com/ninoleto/rf433-button-manager/releases/tag/v0.5.0). Put them together on the Linux receiver computer. The regular release has a single ZIP. Skip GitHub's automatic source archives.
4. In a terminal in that folder, paste the following block.

```bash
sha256sum -c rf433-button-manager-0.5.0-linux-amd64.zip.sha256 &&
rfb_dir=$(mktemp -d "$HOME/rf433-update.XXXXXX") &&
unzip -q rf433-button-manager-0.5.0-linux-amd64.zip -d "$rfb_dir" &&
cd "$rfb_dir/rf433-button-manager" &&
sha256sum --quiet -c SHA256SUMS &&
./bin/rf433-button-manager --version &&
sudo python3 scripts/update-prebuilt.py
```

Check **OK**, version **0.5.0**, your expected old version and **Dry run complete**. Stop if anything fails. In the same terminal, apply the reviewed update.

```bash
sudo python3 scripts/update-prebuilt.py --apply
```

The updater records which buttons were enabled, temporarily disables their actions
through the API, stops only this application and makes a private stopped-state
snapshot. It does not need Go or a rebuild. It installs the supplied binary,
verifies its live version, restarts the service again to check persistence, checks
authentication and decoder ownership, then restores the original enabled flags.
If a receiver was connected before updating, it must reconnect for verification
to pass. No test webhook or USB reset is performed by the updater. Once the old
action flags are restored, ordinary physical presses can trigger their actions.

Wait for **Update verified**. Refresh the browser and check **0.5.0**, your
remotes, the selected receiver and action flags. Your existing browser URL and
token stay the same unless you deliberately change them in Settings afterward.
Keep the printed snapshot path for recovery. Verify an existing button and its
intended action. Discovery and in-memory charts start empty. Allow time for new transmissions.

## Update Home Assistant sensors

In Home Assistant, open **Settings → System → Updates** or **HACS → Installed**. Select **RF433 Button Manager** and update to **v0.5.0**. Restart Home Assistant when ready. Check **Settings → Devices & services → RF433 Button Manager** for your existing devices, a recent **Last report** and **Receiving reports · Connected**. Leave the existing token and export names in place. Button webhooks work without HACS.

For first-time sensor sharing follow [the setup guide](HOME_ASSISTANT.md). If you already use manual REST, choose one method to avoid duplicate entities.

## Older installations with the rf-button-manager name

| Item | Previous installation | Current installation |
| --- | --- | --- |
| Executable | `/usr/local/bin/rf-button-manager` | `/usr/local/bin/rf433-button-manager` |
| Service | `rf-button-manager.service` | `rf433-button-manager.service` |
| Environment directory | `/etc/rf-button-manager` | `/etc/rf433-button-manager` |
| Private state directory | `/var/lib/rf-button-manager` | `/var/lib/rf433-button-manager` |
| USB rule filename | `70-rf-button-manager.rules` | `70-rf433-button-manager.rules` |
| New upgrade snapshots | old upgrade directories are retained | `/var/lib/rf433-button-manager-upgrades` |

The updater detects the legacy managed service, stops/disables it, moves its state
and environment, installs the new unit/rule filename and starts/enables only the
new service. The numeric `rfbutton` account/group stays unchanged; its home moves
to the new state path. Rules are reloaded without triggering or reconnecting USB.
The old binary/unit/rule are retained in the snapshot. Configuration schema remains
2; identities, profiles, webhook fields and token are not rewritten for branding.

Existing archives, old development checkouts and historical backup directories
are preserved. Do not use the fresh installer to create a second service beside
the old one. It refuses that situation and points to this updater instead.

## Conditions that stop the migration

Both old/new paths present, symlinked application paths, a customized legacy unit
or drop-in, a custom account home, insufficient space, an unrelated receiver
process, an inactive service, active learning, a pending network change, invalid
authentication or a checksum mismatch stop the updater for review. These checks
do not grant permission to remove the conflicting files or stop another service.

The dry run is read-only. During apply, a failed startup/verification attempts to
restore the old executable, data, paths, unit, account home and original action
flags. It retains the failed state and reports failure. An OS/disk/service failure
can also prevent rollback: inspect the specific error and application journal
instead of treating an error exit as a successful recovery. The original flags
are saved privately as `enabled-flags.json` in the snapshot.

## Rollback

**Service healthy and already using the rf433-button-manager name?** For a return to 0.4.0 or a previously installed 0.5.0 development build, use the original verified package for that version. Verify its checksums and version, run its `sudo python3 scripts/update-prebuilt.py` dry run and review the proposed downgrade before using `--apply`. Keep both snapshots. The schema-2 button configuration remains usable. Linux 0.4.0 has no sensor feed, so Home Assistant sensor values will become unavailable. HACS 0.4.1 and 0.4.2 were integration-only releases. Never choose Linux 0.4.0 as a HACS downgrade.

**Service unable to start, name migration or state recovery needed?** Follow the stopped-state procedure below with experienced help.

Automatic rollback is exercised by isolated migration tests, including a failure
halfway through moving directories. Full state recovery requires the matching snapshot.

A successful migration snapshot contains `binary`, `state/`, `manager.env`,
`service`, and `usb-rule` when one existed. It also retains retired files, original
enabled flags and `update-report.json`. `state/` was copied only after stopping the
service; it includes the old token and complete SQLite/WAL files with ownership.

For a deliberate rollback, use an operator-reviewed procedure:

1. Finish learning and disable actions in the current GUI. Stop only
   `rf433-button-manager.service`. Preserve the current state/environment/unit/
   binary in a **new private directory**; do not discard changes made after upgrade.
2. If `name_migrated` is true in the snapshot report, disable the new unit and move
   its active paths out of the way. Restore `state/` to `/var/lib/rf-button-manager`,
   `binary` to `/usr/local/bin/rf-button-manager`, `manager.env` to
   `/etc/rf-button-manager/manager.env`, `service` to the old unit path, and
   `usb-rule` to its old filename when present. Preserve numeric ownership/modes.
   Restore `rfbutton`'s home to `/var/lib/rf-button-manager`. Remove only the newer
   application unit/rule after preserving them; never leave both services enabled.
3. If `name_migrated` is false, restore those files to the current `rf433-` paths
   instead. Do not rename an installation that was already using the new paths.
4. Reload systemd and udev rules **without a USB trigger**, enable/start only the
   restored application service and verify its version, authentication, receiver
   and mappings. A snapshot rollback restores its older token/TLS/network settings.
5. The snapshot was taken with actions disabled. Review the private original flag
   record and restore only intended action states through the GUI/API. Do not edit
   SQLite or blindly restore flags from an unrelated snapshot.

Do not run these recovery operations against a live SQLite directory or mix files
from different snapshots.

The private recovery directory also contains `before-update.json` from before the updater disabled actions. Do not share it. A failed preflight may leave an incomplete directory. For full recovery use only a complete stopped-state snapshot. A GUI backup import disables actions and excludes credentials. Check the original enabled states before testing. Never relearn buttons in response to an update error.
