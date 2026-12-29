# Physical hardware observations

## 0.5 development observations · 29 December 2026

The maintainer observed Emax EM3551H and Nexus-TH readings in the Linux dashboard and Home Assistant on a Zorin OS 18.2 host using an RTL-SDR receiver. The two sources showed distinct battery flags and current reports. These observations establish receipt and display during development. Sensor accuracy, transmitter identity and the final packaged binary have no independent physical validation. Other sensor types have software test coverage only. No new long-duration, multi-tuner or USB recovery result was recorded.

## 0.4.0: observations on the maintainer's equipment

The maintainer installed test.6 on Zorin OS 18.1 (Linux x86_64), using one
RTL2838/R820T receiver with rtl_433 23.11. The existing setup has nine configured
button assignments; the detailed November 1 comparison exercised one six-button
remote from another room. The final 0.4.0 runtime differs from test.6 only in UI
presentation and version metadata. It does not add a new RF tuning change.

| Observed trial | Result | Evidence limit |
| --- | --- | --- |
| B OFF, three recorded ten-press runs | 10, 7 and 10 recognized | Each recognized press had one HTTP 200 result; no duplicate actions in these recordings. |
| C OFF, two recorded ten-press runs | 10 and 10 recognized | Each recognized press had one HTTP 200 result; this does not establish reliability in every position. |
| C OFF, recording off | Operator reported 9/10, then 10/10 | No recording of the missed attempt; no proven recording-dependent change. |
| Later informal use of all six buttons | Operator reported only one remaining miss | Attempt count was not recorded, so no overall success percentage can be calculated. |

Intermittent misses remain unresolved. Successful HTTP responses are request
acceptance, not independent confirmation of a light/device state. Earlier failed
recordings also contain incomplete pulse bursts; the software cannot establish
missing payload bits. Position, grip, interference, hardware and downstream
automation remain possible factors, not proven diagnoses for every miss.

The maintainer has chosen a regular 0.4.0 release with these limits documented.
No additional equipment is available for this development cycle. Multi-tuner,
hub recovery, other receiver/remote combinations and a formal extended soak
remain unverified. The historical checklist below is retained as a future test
matrix; its NOT RUN entries are not reclassified by the release decision.

## Historical acceptance: 0.3.6-dev publication

The operator tested three assigned home buttons and their webhooks and accepted
the latest interface within the testing available. This is an operator report,
not an independently repeated test or a complete pass of the matrix below.
Physical multi-tuner selection, USB/hub recovery, soak and broader compatibility
remain unverified. That version was a development prerelease. Earlier
version-specific reports below retain their original, narrower observations;
their pending interface checks are superseded only by this limited acceptance.

## Receiver selector acceptance additions (0.3.6-dev)

Pending operator execution: with two uniquely serialized tuners connected, choose
one in Settings and verify dashboard name/serial/port, actual owned rtl_433 selector
and reception. Repeat for the other, checking existing assignments and webhook
configuration remain unchanged. Disconnect the selected tuner only with operator
participation: acquisition must wait for it and never fall back. Reconnect/move
that tuner and verify recovery. Check duplicate-serial and no-serial limitations
against [RECEIVERS.md](RECEIVERS.md). Do not claim these physical cases passed from
simulated supervision tests. Existing three-button success remains operator-reported.


**0.3.4-dev, operator report 2026-10-25:** all three currently available home
buttons work and webhook handling is reported good. Product model/revision names
and independent destination traces are not supplied. Record this as operator
acceptance for those three devices, not universal Amazon compatibility or a USB
recovery pass. The new 0.3.5 inspection view still needs its live browser check.

**0.3.3-dev:** operator terminal tests confirm live decoding of two separate
switches with measured settings. Updated GUI learning, physical webhook effects
and receiver recovery remain pending. The future Amazon remote has not been
tested. Offline replay and local HTTP tests are recorded in TEST-REPORT.md.

**0.3.0-dev: physical validation pending.** Real upstream recordings have been
replayed successfully, including software learning, persistence and a localhost
webhook. These tests do not prove operation with the operator's remote or the new
Amazon switch. After updating, verify the version in the learning dialog, perform
three separate A ON presses, save with actions disabled, and check normal matching
before deliberately configuring/testing a real webhook. Receiver-only reconnect
and hub/port recovery tests still require the operator.


**0.2.2-dev background correction: no new physical pass.** The operator started
learning on 0.2.1-dev / `9c700312` without pressing a button; an undecodable background
OOK recording incorrectly ended the session. That software failure is reproduced
and corrected in [BACKGROUND-LEARNING.md](BACKGROUND-LEARNING.md). Compatibility
with the intended remote remains unverified until the installed correction completes
the GUI workflow with the operator. Synthetic IQ/replay/regression tests are not
physical button or USB evidence.

**0.2.1-dev capture correction: physical learning remains pending.** The operator
reported an unsuccessful A ON attempt on installed 0.2.0-dev / 413ac5b. Its generic
unsupported notice and zero counters were faulty diagnostics, not evidence that
the remote is unsupported. The correction has software/synthetic-IQ evidence only;
see [CAPTURE-INVESTIGATION.md](CAPTURE-INVESTIGATION.md). No new physical test is
claimed for this correction. The operator's
2026-10-25 baseline confirms the 0.1 service installation/authentication/configuration
persistence and receiver sample acquisition after one receiver-only reconnect.
That is not a completed physical decoding, webhook or port/hub recovery matrix.
The rows below require their full listed evidence; no row passes from a build.

This checklist deliberately distinguishes physical
evidence from unit tests with fake sysfs entries or fake decoder processes. Do not
mark a row passed based on simulation, a successful build or a working web GUI.

Record app commit/version, binary SHA-256, ZORIN OS/kernel, `rtl_433` version,
receiver VID/PID/serial, exact decoder specification, sample JSON and timestamps.
Keep webhook credentials out of reports. Perform host/hardware checks only within
the current operator-authorized scope. Coordinate stopping another receiver owner,
reconnecting hardware, changing Home Assistant or rebooting the server separately.

Use a harmless, observable Home Assistant action for acceptance. Keep its existing
automation unchanged unless an explicit change is separately approved. Observe
Home Assistant traces and application events together; HTTP 2xx alone does not
prove that the desired physical state changed.

| Scenario | Procedure | Required evidence | Result |
| --- | --- | --- | --- |
| Baseline ownership | Start manager after the approved handover | One owned `rtl_433`, correct serial, connected status, existing Docker services unchanged | NOT RUN |
| Browser capture cancellation | Cancel during capture/analysis and after a candidate | Normal reception restored; one live owner; previous mapping unchanged; no learning-time webhook | NOT RUN |
| Browser unsupported/mismatch | Send an unsupported or different signal in an agreed test | Visible explanation, retry/diagnostics, no provisional profile saved | NOT RUN |
| Six-button mapping | Learn A/B/C ON and OFF with three separate presses each | Six stable unique identifiers, expected raw JSON, no learning-time actions | NOT RUN |
| Unrelated signal | Transmit a different remote/button during learning | Candidate inspection/mismatch prevents silent acceptance; no webhook | NOT RUN |
| Duplicate mapping | Try learning a saved button onto another button | Conflict shown; previous mapping retained | NOT RUN |
| Held button | Hold one physical button for at least 10 seconds | One action for continuous repeated frames, no periodic retrigger | NOT RUN |
| Rapid presses | Release fully, press again across configured debounce interval | One action per valid separated press; interval documented | NOT RUN |
| Learning while action running | Begin learning around an in-flight test action | UI/action behavior matches documented suppression boundary; no new dispatch after learning starts | NOT RUN |
| Browser closed | Close all management tabs, press each remote button | Actions continue correctly | NOT RUN |
| Unplug while idle | Disconnect receiver without RF traffic | Timely disconnected/recovering status, no busy restart loop | NOT RUN |
| Same-port reconnect | Reconnect the receiver to the original port | Automatic recovery and one successful button action | NOT RUN |
| Different-port reconnect | Move receiver to another USB port | Automatic recovery without path edits or service restart | NOT RUN |
| Different-hub reconnect | Move receiver through a different powered hub | Automatic recovery; hub/power details and recovery time recorded | NOT RUN |
| Brief disappearance | Replug quickly during child restart/backoff | At most one decoder owner; eventual recovery | NOT RUN |
| Decoder crash | Terminate only the application's decoder child in an approved test | Application detects exit, backs off, starts one replacement | NOT RUN |
| Application restart | Restart only RF433 Button Manager | Mappings survive; no queued actions replayed; receiver reacquired | NOT RUN |
| Server reboot | Reboot ZORIN in an approved window | Service starts automatically; hardware and mappings recover; other services healthy | NOT RUN |
| Long RF silence | Leave receiver idle for at least 30 minutes | No spurious disconnection solely because no buttons were pressed | NOT RUN |
| Ambiguous receivers | Attach two supported receivers with unusable/duplicate serials | Clear error, no guessed receiver acquisition | NOT RUN |
| Unique receiver choice | Attach two uniquely identified receivers, select intended serial | Correct receiver only, stable after port changes | NOT RUN |
| Slow/failed endpoint | Use a controlled test endpoint with delay/error | Bounded resource use, timeout/error recorded, no automatic retry | NOT RUN |
| Restart during action | Restart during a deliberately slow harmless webhook | No replay; outcome ambiguity accurately reported | NOT RUN |
| Backup and restore | Export, alter a test configuration, restore export | Mapping preservation; restored actions disabled until reviewed | NOT RUN |
| Upgrade | Apply an approved replacement binary | Existing data and token retained; one receiver process | NOT RUN |
| Uninstall | Apply uninstall in an approved maintenance window | Only owned service/files removed; state preserved; other services untouched | NOT RUN |

Fix reproduced software failures and rerun the relevant checks before publishing.
Record operator observations separately from the still-unexecuted formal matrix.
If a hardware topology or protocol was not tested, name that limitation in the
release notes rather than claiming all receivers and hubs are supported.
