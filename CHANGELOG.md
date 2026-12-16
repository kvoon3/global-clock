# Changelog

## Unreleased

- Classic and handwritten dials stay legible at small sizes with fading ticks and reduced numerals, minimum stroke widths, and a continuous face area that removes the 260 px resize jump. Wheel zoom stays anchored at the top center.
- Handwritten text color palette with a theme-aware black/white default dot, solid color dots, a MyGo ColorPicker view, and a screen eyedropper (Windows) with a magnified 11x11 color preview window and dropper cursor. The Face tab's text color section adds a style selector for eight gradient palettes (Sunset, Ocean, Aurora, Candy, Gold, Neon, Galaxy, Mint) and three Liquid Glass styles (Clear, Frosted, Prism) that refract the background through the letters; specs persist in the existing `scriptColor` field so old profiles keep loading.
- Settings become a roomy, preview-friendly 640x720 borderless popup that stays below other windows, with a fixed 720 px height clamped to the display work area (480 px minimum, scrollable content), custom minimize, fullscreen, and close controls, and a single left sidebar with General, Clock, Face, Background, and About (pinned to the bottom, left-aligned labels, sliding white capsule). General holds theme and language; Clock adds a time zone card showing the current place and local time with a full place picker covering all 54 places, pinned places first, per-row pin toggles and the existing time format, always on top, and start with Windows controls; Face switches among the four faces with rendered cards and a large live preview of the draft face, theme, 12/24-hour time, handwriting font, and text ink; Background holds the loose background gallery.
- Settings now edit a draft that previews live on the settings page and clock. A footer Save button commits all look settings to `settings.json` and remembers the previous saved look as `previous` in schema version 3; Previous settings reverts unsaved edits to the last saved state, or restores the remembered previous look as a preview when there are no unsaved edits; closing without Save restores the saved baseline. Face, place, or pin changes made from the main window toolbar menus while settings is open commit the pending draft instead of being discarded. Always-on-top and start-with-Windows remain immediate system toggles.
- Smooth transitions across the UI: face switches crossfade with blur and scale, dropdown flyouts scale/fade in and out, place rows slide when pinned, and tabs, switches, choices, buttons, menus, and toolbar hover colors animate.
- Twelve embedded Unsplash photo backgrounds selectable from a 3-column thumbnail grid (six landscapes plus six brutalist, concrete, dune, fog, dusk-cliff, and streetlight presets), a No background tile that replaces the Remove button, an Online gallery of Picsum photos with loading, error and Retry states, previous/next page navigation starting on a curated scenic page, local disk caching under the app cache directory so chosen photos load offline, and download feedback; custom background images also remain available. In Rotate mode, selected pool tiles have no border highlight: selected tiles stay full brightness with a small corner check badge and unselected tiles are dimmed. Online thumbnail tiles animate a rising loading sweep and reveal dim images from the bottom up into the bright, clear photo. The Background page also reports the cached online image count, keeps online images currently in use when clearing, and removes the rest with a cleared-count notice. Online photos work in Single and Rotate modes and selections persist in settings.
- Handwritten text horizontally centers its visible ink bounds, fixing small-size off-center rendering for script fonts such as Caveat.
- Procedural live wallpapers using MyGo shaders are now cinematic scene shaders: Aurora Flow renders layered ray curtains, a snow ridge and a rippling water reflection; Night Drift has a warped Milky Way, colored nebula, dust lanes, parallax star layers, halo stars and a periodic meteor; Water Light shows a moonlit ocean with layered waves, caustics, crest foam and a sparkling glitter path; Day Cycle follows the selected zone's local time through night, dawn, day and dusk with sun and moon arcs, lit clouds, layered snow-streaked ridges, a reflective lake and an organic forested shore. The Background tab has Single and Rotate modes with a selectable rotation pool and 5 minute to 1 day intervals; dynamic rendering pauses when hidden and refreshes at 30 fps.
- Settings persistence upgrades to schema version 3, adding the remembered previous look alongside the v2 legacy `background` migration, wallpaper pool/interval normalization, and atomic temp-file replacement so updates preserve existing configuration.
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