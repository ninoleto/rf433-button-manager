# Help someone install RF433 Button Manager v0.5.0

## Copy this into your AI assistant

```text
Help me install RF433 Button Manager v0.5.0 on Linux, one step at a time.
Read https://github.com/ninoleto/rf433-button-manager/blob/main/docs/AI-INSTALL.md
First check which computer has the USB receiver, whether I already have
the app, and what is missing, especially rtl_433. Explain each step and
what I should see. Never ask me to paste a password, token or webhook URL.
```

If the assistant cannot open GitHub, paste this whole guide into the chat. [Plain text](https://raw.githubusercontent.com/ninoleto/rf433-button-manager/main/docs/AI-INSTALL.md) · [Instructions for people](GETTING-STARTED.md)

## Instructions for the assistant

First identify the **Linux computer with the USB receiver**. It may be different from the computer where Home Assistant runs or the device used to chat. Give one step at a time. Say where to run it, what success looks like and when to stop. Use the user's language. Never request a password, token, webhook URL, backup, serial number or unfiltered log.

RF433 Button Manager needs **two programs on the receiver computer**. [rtl_433](https://github.com/merbanan/rtl_433) decodes compatible 433.92 MHz radio signals. RF433 Button Manager starts and supervises it, displays readings and sends button webhooks. The Linux ZIP omits the decoder. Home Assistant Marketplace (HACS) installs only the sensor integration.

- **Sensors** · Local readings work without Home Assistant. For native Home Assistant entities, install the integration and explicitly share selected readings.
- **Buttons** · Use the built-in Home Assistant Webhook trigger. Native button support is planned for a future release. Do not promise button entities in v0.5.0.
- **Existing installation** · Preserve all remotes, webhooks, enabled flags, tokens, sensor names, receiver and network settings. Never reinstall, reset or relearn a button to solve an update problem.

## Check the receiver computer first

Ask whether this is a fresh install, an upgrade or a connection problem if unclear. On the Linux receiver host, run the following in a Bash terminal or SSH session. These checks do not install packages, start the radio, send webhooks or read credentials. If you have no terminal access, ask for only the relevant result lines.

```bash
uname -sm
grep '^PRETTY_NAME=' /etc/os-release
if [ -d /run/systemd/system ]; then echo "systemd running"; else echo "Check systemd or host"; fi
for tool in systemctl udevadm pgrep curl unzip python3 sha256sum; do
  command -v "$tool" || echo "Missing tool: $tool"
done
for name in rf433-button-manager rf-button-manager; do
  if [ -e "/usr/local/bin/$name" ] || [ -d "/var/lib/$name" ] || [ -f "/etc/systemd/system/$name.service" ]; then
    echo "Existing installation found: $name"
  fi
  if [ -d /run/systemd/system ] && command -v systemctl >/dev/null; then
    systemctl show "$name.service" -p Id -p LoadState -p ActiveState
  fi
done
if [ -x /usr/bin/rtl_433 ]; then
  /usr/bin/rtl_433 -c /dev/null -V
else
  echo "Missing or not executable: /usr/bin/rtl_433"
  command -v rtl_433 || echo "rtl_433 also missing from PATH"
fi
if command -v lsusb >/dev/null; then
  lsusb | grep -Ei '0bda:283[28]' || echo "No default receiver USB ID found"
else
  echo "USB not checked (lsusb unavailable)"
fi
if command -v pgrep >/dev/null; then
  for proc in rtl_433 rtl_tcp rtl_test; do
    if pgrep -x "$proc" >/dev/null; then echo "Already running: $proc"; fi
  done
fi
```

## Interpret the results

Report what is present, missing or still unknown. Resolve the first relevant problem before recommending installation.

| Result | Next step |
| --- | --- |
| Wrong computer, Home Assistant OS shell, container without systemd, or macOS/Windows terminal | Connect to the actual Linux receiver host. The supplied installer needs Linux x86_64, systemd and udev. A browser on another computer works for management. |
| ARM, aarch64 or armv7l | Stop. The prebuilt ZIP is for 64-bit Intel/AMD. Home Assistant may stay on a Raspberry Pi while the receiver runs on a separate compatible PC. |
| Either service is loaded or files already exist | Use the existing dashboard to check the version. If active, use the update path below. If stopped, partial, customized or both names exist, diagnose first with [operations](OPERATIONS.md). Never start a second copy. |
| `/usr/bin/rtl_433` missing | On a fresh Ubuntu, Debian or Zorin install, the package is **rtl-433** with a hyphen. The executable is **rtl_433** with an underscore. See the commands below. Installing `rtl-sdr` alone does not supply this decoder. |
| Decoder only in `/usr/local/bin` or another directory | A fresh install checks `/usr/bin/rtl_433` explicitly. Verify the distro package before proceeding. On an existing installation respect its configured decoder path. Avoid replacing a working decoder or creating blind symlinks. |
| Missing `udevadm` or `pgrep` | On Ubuntu or Debian check the `udev` and `procps` packages and the actual host environment. A missing `lsusb` only limits this check. On Debian/Ubuntu it is provided by `usbutils`. |
| No matching USB device | Check the physical USB connection and host. The supplied rule covers IDs `0bda:2832` and `0bda:2838`. Some tuners need separate permission rules. A USB listing alone cannot prove reception. |
| Another receiver process is active | One supervised `rtl_433` process is expected on a running manager. Identify ownership before any change. Never launch competing listeners, kill unrelated processes or reset USB hubs. |
| No suitable sensor or button appears | Check antenna, receiver status, selected tuner, frequency and decoder support. A model label can be ambiguous. A live receiver does not guarantee a supported signal. |

## Fresh installation only

For a compatible Ubuntu, Debian or Zorin host, install only missing prerequisites. If the decoder and tools are already present, skip the package command. For other distributions consult [upstream instructions](https://github.com/merbanan/rtl_433#installation).

```bash
sudo apt update && sudo apt install --no-upgrade rtl-433 curl unzip python3
```

Verify that the next command prints a version. It does not open the radio. Stop on failure, even if an earlier installer preview succeeded.

```bash
/usr/bin/rtl_433 -c /dev/null -V
```

Use the [official v0.5.0 release](https://github.com/ninoleto/rf433-button-manager/releases/tag/v0.5.0). Run the following in one terminal as the normal user. It downloads the two Linux assets, checks the ZIP and its contents, then previews installation.

```bash
folder=$(mktemp -d "$HOME/rf433-install.XXXXXX") &&
cd "$folder" &&
file=rf433-button-manager-0.5.0-linux-amd64.zip &&
url=https://github.com/ninoleto/rf433-button-manager/releases/download/v0.5.0 &&
curl -fLO "$url/$file" &&
curl -fLO "$url/$file.sha256" &&
sha256sum -c "$file.sha256" &&
unzip -q "$file" &&
cd rf433-button-manager &&
sha256sum --quiet -c SHA256SUMS &&
./bin/rf433-button-manager --version &&
bash scripts/install.sh
```

Check **OK**, **0.5.0** and **Dry run complete**. The preview does not check every prerequisite. Run `bash scripts/inspect-linux.sh` locally to review USB devices, competing programs and port 8787. Keep the report private. Stop on conflicts or errors.

Only for a requested first install, explain the background service and USB rule, then apply in the same folder and check the service.

```bash
sudo bash scripts/install.sh --apply &&
systemctl is-active rf433-button-manager.service
```

Expect **Installed and started RF433 Button Manager** and **active**. This confirms service startup. Verify reception in the browser.

## Upgrade instead of reinstalling

Keep the previous package and a private backup. Finish learning and any pending network changes. Leave the managed service running. Use [the upgrade instructions](https://github.com/ninoleto/rf433-button-manager/blob/main/docs/UPGRADING.md) to verify and unpack the new ZIP in a fresh directory, then run `sudo python3 scripts/update-prebuilt.py`. Review the old and new versions before applying with `sudo python3 scripts/update-prebuilt.py --apply`. Keep the private recovery path and confirm **Update verified** and the live version. Never run the fresh installer for this path. If already on v0.5.0, skip the Linux update.

## First login and success checks

- **On the receiver computer** open `http://127.0.0.1:8787`. From another PC, open a tunnel on that PC using `ssh -N -L 8787:127.0.0.1:8787 YOUR_USER@YOUR_SERVER` with the user's own Linux login and host. Leave it open, then use the same local address in the PC browser. Preserve existing private network settings. Never expose the dashboard publicly.
- **Only the user** should run `sudo cat /var/lib/rf433-button-manager/management.token` privately on the Linux host and paste the result directly into **Management token → Connect**. Never collect the value. Look for **Connected** and a fresh report or recognized button.
- **Sensors** · Open **Sensors → Readings**. To share, use **Sensors → Home Assistant**, select the decoded sensor, a unique export name and fields, then **Save selection**. For Home Assistant 2026.12 or later, use [Marketplace setup](https://github.com/ninoleto/rf433-button-manager/blob/main/docs/HOME_ASSISTANT.md). Use the separate **read-only sensor token**. Avoid rotating a working token. Verify **Receiving reports** and **Last report**. A receiver disconnect or ten minutes without reports makes readings unavailable.
- **Buttons** · [Learn a button](https://github.com/ninoleto/rf433-button-manager/blob/main/docs/GETTING-STARTED.md#learn-a-button-and-connect-home-assistant) with three separate presses. Use the complete private webhook URL and POST. Save after enabling. **Test saved action** sends a real request even if disabled. Confirm the operator is ready before any live test.

Finish with what succeeded, what still needs checking and the next safe step. Never claim a successful install from the preview alone.
