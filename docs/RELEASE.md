# Releasing

Signed builds, the Windows installer and the macOS package come from
`go tool mygo build`.

## Signing setup

The Windows release uses a self-signed code-signing certificate generated on
this machine and kept outside the repository.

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
secret; the public key is committed in `mygo.json`). Back it up, and put it in
CI as the `MYGO_UPDATER_PRIVATE_KEY` repository secret. Installed apps only
accept updates signed with it, so losing it strands them.

## Windows package

`go tool mygo build -platform windows/amd64` produces
`global-clock-setup-<version>-amd64.exe` (NSIS, built on Windows or with NSIS
installed), `global-clock-<version>-windows-amd64.tar.gz`, the delta archives,
`install.ps1`, `update-windows-amd64.json` and `SHA256SUMS` under
`build/windows-amd64`.

The installer installs per user in `%LOCALAPPDATA%\Programs\Global Clock`
without administrator rights, adds a Start menu shortcut and an optional
desktop shortcut, registers an uninstaller in Settings > Apps, and removes the
Start-with-Windows Run entry on uninstall.

## macOS package

`go tool mygo build -platform darwin/arm64` produces the `Global Clock.app`
bundle, `global-clock-<version>-arm64.dmg`, the signed update archive
`global-clock-<version>-darwin-arm64.tar.gz`, `install.sh`,
`update-darwin-arm64.json` and `SHA256SUMS` under `build/darwin-arm64`.

Until a Developer ID certificate exists, builds are ad hoc signed. Gatekeeper
blocks direct downloads of ad-hoc-signed apps, but copies installed with
`install.sh` open without the Gatekeeper prompt because `curl` sets no
quarantine. For public distribution, configure `macos.signingIdentity` and
`macos.notarize` in `mygo.json`.

## Cut a release

1. Bump `version` in `mygo.json` and `appVersion` in `main.go` (a test keeps
   them equal), and add the matching `## <version>` section to `CHANGELOG.md`
   before tagging: the What's-New window shown after an update and the
   update-window notes fallback both read that section.
2. Push the `v<version>` tag. `.github/workflows/release.yml` runs on a macOS
   runner, checks the tag against `mygo.json`, builds the macOS assets and
   uploads them to the draft release `v<version>`. Build the Windows assets
   locally with the signing key and `-upload` to add them to the same draft
   (requires GitHub CLI auth or `GH_TOKEN`):

   ```sh
   MYGO_UPDATER_PRIVATE_KEY="$(cat .../mygo-update.key)" \
     go tool mygo build -platform windows/amd64 -skip-installer -upload
   ```

3. Publish the draft release `v<version>` on GitHub. Installed apps read
   `releases/latest/download/update-<platform>.json`, so the release must
   carry the update manifest and archive from `mygo build`. mygo merges the
   `SHA256SUMS` lines of one release across platforms.

## CI

`GLOBAL_CLOCK_SKIP_SIGN=1` makes `go tool mygo build` produce an unsigned
installer with no certificate secret, which is how `.github/workflows/ci.yml`
builds it. The release workflow needs the `MYGO_UPDATER_PRIVATE_KEY` secret to
produce signed update archives.