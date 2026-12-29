# Install RF433 Button Manager v0.5.0 on Linux

**Already have RF433 Button Manager?** [Follow the update guide](UPGRADING.md) to keep your current setup. If you already see **Connected** in v0.5.0, go straight to [sensors](HOME_ASSISTANT.md) or [buttons](#learn-a-button-and-connect-home-assistant).

## Before you start

Use the computer where you’ll plug in the **RTL-SDR USB radio receiver**. It needs to stay on while you use your buttons and sensors. Fit the antenna and plug in the receiver. If another program is already using it, [check receiver access](OPERATIONS.md) before continuing.

You’ll install two programs on that computer.

1. **[rtl_433](https://github.com/merbanan/rtl_433)** reads the radio signals. You install it separately.
2. **RF433 Button Manager** starts `rtl_433` and gives you a page in your browser where you can learn buttons and see readings.

You can view readings without Home Assistant. For automations or a Home Assistant dashboard, use your existing Home Assistant installation, even if it runs on another computer.

**Prefer guided help?** [Copy the instructions for Gemini, ChatGPT or another assistant](AI-INSTALL.md). Keep your passwords and login codes private.

## Open Terminal

On Ubuntu or Zorin OS, press **Ctrl + Alt + T**. This opens a window called Terminal. If you manage this computer remotely, connect to it over SSH first. Use the same terminal for every box below.

Copy one box, paste it into Terminal with **Ctrl + Shift + V** and press **Enter**. Wait until you can type again before continuing. If you see an error, stop at that step.

```bash
uname -sm
```

Look for **Linux x86_64**. This download is for 64-bit Intel or AMD computers running Linux with systemd and udev. If you see `aarch64` or `armv7l`, stop here. You can keep Home Assistant on your Raspberry Pi and connect the receiver to a compatible Linux PC.

## Install the required decoder

On **Ubuntu or Zorin OS**, run the following to install the radio decoder and the tools used in this guide. This leaves already installed versions in place. If asked, type your Linux password and press **Enter**. Nothing appears while you type the password. Review the list of packages and press **Y** and **Enter** to continue if it looks right.

```bash
sudo apt update && sudo apt install --no-upgrade rtl-433 curl unzip python3
```

On other distributions, check the [decoder installation instructions](https://github.com/merbanan/rtl_433#installation) for your system and make sure `curl`, `unzip` and Python 3 are installed. The fresh installer expects the decoder at `/usr/bin/rtl_433`.

Check that it works.

```bash
/usr/bin/rtl_433 -c /dev/null -V
```

You should see a version number. The package name uses a hyphen (`rtl-433`), while the program uses an underscore (`rtl_433`). If the file is missing, [resolve that first](AI-INSTALL.md#interpret-the-results). Once installed, RF433 Button Manager will start the decoder. You don’t need to run another copy.

## Download and unpack

The next box downloads `rf433-button-manager-0.5.0-linux-amd64.zip` and `rf433-button-manager-0.5.0-linux-amd64.zip.sha256` from [release v0.5.0](https://github.com/ninoleto/rf433-button-manager/releases/tag/v0.5.0). It checks the download, opens it in a new folder and shows what the installer will change. You can skip the files under **Assets** on GitHub.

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

Look for **OK**, **0.5.0** and **Dry run complete**. This is a preview. The app has not started yet.

## First installation

Check that the receiver is available and the computer is ready. This command lists devices and programs without opening the receiver. Keep its output private.

```bash
bash scripts/inspect-linux.sh
```

Under **USB receivers in sysfs**, look for your receiver. If no receiver is visible, another program is using it, or you see a listener on port 8787, [check the setup](OPERATIONS.md) before proceeding. When ready, run this once in the same window.

```bash
sudo bash scripts/install.sh --apply
```

Wait for **Installed and started RF433 Button Manager**. It will start again automatically when the computer restarts. If USB permission is denied, unplug and reconnect only the radio receiver when safe.

## Open the interface

On the computer with the receiver, open your browser. Type `http://127.0.0.1:8787` into the address bar and press **Enter**. If you see **Management token**, [go to login](#find-your-management-token-and-log-in).

From another PC, the default installation needs an SSH tunnel. In that PC's
terminal, use the following command, replacing `YOUR_USER` and `YOUR_SERVER` with
your Linux login name and server's hostname or private IP address:

```sh
ssh -N -L 8787:127.0.0.1:8787 YOUR_USER@YOUR_SERVER
```

Leave that terminal open, then visit **http://127.0.0.1:8787** in the PC's browser.
The forwarding terminal may look idle; that is normal. If you already configured
a private LAN address for the app, continue using that existing URL instead.
After login, **Settings → Network access** lets you select the server's private
address and enable HTTPS. Follow [NETWORK.md](NETWORK.md) to test and confirm the
new connection. Never copy another person's server address.
Do not expose the management interface publicly.

## Find your management token and log in

Run this in a terminal **on the Linux server**, including over SSH:

```sh
sudo cat /var/lib/rf433-button-manager/management.token
```

This is your private login code. Select the code with the mouse, press **Ctrl + Shift + C** in the Linux terminal, paste into **Management token** in the browser and select
**Connect**. Keep the token private; do not put it in an issue, screenshot or chat.
It is the app's own login credential, **not** a Home Assistant token or webhook ID.
Expand **Where do I find my token?** on the login screen to see the same
instructions. **Copy command** copies the command, not the secret token.
To replace a token later, use **Settings → Management token → Replace token**.

The token is created at first startup and preserved across reboots and updates.
Run the command again whenever you need it. If the file is missing, check that
installation finished and `rf433-button-manager.service` is running. Do not disable
authentication or create an empty file. With a custom source-run `--data-dir`, read
`management.token` inside that chosen folder instead.

## Choose what to set up

The receiver should show **Connected** and be acquiring samples. If it is disconnected, [check the selected device and USB access](OPERATIONS.md) before continuing.

- **Sensors** · Open **Sensors → Readings** and wait for a transmission. Check [Discovery](SENSORS.md) if you see nothing. To show readings in Home Assistant, follow the [HACS guide](HOME_ASSISTANT.md). You can stop here if you only need sensors.
- **Buttons** · Continue below. You can set up both features on the same receiver.

## Learn a button and connect Home Assistant

Buttons use Home Assistant’s built-in webhook trigger. A webhook is a private web address that starts an automation. You can skip the sensor integration. Use a light that already works in Home Assistant for your first test. Keep both
browser interfaces open in separate tabs so you can move between them.

### 1. In RF433 Button Manager: check reception and learn the button

1. Check that the receiver status says it is connected and acquiring samples.
   This means the receiver is running; it does not yet prove your button can be decoded.
2. If you have more than one tuner, open **Settings → Receiver device**, select
   the intended tuner and choose **Save settings**. Multiple tuners need distinct
   serial numbers; see [receiver selection](RECEIVERS.md).
3. Choose **Create a remote** if none exists. A remote here is a group of buttons
   in our interface. Give it a name, choose its button count and select **Create remote**.
4. Select the on-screen button you want to assign. Keep **Enabled** off and choose
   **Learn signal**. If you changed its name or settings, click **Save button** first.
5. When prompted, press and release the physical button once. Wait for the app to
   accept that press, then select **Ready for next press** before pressing again.
   Repeat until three separate matching presses are accepted. Do not hold the
   button down to try to count three presses.
6. Choose **Confirm and save**. The app now remembers which radio signal belongs
   to that on-screen button. It still needs the Home Assistant action below.

If learning fails, stop here and use [learning help](LEARNING.md) or **Inspect
signal**. A transmission being detected does not guarantee the button is supported;
see [compatibility](COMPATIBILITY.md).

### 2. In Home Assistant: create the automation

1. Open **Settings → Automations & scenes**. Select **Create automation → Create
   new automation**.
2. Under **When**, choose **Add trigger** and find **Webhook**. Keep its generated
   webhook ID private. Ensure **POST** is allowed and keep **Local only** enabled
   for this same-network setup. Labels may differ with Home Assistant versions.
3. Under **Then do**, add an action that turns on your chosen light. Save the
   automation with a recognizable name and make sure it is enabled.
4. Copy the webhook's complete URL if the editor offers it. If it only shows a
   webhook ID, use our URL helper in the next section.

The full URL contains the Home Assistant address, `/api/webhook/` and the private
ID. The ID alone is not a URL. See the official
[automation editor](https://www.home-assistant.io/docs/automation/editor/) and
[webhook guide](https://www.home-assistant.io/docs/automation/trigger/#webhook-trigger).

### 3. In RF433 Button Manager: enter where to send the request

Return to the button you learned. Paste the **complete webhook URL** into
**Webhook URL**, then select **POST** under **Method**. POST is the type of web
request the app sends; it must match an allowed method in Home Assistant.
For this simple light example, leave the advanced headers and payload empty.

**If you only have a webhook ID:** expand **Only have a Home Assistant webhook ID?**.
In **Home Assistant base URL**, enter the address of your Home Assistant server,
including `http://` or `https://` and its port if used. Enter the ID in **Webhook ID
or complete URL**, then click **Use**. The helper fills in **Webhook URL**; you must
still save the button.

Use the address that the **Linux receiver computer** can reach. When Home Assistant
is on another computer, do not leave the helper's `http://127.0.0.1:8123` default:
`127.0.0.1` means the computer making the request, not the other Home Assistant machine.
Use your Home Assistant machine's actual LAN address instead. The app address on
port **8787** opens RF433 Button Manager; it is not the Home Assistant webhook address.

| Information | What you do with it |
| --- | --- |
| RF433 Button Manager management token | Paste into the app's login screen. |
| Complete Home Assistant webhook URL | Paste into the button's **Webhook URL** field. |
| Home Assistant webhook ID only | Use the helper together with your Home Assistant base URL. |

Keep all three private. None needs to be posted in an issue or sent to an AI agent.

Leave **Enabled** off and click **Save button**. If the button says **Save & allow
destination**, check that the displayed server address is your intended Home
Assistant server before clicking it. This permits the app to send requests to
that server. Saving alone does not send a request or switch on the light.

### 4. Test the automation, then enable physical presses

1. When you are ready for the light to turn on, click **Test saved action**, then
   confirm **Send test**. **This sends a real request, even with Enabled off.**
2. Check the light and the app's event monitor. This test checks the saved webhook
   connection; it does not test radio reception.
3. If the test works, turn on **Enabled** and click **Save button** again. A toggle
   change is not applied until you save it.
4. Press and release the physical button. Confirm that the app recognizes it and
   Home Assistant performs the action. If the light is already on, turn it off in
   Home Assistant before testing the button so the result is visible.

Repeat for each button/automation you want to assign. The service continues
listening after you close the browser, as long as the Linux computer and Home
Assistant are running. Closing the browser does not turn off enabled button actions.

### If it does not work, check which step failed

| What you observe | What to check next |
| --- | --- |
| The app login screen does not open | Recheck **Open the interface** above, the app service and your SSH tunnel or configured LAN address. |
| Receiver disconnected or error | Check the USB connection, selected tuner, permissions and whether another program owns the receiver. See [operations](OPERATIONS.md). |
| Connected, but learning fails | Reception alone is not a decoded press. Use **Inspect signal** and the learning/compatibility guides; do not invent a signal code. |
| Test saved action fails | Check the complete webhook URL, reachability from the Linux host, POST permission and allowed destination. See the event monitor for the request result. |
| A request succeeds but the light does not change | Check that the Home Assistant automation is enabled, its conditions/actions are correct and its trace shows the expected run. A successful web request alone does not prove the light changed. |
| Manual test works, physical press does not | Check the learned mapping, decoded signal events and that **Enabled** was saved. The manual test bypasses the RF button. |

## Update an existing installation

Use [UPGRADING.md](UPGRADING.md) for the migration from an older managed
installation. Leave the app running, finish learning/inspection, unpack the new
package into a fresh directory and run the supplied updater. It records, disables
and restores enabled actions automatically. Keep the printed rollback snapshot.
Downloading a package does not change your running server.

## Developers and AI coding agents

Start with [AGENTS.md](../AGENTS.md), [DEVELOPMENT.md](DEVELOPMENT.md) and
[CONTRIBUTING.md](../CONTRIBUTING.md). Use current code and reproducible tests; keep
private configuration and RF captures out of Git. Report hardware tests separately
from simulated or replayed tests. The source, MIT license and full Git history are
included so others can inspect, extend and fork the project.
