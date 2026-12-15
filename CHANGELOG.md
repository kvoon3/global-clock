# Changelog

## Unreleased

- Add macOS packaging through CI: a release workflow (`.github/workflows/release.yml`) runs on `v<version>` tag pushes, builds on a macOS runner, and uploads the app bundle, dmg, signed update archive, `install.sh`, update manifest, and `SHA256SUMS` to the draft release.
- Sign macOS builds ad hoc until a Developer ID certificate exists. `install.sh` is the install path because Gatekeeper blocks direct downloads of ad-hoc-signed apps.
- Require the `MYGO_UPDATER_PRIVATE_KEY` repository secret for signed update archives in CI.

## 0.4.0

- Add a Windows installer (NSIS): per-user install under `%LOCALAPPDATA%\Programs\Global Clock`, Start menu shortcut, optional desktop shortcut, uninstaller in Settings > Apps, and publisher/copyright metadata in the executable and installer.
- Add a "Start with Windows" setting backed by the Windows Run entry; the installer's uninstall removes it.
- Add a Language setting (System language / English / 简体中文) that switches the clock, menus, tray, Settings and notices live and persists in settings.
- Enforce a single running instance; launching again restores and focuses the existing clock.
- Add an Open Releases button to Settings > Updates, and relocalize the tray menu when the language changes.
- Add an MIT license and self-signed Authenticode code signing for the executable, installer and uninstaller through `scripts/sign-windows.ps1` (certificate and password live outside the repository).

## 0.3.0

- Add periodic update checks with a clickable "Update available · vX" pill in the clock's top-right corner that opens the Software Update window; update status and Check for Updates also live in Settings.
- Add a Settings window (theme System/Light/Dark, flip clock 12/24-hour format, always on top, update status and Check for Updates); the toolbar keeps only common controls (time zone, face, format, theme, settings, pin, close).
- Add a system tray icon with Show / Hide Clock, Settings…, Check for Updates…, Pin on Top, and Quit Global Clock.
- Add mouse wheel zoom (wheel up enlarges, wheel down shrinks, symmetric multiplicative steps, same top-left anchor and limits as dragging, disabled while a menu scrolls).
- Fix vertical text centering systematically through shared optical-centering helpers (`textcenter.go`) used by the update notice pill, flip clock date badge, toolbar labels and format badge, script face, menu rows and dialog/settings buttons.
- Automatic update checks run 10 seconds after launch and daily (retrying hourly after a failure) and update the top-right notice without opening the update window; covered by scheduled background-check tests.
- Replace the place segmented control with a scrollable time zone dropdown with 54 places across the world; China · Shanghai and Serbia · Belgrade are pinned by default and users can freely pin/unpin any place from each row, persisted in settings.
- Add English and Simplified Chinese localization, following the system language and selectable with `--lang` / `MYGO_LOCALE`, including menus, tooltips, flip badge, update window and place names.
- Animate time zone changes: analogue hands glide, handwritten text crossfades and slides, flip cards flip, and the toolbar city label transitions; rapid retargeting stays smooth.
- Animate face switching with a clipped vertical slide between the old and new faces.
- Add the text-only handwritten face: `HH:mm` in the existing script font sized to fill the window, light/dark themes, with the text centered in the window to reduce empty space and bring it closer to the toolbar.
- Rework flip animation on animation frames with hinge shading and edge highlights; add single-flip smoothness and rapid-flip stress tests with 60fps frame-budget checks.
- Persist the selected time zone in settings.
- Make light/dark follow Lea Verou's two-state toggle over three model states: follow the system appearance by default and live when it changes, store an override only when the toggled target differs from the system, return to system following when the target matches it, and never let system changes clear or rewrite an override. Settings store only the `theme` override; legacy `dark: true` migrates.

## 0.2.0

- Add borderless transparent window built as a Windows GUI application, with no console window or system shadow.
- Add fixed-width centered hover toolbar that never reflows or shifts while resizing down to 260 px, and keep it visible while pressing the clock.
- Unify Huizhou and Shenzhen into one Shenzhen place using the Asia/Shanghai zone.
- Replace the round resize button with a background-less bottom-right corner polyline handle and a distinct pressed state.
- Add 12/24-hour format switching for the flip clock, with AM/PM badge and persistence.
- Add a new app icon: a warm ivory clock dial with charcoal hands and red second hand on a dark charcoal squircle.
- Add a branded in-app Software Update window with background update checks, a red toolbar badge, release notes, download progress, cancel/retry, restart prompt, and friendly status for offline, rate-limited or not-yet-published releases.

## 0.1.0

- Initial release: classic analogue, handwritten and iOS-style flip clock faces, light/dark themes for analogue faces, stepless resizing, pin on top, and Belgrade / Shenzhen time zones.
