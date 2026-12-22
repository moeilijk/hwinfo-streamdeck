# Release Process

Before changing `manifest.json`, creating a tag, building release artifacts, or publishing a GitHub release, state the proposed next version and justify it.

The version rationale must include:

- The current latest release and tag.
- The scope of the changes being released.
- Why the proposed `MAJOR.MINOR.PATCH` level fits semantic versioning expectations.
- The exact manifest `Version` value to use, including the fourth Elgato build component.
- The exact Git tag to create.

Wait for explicit approval of that version rationale before making any release-version changes or running release commands.

Issues are issues, in every workflow. A GitHub issue is the tracked work item with its own lifecycle, not a note, an internal document, or a passing remark: it is created (text approved first), labeled and assigned, referenced from the branch, commits, PRs, and release notes, updated in the issue itself on progress or blockers, and closed only as part of the publish flow after explicit approval. An issue is a reminder for work we will do later. Anything that can be fixed right now, or is already built, gets no issue: fix it, test it, commit it. Where an issue exists, internal documents under `docs/` do not replace it.

When a hardware test has been approved and the related change is committed and pushed, handle the corresponding GitHub issue as part of the same publish flow. Close it when the release/publish completes, or update it with the exact remaining blocker if it cannot be closed yet.

Release notes must follow the same structure as recent releases:

- Use a user-facing feature or "What's changed" heading.
- Group entries under sections such as "New features", "Improvements", or "Bug fixes" when useful.
- Always include a "Downloads" section listing the release artifact (`com.moeilijk.hwinfo-X.Y.Z.streamDeckPlugin`); there is no Linux artifact for this plugin.
- Do not include a validation section; validation belongs in the final assistant summary, not in public release notes.

Elgato Marketplace release notes are separate from GitHub release notes. The plugin is Windows-only, so do not mention Linux, OpenDeck, release artifacts, downloads, validation, GitHub tags, commits, or hardware-test details there.

Use the existing Marketplace v1.7 style:

```markdown
## What's new

### Feature title
Short user-facing explanation.

### Feature title
Short user-facing explanation.

## Fixes
- Short fix or compatibility note.
```

For Marketplace updates, write only the Windows-relevant delta since the currently published Marketplace version.

A Marketplace version has rules that Elgato does not document. They were measured in December 2026:

- Keep the Marketplace release notes under 1500 characters, line breaks included. The longest notes found on 24 published plugin pages were 1508 bytes.
- Maker Console refuses a package whose manifest has `Software.MinimumVersion` below `7.1` ("Stream Deck 7.1 or higher is required"). `streamdeck validate` does not catch this, so check the manifest in the package before the upload.
- Elgato reviews a submission before it is live. `marketplace-version.txt` changes when the listing shows the new version, not at the upload.

The first release of a new major is `X.0.0`, also when an earlier number of the previous major was withdrawn: the number shows that the Marketplace gets something new.

### Marketplace status

The moeilijk Marketplace listing "HWiNFO" is live (published 31 July 2026 at version 3.1.1):

`https://marketplace.elgato.com/product/hwinfo-ddc05aee-a12f-4d7a-a098-30f0119edd9c`

Look up its version on that page (Version and "Last Updated" fields) and write the Marketplace changelog as the Windows-relevant delta since that version. The older "HWiNFO" listing on the Marketplace belongs to the exension maker account and is not ours: never write changelogs against it or propose releasing under its identity.

## Binaries

Windows reputation services (Smart App Control, SmartScreen, Defender cloud protection) judge unsigned files by hash, so a release does not ship new hashes for `hwinfo.exe` and `hwinfo-bridge.exe` without a reason (issue #126). Security comes first: a known vulnerability in the old binaries is always a reason.

- Both binaries are built with `-trimpath -buildvcs=false`. The same source, dependencies and toolchain give the same bytes, whatever the build directory and whatever the commit. `make reproducible` checks this by building from two clones in different directories, one of them with an extra commit that touches no Go code; CI runs it on every push.
- Release binaries are built in the pinned environment of `scripts/release-builder/Dockerfile` (`scripts/build-release-binaries.sh`, docker or podman): the base image by digest, the Ubuntu archive by snapshot date, the mingw-w64 packages by version, the Go distribution by checksum. The machine that releases and CI therefore produce the same bytes. `scripts/check-builder-updates.sh` reports when Ubuntu has newer mingw-w64 packages than the pinned ones; to take them, move the snapshot date, the base digest and the package versions in the Dockerfile forward.
- `make release` runs `scripts/release-binaries.sh` after the build. When the project's own Go code behind the two binaries is unchanged since the previous release tag, the script puts that release's binaries back in the plugin directory, byte for byte, so only the plugin files (manifest, Property Inspector, images) differ. Test files are not compiled in and never count as a change.
- The old binaries are only reused after `scripts/scan-release.sh` has downloaded them, found their SHA-256 equal to the one recorded for that release in `release-hashes.txt`, and scanned them with `govulncheck -mode=binary` without a finding. With a finding the freshly built binaries ship instead, so a dependency or toolchain update that fixes something in the old binaries goes out with this release. When the hashes are missing or different, or the download or the scanner fails, the release stops; it never falls back to reusing unverified binaries.
- Dependency and toolchain updates without a known vulnerability stay on `main` and go out with the next release that changes the Go code. `REBUILD_BINARIES=1 make release` ships fresh binaries regardless.
- `make release` records the hashes of what it ships in `release-hashes.txt` under the version from the manifest, with the release the binaries were built for. Run it before the release commit and commit that file with the release.
- For a version that is already tagged, `make release` records nothing. It compares the binaries with the hashes recorded for that version and stops when they differ, so different bytes never ship under a released version: bump the version instead.
- The binaries do not carry their commit. `make verify-release TAG=vX.Y.Z` rebuilds the release the binaries were built for from its tag, in the pinned environment of that tag, and compares the result with `release-hashes.txt`. Releases up to 3.1.4 predate the pinned environment and cannot be rebuilt this way.
- `marketplace-version.txt` holds the version that is live on the Elgato Marketplace. Update it when a Marketplace submission is published.
- The "Release scan" workflow runs every week: the hash check and `govulncheck` on the latest GitHub release and on the Marketplace version, the rebuild of the latest release, and the check for newer mingw-w64 packages. A failing job means a new release (or Marketplace update) is due, or the record does not match what is published.

## Antivirus check

Every packed artifact is scanned before it is published (issue #116). `make release` runs `make av-check` on the artifact it just packed; a detection fails the build, and the release must not be published until the cause is understood. `make av-check` can also be run on its own, and `scripts/av-check.sh <package>` on any package, for example a previously published asset after a definitions update.

The check scans the `.streamDeckPlugin` package and the `hwinfo.exe` and `hwinfo-bridge.exe` inside it:

- Microsoft Defender engine with the current definitions, offline, under wine64 (`scripts/defender-scan.sh`). This always runs and is the hard gate. It covers signatures and local heuristics only; Defender's cloud/ML verdicts (detection names ending in `!ml`) need a real Windows with Defender and cloud protection. It needs `wine64`, `x86_64-w64-mingw32-gcc`, `7z` and `curl`; the first run downloads about 220 MB of definitions into `~/.cache/defender-scan`, refreshed after 24 hours or with `--update`.
- The real Microsoft Defender, cloud protection included, in a disposable Windows 11 VM on QEMU/KVM (`scripts/defender-vm.sh`), run from Linux/WSL without anything on the Windows side. This is the only scan that produces Defender's cloud/ML verdicts. One-time setup: `scripts/defender-vm.sh create --iso <Windows 11 ISO>` installs Windows unattended and an OpenSSH server for host control, `prepare` updates the Defender platform, reboots so the platform switch is committed, updates the definitions and validates the cloud connection, `clean` freezes that disk as the baseline. Every `scan` boots a throwaway copy of the baseline, brings the definitions up to the version asked for first (the guest installs its own update a few minutes after every boot and holds the installer lock meanwhile, so the scan waits for that and updates what is left), then copies the files in (real-time protection judges them on write), runs `MpCmdRun.exe` without remediation, collects detections, versions and the Defender event log, and discards the copy. The VM scan fails (it does not count as clean) when its definitions end up below the version the offline engine just downloaded. `make av-check` runs it automatically when the baseline exists (`~/.cache/defender-vm`, or `DEFENDER_VM_DIR`). Needs `qemu-system-x86_64` with `/dev/kvm`, `swtpm` and `xorrisofs`; the VM takes about 25 GB.
- VirusTotal hash lookup (`scripts/virustotal-file.js`) when `VIRUSTOTAL_APIKEY` is set; `AV_CHECK_FLAGS=--reanalyze` asks VirusTotal to rescan an already known file with the current engines.
- OPSWAT MetaDefender Cloud and Kaspersky OpenTIP (`scripts/av-online-check.js`) when `METADEFENDER_APIKEY` and `OPENTIP_APIKEY` are set.

The keys are read from the environment or from `~/.config/av-check/av.env` (`KEY=value` lines). That file is shared with lhm-streamdeck and any other project that uses this check, and stays outside the repositories. Override the path with `AV_CHECK_ENV`.

Nothing is uploaded unless `AV_CHECK_FLAGS=--upload` is passed; uploading shares the file with the vendors before the release exists. Reports are written to `build/av-reports/<package>-<timestamp>/` with a `summary.md`.

Scan the package, not only the executables: a signature can match the zip container while every file inside is clean (that happened with 3.1.1).

### Reporting a false positive

No vendor offers an API for this; each has a form or an address. Report as the software developer, with the file, its SHA-256, the detection name and the source repository.

- Microsoft Defender: https://www.microsoft.com/en-us/wdsi/filesubmission (choose "Software developer"; track at https://www.microsoft.com/wdsi/submissionhistory)
- Bitdefender: https://www.bitdefender.com/submit/
- Kaspersky: https://opentip.kaspersky.com/ (submit for reanalysis) or newvirus@kaspersky.com
- Trend Micro: https://www.trendmicro.com/en_us/about/legal/detection-reevaluation.html
- Symantec/Broadcom: https://symsubmit.symantec.com/
- Sophos: https://support.sophos.com/support/s/filesubmission
- McAfee/Trellix: datasubmission@trellix.com
- ESET: samples@eset.com
- Avast: https://www.avast.com/report-false-positive; AVG: https://www.avg.com/false-positive-file-form
- Malwarebytes: https://forums.malwarebytes.com/forum/122-false-positives/
- F-Secure: https://www.f-secure.com/en/business/support-and-downloads/submit-a-sample

## Steps

1. Confirm the release scope and current latest release.
2. Propose and justify the next version.
3. Wait for explicit approval of the version rationale.
4. Update `Version` in `com.moeilijk.hwinfo.sdPlugin/manifest.json` to `MAJOR.MINOR.PATCH.0`.
5. Run `make release`. It decides which binaries ship, records their hashes in `release-hashes.txt`, packs the artifact and runs the antivirus check on it; a detection stops the release. It keeps the Linux binaries of the test emulator out of the package and stops when one is in it (`scripts/verify-windows-package.py`).
6. Commit and push the release changes, `release-hashes.txt` included.
7. Handle the GitHub issue or issues included in the committed scope.
8. Create the GitHub release with tag `vMAJOR.MINOR.PATCH`, English release notes, and the artifact attached:
   - `com.moeilijk.hwinfo-MAJOR.MINOR.PATCH.streamDeckPlugin`
9. Confirm that the issue state matches the published release scope.
