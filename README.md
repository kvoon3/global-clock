# Global Clock

<img src="resources/icon.png" width="96" alt="Global Clock app icon">

A tiny desktop clock widget for macOS and Windows, written in pure Go with
[MyGo](https://mygo.run) — no cgo, no webview; the faces are GPU-drawn. Choose
from 54 time zones across the world in a dropdown, and show the time on a
classic analogue face, a handwritten script-numeral face, a text-only
handwritten face (`HH:mm` in the same script font, sized to fill the window),
or a skeuomorphic iOS-style flip clock with split cards, a minute flip
animation and 12/24-hour format switching. Time zones can be pinned freely
from each menu row; China · Shanghai and Serbia · Belgrade are pinned by
default and stay at the top, and the custom pinned list is persisted. The UI
is available in English and Simplified Chinese, chosen from the system
language (override with `--lang en` or `--lang zh-Hans`).

Hover the clock for its fixed-width centered toolbar with the common controls:
choose time zone, choose face, toggle 12/24-hour time (flip clock), toggle
light or dark (classic, handwritten and handwritten-text faces), open Settings,
pin on top, close. A background-less right-bottom corner polyline handle
appears in the window's bottom-right corner while hovered; drag it, or scroll
the mouse wheel (wheel up enlarges, wheel down shrinks in symmetric
multiplicative steps), for stepless resizing between 260 and 800, keeping the
window inside the work area. The window is fully transparent and borderless.
Face, theme, hour format, time zone, pinned places and settings are remembered
in `settings.json` under the app's user data directory.

A system tray icon (using the clock icon) offers Show / Hide Clock, Settings…,
Check for Updates…, Pin on Top and Quit Global Clock.

A separate **Settings** window (gear button in the toolbar, or tray menu) holds
the detailed preferences: theme with three states (System / Light / Dark — a
tri-state control is appropriate in a settings panel per the dark-mode
article), language (System language / English / 简体中文, applied live and
persisted), 12-hour or 24-hour flip clock time, always on top, Start with
Windows (per-user Run entry), current version, update status, Check for
Updates and Open Releases. Settings changes apply to the clock live and persist
immediately.

Only one instance runs at a time: launching the app again restores and focuses
the existing clock instead of opening a second copy.

Updates are checked automatically 10 seconds after launch and once a day
(hourly retry after a failed check), so a new release raises the notification
without any manual action. While a newer version is known, a clickable pill
button **Update available · vX** / **有可用更新 · vX** appears in the clock's
top-right corner; clicking it opens the Software Update window. The toolbar
update icon was removed to keep the toolbar focused on common controls.

All vertically centered text (toolbar labels and format badge, update notice
capsule, flip clock date badge, script face, menu rows, and dialog/settings
buttons) goes through the shared optical-centering helpers in `textcenter.go`:
custom-painted spans are shaped with their own font metrics and placed on an
optical baseline, and flex/button labels use a consistent line-box lift. Tests
pin the ink center to within about 1px of the target center across Latin and
Chinese labels, the flip date badge at multiple sizes, and the update notice.

Light/dark follows Lea Verou's [two-state toggle over a three-state
model](https://lea.verou.me/blog/2026/dark-mode-toggles/):

- By default the clock follows the system appearance and switches live when
  the OS appearance changes.
- The toolbar stays a compact two-state toggle. Its icon shows the current
  resolved appearance; clicking switches to the opposite of what is shown.
- If the opposite equals the system preference (for example, switching back
  from an override to the system's appearance), no override is stored: the app
  returns to following the system. Otherwise the literal `light` or `dark` is
  stored as an override. The label says “(system default)” when a click will
  hand control back to the system.
- The underlying model has three states (no override, light, dark) but two
  are ever shown. System appearance changes never add, remove or rewrite an
  override, even when it now matches the system; only a user click does.
- `settings.json` stores only the override in `theme` (omitted while following
  the system); 0.2.0's legacy `dark: true` migrates to a dark override.

Changing the time zone is animated: analogue hands glide smoothly to the new
time (works even when switching again mid-transition), the handwritten text
face crossfades and slides between the old and new `HH:mm`, flip clock cards
flip to the new digits, and the toolbar's city label slides over. Switching
faces also slides the old face up and the new face in from below over 420ms,
clipped to the face area. Flip clock changes are time-based and driven by
animation frames, so rapid flips retarget cleanly without stalling and settle
to the exact static frame.

The update button opens a branded **Software Update** window, always on top of
the clock: it checks the latest GitHub release, shows release notes when a
newer version is available, downloads and verifies the signed update with a
progress bar and cancel option, replaces the app in place and prompts to
restart. Missing releases, offline networks and GitHub rate limits produce
friendly messages with retry rather than raw errors. Signed builds also check
in the background shortly after launch and once a day; when an update is
available the top-right pill appears. Update checks require a signed
`mygo build`; plain `go build` development binaries explain that updates are
unavailable instead of erroring.

![Global Clock](screenshots/10-08-42.png)

## Build and run

Requires Go 1.27+.

```sh
# macOS / Linux: development binary (self-update disabled)
go build .
./global-clock

# Windows: development GUI binary (no console window opens behind the widget)
go build -ldflags="-H=windowsgui" .
.\global-clock.exe

# Signed release build with updates and Windows installer (Windows example)
# The private key was created by `go tool mygo keygen` and lives outside the
# repository in the MyGo update-keys directory; pass it through the env var.
MYGO_UPDATER_PRIVATE_KEY="$(cat ~/AppData/Roaming/mygo/update-keys/mygo-update.key)" \
  go tool mygo build -platform windows/amd64
# Output: build/windows-amd64/Global Clock.exe, global-clock-setup-<version>-amd64.exe,
# global-clock-<version>-windows-amd64.tar.gz, delta archives, install.ps1,
# update-windows-amd64.json, SHA256SUMS
```

### Windows distribution

The Windows build produces `global-clock-setup-<version>-amd64.exe` (NSIS,
built automatically by `go tool mygo build` on Windows or with NSIS installed).
It installs per user in `%LOCALAPPDATA%\Programs\Global Clock` without
administrator rights, adds a Start menu shortcut and an optional desktop
shortcut, registers an uninstaller in Settings > Apps, and removes the
Start-with-Windows Run entry on uninstall. The executable, installer and
uninstaller carry product name, publisher, copyright and version metadata from
`mygo.json`.

### macOS distribution

On macOS, `go tool mygo build -platform darwin/arm64` produces the
`Global Clock.app` bundle, `global-clock-<version>-arm64.dmg`, the signed
update archive `global-clock-<version>-darwin-arm64.tar.gz`, `install.sh`,
`update-darwin-arm64.json`, and `SHA256SUMS` in `build/darwin-arm64`.

Pushing a `v<version>` tag runs `.github/workflows/release.yml` on a macOS
runner (signing and disk images need macOS). The workflow checks the tag
against `mygo.json`'s version, builds the package, and uploads the assets to
the draft release `v<version>`. Windows assets are built locally with
`-upload` into the same draft, and mygo merges the `SHA256SUMS` lines of one
release. Publish the draft when every platform is there.

Until a Developer ID certificate exists, builds are ad hoc signed. Gatekeeper
blocks direct downloads of ad-hoc-signed apps, but copies installed with
`install.sh` open without the Gatekeeper prompt because `curl` sets no
quarantine. For public distribution, configure `macos.signingIdentity` (and
`macos.notarize`) in `mygo.json`.

The project is released under the [MIT License](LICENSE).

### Code signing

`mygo.json` signs Windows builds through `scripts/sign-windows.ps1`. Until a
commercial Authenticode certificate is purchased, the release uses a
self-signed code-signing certificate generated on this machine and kept outside
the repository:

- `C:\Users\a1176\AppData\Roaming\mygo\codesign\global-clock-codesign.pfx`
- `C:\Users\a1176\AppData\Roaming\mygo\codesign\global-clock-codesign.pwd`
- `C:\Users\a1176\AppData\Roaming\mygo\codesign\global-clock-codesign.cer`
  (public certificate; thumbprint `AE3ED398A783B5A244385E93F6EB902C55EEF675`)

Signing a build requires the PFX path and password in the environment:

```powershell
$env:GLOBAL_CLOCK_CODESIGN_PFX = "$env:APPDATA\mygo\codesign\global-clock-codesign.pfx"
$env:GLOBAL_CLOCK_CODESIGN_PASSWORD = (Get-Content "$env:APPDATA\mygo\codesign\global-clock-codesign.pwd" -Raw).Trim()
go tool mygo build -platform windows/amd64
```

The public certificate was added to the current user's Trusted Publishers
store for local testing; its root is not trusted by Windows by default, so
`Get-AuthenticodeSignature` reports `UnknownError` (certificate chain not
trusted) and SmartScreen may still warn. For public distribution, use a
certificate from a trusted CA and configure `windows.certificate` or
`windows.signCommand` accordingly. Never commit the PFX, its password, or the
update signing key. In CI, set `GLOBAL_CLOCK_SKIP_SIGN=1` to build an unsigned
installer without a certificate secret.

On this machine the generated signing key pair is at
`C:\Users\a1176\AppData\Roaming\mygo\update-keys\` (`mygo-update.key` is the
secret, `mygo-update.pub` is the public key committed in `mygo.json`). Back up
the private key and put it in CI as `MYGO_UPDATER_PRIVATE_KEY`; installed apps
only accept updates signed with it, so losing it strands them. Never commit the
private key.

### Publishing an update

Updates are served from GitHub releases of `kvoon3/global-clock` (configured in
`mygo.json` under `updates`). For a new version:

1. Bump `version` in `mygo.json` and `appVersion` in `main.go` (a test keeps
   them equal), and add the matching `## <version>` section to `CHANGELOG.md`.
2. Push the `v<version>` tag. CI builds the macOS assets on a macOS runner
   and uploads them to the draft release. Build the Windows assets locally
   with the signing key and `-upload` to add them to the same release
   (requires GitHub CLI auth or `GH_TOKEN`):

   ```sh
   MYGO_UPDATER_PRIVATE_KEY="$(cat .../mygo-update.key)" \
     go tool mygo build -platform windows/amd64 -skip-installer -upload
   ```

3. Publish the draft release `v<version>` on GitHub. Installed apps read
   `releases/latest/download/update-<platform>.json`; the release must carry the
   update manifest and archive generated by `mygo build`.

Other commands:

```sh
./global-clock                                    # live clock, Belgrade by default
./global-clock --shot=10:08:42 --out=clock.png    # render a fixed time
./global-clock --utc=2026-06-15T12:00:00Z --zone=Shanghai --out=clock.png
./global-clock --shot=10:08:42 --face=script --out=script.png
./global-clock --shot=10:08:42 --face=flip --hour12 --out=flip.png
./global-clock --lang=zh-Hans                     # force Simplified Chinese UI
go test ./...                                     # headless pixel tests + shot verification
go tool mygo vet .
```

Set `GLOBAL_CLOCK_DATA_DIR` to a directory to isolate that instance's state:
`settings.json`, the saved window geometry and the chosen UI language all live
in mygo's user-data directory, which by default is machine-wide and shared
with every other build of the app, including the installed one. This is handy
for running dev builds from two checkouts — for example a git worktree — side
by side; each instance then keeps its own settings and window position.

`--face` accepts `classic`, `handwritten`, `flip` or `script`; `--dark` selects
the dark palette for the themeable faces; `--hour12` selects 12-hour time for
the flip clock or starts the live clock in 12-hour mode. `--zone` accepts any
place id (`shanghai`, `belgrade`, `tokyo`, `new-york`, …), a city/country name
in English or Chinese, and the legacy aliases `Shenzhen` and `Huizhou` (mapped
to Asia/Shanghai). `--lang` accepts `en` or `zh-Hans`; without it the app
follows the system language (`MYGO_LOCALE` also works). Fixed-time renders
default to the classic light face and ignore saved window state and settings.
`CGO_ENABLED=0` everywhere; the Windows binary cross-compiles from any machine
with `GOOS=windows GOARCH=amd64 go build -ldflags="-H=windowsgui" .` and embeds
its time-zone database.

## Verification

- `go test ./...` drives the view headless through `ui.Tester` with a frozen
  clock and asserts hand positions by sampling rendered pixels — angles come
  from the wall time, never from the code under test. It covers classic and
  handwritten light/dark faces, the flip face, its minute animation and 12/24h
  formatting, fixed-width centered toolbar layout from 260 to 800, text vertical
  centering, face and theme and time-format switching, update button callback
  and badge, every Software Update window state and friendly error mapping,
  background-less resize handle hover/pressed styles and clamping,
  release/update configuration, complete English/Chinese translations and
  localized update window states, top-right update notice pill click and text
  centering, Settings window controls (theme tri-state, language switching,
  format, always on top, Start with Windows, update status/check,
  English/Chinese), tray menu actions/labels/relocalization, single-instance
  and login-item behavior, installer build and silent install/uninstall,
  wheel-zoom direction/clamping/symmetry and menu-scroll exclusion, default
  pinned place order, user pin/unpin toggling without changing the selected
  place, pinned-list persistence (including an explicit empty list),
  face-switch transitions for every adjacent face pair, single-flip and
  rapid-flip stress tests (60fps frame budget, no stalls, clean settling),
  rapid place-transition retargeting, script-face text/size/transition checks,
  dark-mode state-machine scenarios (system following, override add/remove, OS
  changes keeping matching overrides, legacy migration, live system-change
  rendering), and settings persistence including the selected time zone and
  theme override.
- `screenshots/` holds real-window captures at fixed times; a test decodes
  each PNG and samples along the hand rays, so the committed artifacts stay
  verified on every machine that reruns the tests (checked on macOS and
  Windows).
- Time-zone behavior is pinned by unit tests, including the EU DST
  transitions.

See [ROADMAP.md](ROADMAP.md) for deferred faces (electronic watch face and
Nixie tube clock) and the open-source references collected for them, and
[CHANGELOG.md](CHANGELOG.md) for release notes.
