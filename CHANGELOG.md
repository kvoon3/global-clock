# Changelog

## Unreleased

- Classic and handwritten dials stay legible at small sizes with fading ticks and reduced numerals, minimum stroke widths, and a continuous face area that removes the 260 px resize jump. Wheel zoom stays anchored at the top center.
- Handwritten text color palette with a theme-aware black/white default dot, solid color dots, a MyGo ColorPicker view, and a screen eyedropper (Windows) with a magnified 11x11 color preview window and dropper cursor. The Text color tab adds a style selector for eight gradient palettes (Sunset, Ocean, Aurora, Candy, Gold, Neon, Galaxy, Mint) and three Liquid Glass styles (Clear, Frosted, Prism) that refract the background through the letters; specs persist in the existing `scriptColor` field so old profiles keep loading.
- Settings open in a wider standalone borderless popup window with an opaque pure black surface, a fixed 680 px height that clamps to the display work area (420 px minimum, content scrolls when needed) and stays below other windows instead of being pinned always on top, custom minimize, fullscreen, and close controls, and a single left sidebar split into General, Clock, Handwriting, Text color, and Background (face-specific tabs shown only when relevant) with left-aligned labels and About pinned at the bottom; the full-round white capsule slides smoothly between all rows including About. Face-specific sections still appear only for the relevant faces.
- Smooth transitions across the UI: face switches crossfade with blur and scale, dropdown flyouts scale/fade in and out, place rows slide when pinned, and tabs, switches, choices, buttons, menus, and toolbar hover colors animate.
- Twelve embedded Unsplash photo backgrounds selectable from a 3-column thumbnail grid (six landscapes plus six brutalist, concrete, dune, fog, dusk-cliff, and streetlight presets), a No background tile that replaces the Remove button, an Online gallery of Picsum photos with loading, error and Retry states, local disk caching under the app cache directory so chosen photos load offline, and download feedback; custom background images also remain available. Online photos work in Single and Rotate modes and selections persist in settings.
- Handwritten text horizontally centers its visible ink bounds, fixing small-size off-center rendering for script fonts such as Caveat.
- Procedural live wallpapers using MyGo shaders are now cinematic scene shaders: Aurora Flow renders layered ray curtains, a snow ridge and a rippling water reflection; Night Drift has a warped Milky Way, colored nebula, dust lanes, parallax star layers, halo stars and a periodic meteor; Water Light shows a moonlit ocean with layered waves, caustics, crest foam and a sparkling glitter path; Day Cycle follows the selected zone's local time through night, dawn, day and dusk with sun and moon arcs, lit clouds, layered snow-streaked ridges, a reflective lake and an organic forested shore. The Background tab has Single and Rotate modes with a selectable rotation pool and 5 minute to 1 day intervals; dynamic rendering pauses when hidden and refreshes at 30 fps.
- Settings persistence upgrades to schema version 2 with legacy `background` migration, wallpaper pool/interval normalization, and atomic temp-file replacement so updates preserve existing configuration.
- Toolbar reduced to time zone, face, settings, pin, and close; theme and 12/24-hour time stay in settings. The face picker icon is fixed, and widget chrome uses slightly translucent pure black without outer borders.
- Chinese 12-hour handwritten text drops the 上午/下午 suffix; the flip clock date badge uses a fixed 13 px font that no longer scales with the window.
- Flip clock light theme; themes work on every face.
- 12/24-hour time works on every face: 24-hour analogue dials and 12-hour handwritten text with AM/PM.
- Six bundled OFL handwriting fonts with a persisted font choice.
- Minimum window size halves to 130 px and becomes the default; the toolbar compacts into an overlay at narrow widths.
- Add macOS packaging through CI: a release workflow (`.github/workflows/release.yml`) runs on `v<version>` tag pushes, builds on a macOS runner, and uploads the app bundle, dmg, signed update archive, `install.sh`, update manifest, and `SHA256SUMS` to the draft release.
- Sign macOS builds ad hoc until a Developer ID certificate exists. `install.sh` is the install path because Gatekeeper blocks direct downloads of ad-hoc-signed apps.
- Require the `MYGO_UPDATER_PRIVATE_KEY` repository secret for signed update archives in CI.

## 0.4.0

- Windows installer (NSIS): per-user install, Start menu and optional desktop
  shortcut, uninstaller, Start with Windows setting.
- Language setting (System / English / 简体中文) that switches the whole UI
  live and persists.
- Single instance; launching again restores and focuses the running clock.
- Open Releases button in Settings; tray menu relocalizes on language change.
- MIT license; self-signed Authenticode signing for the executable, installer
  and uninstaller.

## 0.3.0

- Periodic update checks and a top-right "Update available · vX" pill that
  opens the Software Update window.
- Settings window: theme (System/Light/Dark), flip clock 12/24-hour format,
  always on top, update status and check.
- System tray menu: Show/Hide, Settings, Check for Updates, Pin on Top, Quit.
- Mouse wheel zoom, symmetric and clamped like dragging.
- Vertical text centering unified through `textcenter.go`.
- Scrollable 54-place time zone dropdown with pinning, persisted; Shanghai and
  Belgrade pinned by default.
- English and Simplified Chinese localization, from the system or `--lang`.
- Animated time zone and face switches.
- Handwritten text face (`HH:mm` in the script font, centered).
- Flip animation reworked on animation frames, with flip and stress tests.
- The selected time zone persists.
- Light/dark follows Lea Verou's two-state toggle over three model states.

## 0.2.0

- Borderless transparent window as a Windows GUI app, no console or shadow.
- Fixed-width hover toolbar that never reflows while resizing.
- Shenzhen unifies the Huizhou/Shenzhen zone (Asia/Shanghai).
- Bottom-right corner resize handle with a distinct pressed state.
- Flip clock 12/24-hour format with AM/PM badge, persisted.
- New app icon (ivory dial, charcoal hands, red second hand).
- Branded in-app Software Update window with friendly offline/rate-limit
  states.

## 0.1.0

- Initial release: classic, handwritten and flip faces, light/dark themes,
  stepless resizing, pin on top, Belgrade and Shenzhen zones.