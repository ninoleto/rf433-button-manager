# RF433 Button Manager: coding-agent guide

**Helping someone install or troubleshoot?** Start with [the Linux installation assistant guide](docs/AI-INSTALL.md). Check the receiver host, existing service and separate `rtl_433` dependency before recommending commands. Native Home Assistant support in v0.5.0 is for sensors only. Use webhooks for buttons.

Read [HANDOFF.md](HANDOFF.md) for the current support and development paths.
RF433 Button Manager **0.5.0** combines the Linux service and the HACS sensor
integration in one release. Keep both versions synchronized. Use `develop` for
new work and `main` for published source. Never publish a regular tag without
`hacs.json` and `custom_components/rf433_button_manager/`.

- For local sensor readings, use [Sensors](docs/SENSORS.md). For Home Assistant sensors, use [the HACS guide](docs/HOME_ASSISTANT.md). No webhook, YAML or second decoder is needed for HACS.
- Buttons still use webhooks. Never reprogram a working remote just to upgrade.
- The receiver dashboard uses the management token. The integration uses a separate read-only sensor token. Keep both private. Preserve the sensor settings file alongside the database. Keep sensor history outside Config and SQLite.
- [Getting started](docs/GETTING-STARTED.md) covers new systems. Use [Upgrading](docs/UPGRADING.md) for existing installs. Source changes and publication do not authorize deployment.

Current folders, executable, service, Go module and data paths use
`rf433-button-manager`. The prebuilt updater explicitly migrates legacy
`rf-button-manager` installations with stopped-state backup and rollback. Preserve
legacy names only where needed to recognize old installations or describe history.
Never silently replace published archives, move tags, erase data or bypass a
migration conflict. The system account remains `rfbutton`; its numeric identity
and existing USB access must survive the rename.

Native Linux receive-only 433.92 MHz service: one RTL-SDR, supervised `rtl_433`,
embedded browser UI, SQLite configuration and guarded HTTP actions. Source work
is not permission to operate a receiver, restart a host service or send a real
webhook. The current user determines deployment authorization.

## Start here: developers and AI coding agents

This is an AI-assisted ("vibe coded") community project for receiving 433 MHz
buttons with RTL-SDR/rtl_433 and triggering Home Assistant webhooks. AI-generated
code and prose need review against the implementation. Do not treat generated
documentation, old handoffs or synthetic test results as hardware proof.

Read [Getting started](docs/GETTING-STARTED.md) for the user flow, including the
server-side login token. Read this file and DEVELOPMENT before making changes.
Inspect the current checkout/version and preserve operator configuration.

## Explain setup to a first-time user

Use [Getting started](docs/GETTING-STARTED.md) as the user walkthrough. Name the
computer or application where each step happens before giving a command or click.
Explain that `rtl_433` and RF433 Button Manager are two separately installed
programs on the Linux computer with the USB receiver. Install/check `rtl_433`
first; the app installer does not supply it. After setup, the app starts and
supervises the decoder. Do not tell users to run a competing receiver process.

For Home Assistant users, Home Assistant is installed separately and it may run on the same
machine or elsewhere on the LAN. Its built-in Webhook trigger needs no additional
integration. Explain a webhook as a private automation address, then distinguish
the complete URL, its webhook ID and our app's management token. Never ask users
to paste those secrets into chat. Do not confuse the app address on port 8787 with
the Home Assistant address, or copy an author's LAN IP into someone else's setup.

Use actual interface labels and explain expected results and the next step after
an error. Include saving after toggling Enabled. State that Test saved action
sends a real request. Explain unfamiliar terms instead of compressing required
steps into phrases such as "app plus decoder". Initial installation needs a Linux
terminal; routine learning and button assignment should stay in the browser.

## Project map and authoritative guides

- `cmd/rf433-button-manager/main.go`: flags, token, data lock, shutdown and receiver
  reload. [README](README.md): purpose, requirements and first installation.
- `internal/receiver/`: sysfs inventory, child ownership, stream parsing, profiles
  and file replay. [RECEIVERS](docs/RECEIVERS.md), [LEARNING](docs/LEARNING.md).
- `internal/app/`: `model.go` validation/schema, `store.go` SQLite, `engine.go`
  matching/CRUD, `learning.go` lifecycle, `webhook.go` dispatch, `http.go` routes.
  [ARCHITECTURE](docs/ARCHITECTURE.md), [CONFIGURATION](docs/CONFIGURATION.md),
  [API](docs/API.md) define processing, storage and wire contracts.
- `internal/management/`: live token verification/rotation, staged network
  listeners and private TLS storage. Read [NETWORK.md](docs/NETWORK.md).
- `internal/webui/static/`: embedded HTML/CSS/JS; rebuild after edits.
  `learning.test.cjs` uses a DOM adapter; `ui.test.cjs` is optional Chromium testing.
- `deploy/`, `scripts/`: scoped installation, updates, tests and packaging.
  [OPERATIONS](docs/OPERATIONS.md), [DEVELOPMENT](docs/DEVELOPMENT.md),
  [RELEASING](docs/RELEASING.md), [CONTRIBUTING](CONTRIBUTING.md), [SECURITY](SECURITY.md).

## Build and check

Use Go **1.27.3** (`go.mod` minimum 1.27.0), Node.js **20+**, and Linux.
The documented Ubuntu 24.04 baseline is Python **3.12**, Git **2.43**, GNU Make
**4.3**, Bash **5.2** and GCC **13** (needed for race tests, not the static build).
Offline replay targets independently installed `rtl_433` **23.11**. Do not upgrade
the runtime host's packages to perform source work. No npm build is required.

From a clean checkout, run `python3 scripts/check-release.py` and the following checks. Use both workflows described in [Releasing](docs/RELEASING.md) before publishing.

```sh
export GOTOOLCHAIN=local
go mod download
go mod verify
test -z "$(gofmt -l cmd internal)"
python3 scripts/fetch-rf-testdata.py /tmp/rfb-rf-tests
RFB_RF_TESTDATA=/tmp/rfb-rf-tests make check
make build
./bin/rf433-button-manager --version
```

`make check` runs `go test -race -count=1 -timeout=2m ./...`, vet, Node controller
checks and deployment/history/updater simulations. A targeted check is
`make test TEST_PACKAGES=./internal/receiver`; format Go edits with `gofmt`.
Tests use disposable state, fake USB/processes, file replay and local HTTP servers.
Socket restrictions or absent fixtures are blocked/skipped checks, never passes.
Private replay inputs are optional and must stay outside Git. See DEVELOPMENT for
the separate browser harness and reproducibility procedure; report what ran.

## Compatibility and preservation

- Schema **2** persists remotes, button identities, profiles and settings. Schema 1
  migrates on validated open/restore; unknown schemas fail. Do not clear data on
  validation failure or change profile IDs/normalization casually.
- Preserve mappings, enabled flags, exact legacy decoder/protocol settings,
  receiver serial, webhook fields, token and `manager.env`. Settings/button PUTs
  replace full objects; retain untouched fields. Logical restore deliberately
  disables actions and clears `last_received`; it excludes token/events.
- Save validated configuration before exposing changes. Retain atomic profile and
  mapping saves and atomic button and destination approvals. Schema changes need
  migration, backup and rollback documentation/tests; pre-0.2 binaries reject schema 2.
- Keep old checkouts, archives and history. Restore bundles into fresh directories
  with `git clone --branch main`; never force-push, overwrite remote work or retag
  a distributed ZIP to a later documentation commit. Follow RELEASING.

## Receiver and action safety

- Source/documentation work does not authorize installation, restart, receiver
  access, real webhook tests or unrelated service changes. Follow the current
  user's scope. Never run the agent/application as root to bypass restrictions.
- At most one owned live `rtl_433` child and one bounded file-replay child. Cancel
  and join the old live process group/readers before replacement. Use explicit argv,
  `-c /dev/null`; offline analysis requires `-r FILE` and must never select USB.
- Select by unique serial; automatic mode requires a singleton. Missing/duplicate
  serials must not fall back to another tuner. USB ports/bus numbers are observations,
  not persisted selectors. Never blanket-kill RF tools, reset hubs or rewrite EEPROM.
- Learning/inspection wait for in-flight actions and suppress all new actions,
  including manual tests, through receiver-generation and replay-worker cleanup.
  Preserve fixed time/work bounds, three separately armed matching presses,
  explicit confirmation, overlap rejection and disabled newly learned mappings.
  Cancel/failure preserves old mappings; inspection cannot save one.
- Preserve sliding debounce, epoch/storage gates, one pending action per button,
  eight globally, no redirects/proxy/retry/queue/replay. Saving never sends a webhook.
  Manual Test can send while a button is disabled; demo blocks real delivery.
  A timeout leaves outcome unknown. Never use production endpoints in automation.

## Publication and evidence

Never commit credentials, tokens, databases/WAL/SHM, private configuration/backups,
RF recordings/identifiers, production screenshots or host logs. Review current
files **and all outgoing history**; `.gitignore` cannot sanitize history. The two
committed pulse fixtures and historical screenshots are explicitly synthetic.
Keep MIT attribution and dependency notices with binaries.

During 0.5 development the maintainer observed Emax and Nexus readings in Home Assistant on a Zorin OS 18.2 setup. Other sensor types need field validation. The earlier button trials used **Zorin OS 18.1 (Linux x86_64)** with
one RTL2838/R820T receiver and rtl_433 23.11. Ubuntu CI is automated software
verification, not a claim of hardware acceptance on Ubuntu or other distributions.
The operator reports nine configured button assignments and working webhooks on
his existing equipment. Test.6 was installed and exercised with all six remote
buttons; intermittent misses remain unresolved. The final 0.4.0 runtime changes
only presentation and version metadata. Physical multi-tuner, USB/hub
recovery, soak and broader compatibility remain unverified. Do not promise every
Amazon button works. [TEST-REPORT](docs/TEST-REPORT.md) records software evidence;
[HARDWARE-TESTS](docs/HARDWARE-TESTS.md) requires actual operator observations.
Green CI, repeated recording playback and a connected indicator are not physical
acceptance. Upload assets only after CI succeeds for the exact tagged packaged
commit; keep new development releases marked prerelease. On 30 October 2026,
the maintainer requested RC1 as a regular GitHub release after reporting several
days of successful everyday use on his equipment, then authorized a version-only
rebuild as `0.3.8-rc.1` to align the app and ZIP names. Preserve older published
tags and archives. RC1 is not a stable acceptance claim or a completed formal soak
test. Existing 0.3.8-dev installations do not need an update. See RELEASING.

Group related onboarding, naming and documentation fixes into one reviewed release.
Documentation-only changes can be committed without a new binary release. Before
publishing, review first installation, first login, update and download instructions
together. Remove superseded release pages/assets only when the user explicitly
requests it, after verifying the replacement; preserve tags and Git history.
