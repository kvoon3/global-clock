# Releasing

Signed builds, the Windows installer and the macOS package come from
`go tool mygo build`. The macOS package is built and uploaded by
`.github/workflows/release.yml` on `v<version>` tags.

## The one rule

Every release must carry the update manifest of **every macOS target it has
ever shipped**, currently `darwin/arm64` and `darwin/universal`, plus the
Windows one, `update-windows-amd64.json`. A build bakes its feed,
`releases/latest/download/update-<target>.json`, into the binary at build
time, and that target never changes for that install. A release that lacks a
target's manifest makes those installs read a 404 as "no release yet" — not
an error — and they stay on their version silently. That is how 0.4.0
(universal, built by hand before the CI existed) never saw 0.5.0 (arm64,
built by CI): the release had `update-darwin-arm64.json` but no
`update-darwin-universal.json`. `release.yml` fails when a release misses a
manifest or serves the wrong version; do not narrow the platform list of a
release without a plan for the installs whose feeds point at the dropped
manifests.

Versions have one source, `mygo.json`: `mygo build` stamps it into the
bundle, the binary and the manifests, and a test keeps it equal to
`appVersion` in `main.go` (which packaged builds only use as a fallback).

Never build a release with `GOFLAGS=-tags=devbadge` in the environment or
`MYGO_LDFLAGS` carrying `-X main.devBranch=…`: `mygo build` forwards both,
and either ships the dev-instance badge in the installed binary.

## Signing setup

The Windows release uses a self-signed code-signing certificate generated on
the Windows machine and kept outside the repository.

- `C:\Users\a1176\AppData\Roaming\mygo\codesign\global-clock-codesign.pfx`
- `C:\Users\a1176\AppData\Roaming\mygo\codesign\global-clock-codesign.pwd`
- `C:\Users\a1176\AppData\Roaming\mygo\codesign\global-clock-codesign.cer`
  (public; thumbprint `AE3ED398A783B5A244385E93F6EB902C55EEF675`)

Signing a build needs the PFX path and password in the environment:

```powershell
$env:GLOBAL_CLOCK_CODESIGN_PFX = "$env:APPDATA\mygo\codesign\global-clock-codesign.pfx"
$env:GLOBAL_CLOCK_CODESIGN_PASSWORD = (Get-Content "$env:APPDATA\mygo\codesign\global-clock-codesign.pwd" -Raw).Trim()
go tool mygo build -platform windows/amd64
```

The certificate is in the current user's Trusted Publishers for local testing.
Its root is not trusted by Windows by default, so `Get-AuthenticodeSignature`
reports `UnknownError` and SmartScreen may warn. For public distribution, use
a certificate from a trusted CA. Never commit the PFX, its password, or the
update signing key.

The update signing key pair is in
`C:\Users\a1176\AppData\Roaming\mygo\update-keys\` (`mygo-update.key` is the
secret; the public key is committed in `mygo.json`). The copy CI signs macOS
updates with is the `MYGO_UPDATER_PRIVATE_KEY` repository secret. Installed
apps only accept updates signed with it, so losing it strands them; keep the
backup safe.

## macOS package

The release workflow runs `go tool mygo build -platform darwin/arm64,darwin/universal`:

- `global-clock-<version>-arm64.dmg` and `global-clock-<version>-darwin-arm64.tar.gz`
  under `build/darwin-arm64`, with `update-darwin-arm64.json`
- the universal (Intel + Apple Silicon) dmg and `global-clock-<version>-darwin-universal.tar.gz`
  under `build/darwin-universal`, with `update-darwin-universal.json`
- `install.sh` and the merged `SHA256SUMS` under `build/`

Until a Developer ID certificate exists, builds are ad hoc signed. Gatekeeper
blocks direct downloads of ad-hoc-signed apps, but copies installed with
`install.sh` open without the Gatekeeper prompt because `curl` sets no
quarantine, and in-app updates replace the bundle without setting it either.
For public distribution, configure `macos.signingIdentity` and
`macos.notarize` in `mygo.json`.

## Windows package

Build the Windows assets on the Windows machine (the installer needs NSIS and
the code-signing certificate above) and upload them to the release of this
version:

```sh
MYGO_UPDATER_PRIVATE_KEY="$(cat .../mygo-update.key)" \
  go tool mygo build -platform windows/amd64 -upload
```

This produces `global-clock-setup-<version>-amd64.exe`,
`global-clock-<version>-windows-amd64.tar.gz`, the delta archives,
`install.ps1`, `update-windows-amd64.json` and the merged `SHA256SUMS`.
Do not pass `-skip-installer`: it leaves out the setup exe and
`install.ps1`, and every release must ship the installer like the ones
before it (the 0.6.0 build was run twice over this). The
installer installs per user in `%LOCALAPPDATA%\Programs\Global Clock` without
administrator rights, adds a Start menu shortcut and an optional desktop
shortcut, registers an uninstaller in Settings > Apps, and removes the
Start-with-Windows Run entry on uninstall.

## Cut a release

1. Bump `version` in `mygo.json` and `appVersion` in `main.go` (a test keeps
   them equal), and add the matching `## <version>` section to `CHANGELOG.md`
   before tagging: the What's-New window shown after an update and the
   update-window notes fallback both read that section.
2. Push the `v<version>` tag. `release.yml` checks the tag against
   `mygo.json`, builds both macOS targets, uploads the assets to the release
   `v<version>` (created as a draft), and verifies the release carries
   `update-darwin-arm64.json` and `update-darwin-universal.json` at the right
   version. Build and upload the Windows assets as above.
3. Publish the release on GitHub, then check what installed apps actually
   read — both feeds must serve the new version:

   ```sh
   curl -fsSL https://github.com/kvoon3/global-clock/releases/latest/download/update-darwin-arm64.json | jq -r .version
   curl -fsSL https://github.com/kvoon3/global-clock/releases/latest/download/update-darwin-universal.json | jq -r .version
   curl -fsSL https://github.com/kvoon3/global-clock/releases/latest/download/update-windows-amd64.json | jq -r .version
   ```

## Add assets to a published release

To add or refresh one target's assets on a release that is already published
(a missed target, a rebuilt artifact), run `release.yml` by hand from the
default branch with the tag and the targets to build; it checks out the tag,
uploads only those assets, merges `SHA256SUMS` with what the release has, and
runs the same checks, including the live feeds:

```sh
gh workflow run release.yml --ref main \
  -f ref=refs/tags/v0.5.0 -f platforms=darwin/universal
gh run watch
```

Do not rebuild and re-upload a target's assets as a different code state than
the tag: the release's version says what it is.

## CI

Pull-request checks (`ci.yml`) run on the maintainer's self-hosted
Windows runners; see [CI](CI.md) for the setup and the branch
protection that makes them mandatory. This release workflow stays on
GitHub-hosted runners.

`GLOBAL_CLOCK_SKIP_SIGN=1` makes `go tool mygo build` produce an unsigned
installer with no certificate secret, which is how `.github/workflows/ci.yml`
builds it. The release workflow needs the `MYGO_UPDATER_PRIVATE_KEY` secret to
produce signed update archives.
