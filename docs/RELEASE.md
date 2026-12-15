# Releasing

Signed builds and the Windows installer come from `go tool mygo build`.

## Signing setup

The release uses a self-signed code-signing certificate generated on this
machine and kept outside the repository.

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
CI as `MYGO_UPDATER_PRIVATE_KEY`. Installed apps only accept updates signed
with it, so losing it strands them.

## Cut a release

1. Bump `version` in `mygo.json` and `appVersion` in `main.go` (a test keeps
   them equal), and add the matching `## <version>` section to `CHANGELOG.md`.
2. Build and upload each platform, adding `-upload`:

   ```sh
   MYGO_UPDATER_PRIVATE_KEY="$(cat .../mygo-update.key)" \
     go tool mygo build -platform windows/amd64 -skip-installer -upload
   ```

3. Publish the draft release `v<version>` on GitHub. Installed apps read
   `releases/latest/download/update-<platform>.json`, so the release must
   carry the update manifest and archive from `mygo build`.

## CI

`GLOBAL_CLOCK_SKIP_SIGN=1` makes `go tool mygo build` produce an unsigned
installer with no certificate secret, which is how CI builds it.