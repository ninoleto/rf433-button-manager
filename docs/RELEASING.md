# Packaging and release procedure

**One regular release per version for both components.** Work in `develop`. Keep `main` on reviewed source. HACS reads this repository's regular releases. Every regular tag must include the complete integration and Linux source.

1. Update `internal/app/engine.go` and `custom_components/rf433_button_manager/manifest.json` together. Point the manifest documentation to the same tag. Keep the domain, entry and unique IDs stable. Update the in-app HACS guide, README, install and update commands, HACS instructions, changelog and handoff.
2. Run `python3 scripts/check-release.py`. Confirm that `hacs.json` and the component directory remain in the release tree. Review migrations and add the last stable version to rollback tests when appropriate.
3. Review incoming changes and both branch histories before a merge. Keep both parents. Record physical observations separately in [Hardware tests](HARDWARE-TESTS.md).

## Before packaging

1. Read AGENTS.md and review the diff against the last published commit. Preserve
   installed user data and avoid real USB/webhooks during software tests.
2. Run `make check` with the checksum-pinned public RF fixtures. Run the optional
   private capture replay without committing its input. Run the real browser
   suite where Chromium is available and report any blocked check explicitly.
3. Update TEST-REPORT.md with actual results, not intended outcomes. Physical
   receiving, webhook results, multiple tuners, USB recovery and soak tests are
   separate evidence. A software pass does not authorize a stable label.
4. Review current files and complete outgoing history for secrets and private RF
   identifiers. Exclude databases, tokens, private environment/TLS files, backups,
   captures, toolchains and scratch helper files.
5. Commit reviewed changes. Build with the exact documented Go toolchain and
   Makefile flags. Collect notices without changing dependencies.

```sh
make check
make build
python3 scripts/collect-notices.py --output dist/THIRD_PARTY_NOTICES.txt
python3 scripts/package-release.py --notices dist/THIRD_PARTY_NOTICES.txt --output dist
```

The packager requires clean tracked source, records the tested HEAD commit and
binary hash, and includes source, full reachable commit history, license notices
and a SHA256SUMS covering every packaged file except itself. The bundle exposes
that exact commit as `main`, independent of the development branch name.

Write a companion `.zip.sha256` using the archive's basename. Verify extraction,
all internal checksums and `--version` from a fresh directory. Clone the included
bundle with `git clone --branch main`, build from it using the same toolchain and
compare the executable SHA-256. Do not replace an already distributed archive.

## GitHub publication

1. Confirm the maintainer authorized the intended version and release type. Check for an existing tag and release. Never move tags, replace assets or force-push. Preserve historical releases.
2. Require successful **build-and-test** and **Home Assistant** push runs on the same `develop` commit. Inspect the logs, including Ubuntu playback, browser checks, rollback, package verification and isolated HA runtime. Record unavailable private or physical checks separately.
3. Use the verified `rf433-linux-amd64` artifact from that Linux run. Extract its outer Actions ZIP. Check the inner ZIP, checksum, release.json commit, executable version and integration manifest. Publish only the inner ZIP and its matching `.zip.sha256` file.
4. Fast-forward `main` to the tested commit after checking for intervening changes. Create the tag at that exact SHA. A regular release should be marked Latest. Label test releases as prereleases. Include installation, upgrade and HACS links, equipment limits, changelog, source commit, CI runs and SHA-256 in the release notes.
5. Verify the tag, GitHub Latest, HACS-visible regular release, manifest and asset names. Download the public ZIP and checksum anonymously and verify both against the tested artifact. Document any failed checks. Leave running installations alone.
