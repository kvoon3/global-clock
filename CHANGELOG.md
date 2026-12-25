# Changelog

## 0.8.0

- New Pixel Weather face: a pixel-art forecast poster with a lake, mountain and cottage scene rendered on a 276×284 grid in four dithered inks whose palette follows the selected place's local time of day, with sun, moon, stars, clouds, rain, snow, fog and storms, rolling pixel temperature numerals and an hourly temperature bar strip. The bottom strip scrubs the day with a spring and fling on drag and with arrow, Page, Home and End keys when focused; the rest of the window still drags and the bottom-right corner still resizes.
- Pixel Weather forecasts come from Open-Meteo using each place's coordinates, opening at the current hour with a fog loading scene and a No forecast state with Try again on failure. The Clock settings gain Weather temperature units (°C/°F, refetching the forecast when switched) and a Reduce motion option that freezes the spring and stepped animations. Frame requests run only when the painted scene changes or a spring is moving, waking at the next 1/12 s (1/24 s in rain) step capped by the next second to lower idle GPU and CPU load.
- Shenzhen and Huizhou join the time zone picker right after Shanghai at the front of the list, bringing it to 56 places and giving Pixel Weather their own coordinates.
- CI: pull-request checks run on the maintainer's self-hosted Windows runners; the race job runs with `-short` skipping the capsule-slide marathon and caps parallelism at 6. The repository allows only rebase merging, with merge commits and squash merging disabled, keeping `main` linear.
- Dev badge builds launched outside the repository prefer the working directory's git root for the branch name instead of walking up from the executable to an unrelated repository.

## 0.7.0

- New Riso Christmas face: a risograph poster with fixed MERRY CHRISTMAS copy, a countdown to Christmas Day at midnight in Shanghai, a breathing red misregistration layer, offset pills, a cut-paper tree, snow, confetti, paper grain, halftone dots and a cobalt marquee band. Outside the last 12 hours the countdown shows the number of days remaining; during the final 12 hours it switches to a larger hh:mm:ss countdown. Christmas Day becomes a Midnight Overprint edition with a stacked MERRY CHRISTMAS headline, star rays, heavier snow and extra confetti; December 26 shows a SEE YOU IN N DAYS afterglow card before the next year's countdown resumes.
- Riso Christmas runs a paint-only display-rate loop (marquee, sticker bob, tree sway, misregistration, star, confetti and snow), follows the pointer with layered parallax, and clips to rounded corners. Small windows fade away pills, squiggle, tree, sticker and microcopy so a larger centered countdown stays readable while snow and confetti keep falling.
- Four Riso colorways in the Face tab: Classic Christmas (default: warm ivory or charcoal paper with holly red, pine green and evergreen inks), Original (follows light/dark), Cobalt Pop and Tomato Pop. Every colorway has light and dark variants, including its Midnight Overprint edition.
- The time zone menu offers a Christmas countdown shortcut that switches to Riso Christmas with Shanghai as the target; dev builds with the devbadge tag add a preview row cycling auto, Midnight Overprint and Afterglow, while production builds follow the calendar only.
- Upgrading to this release switches existing profiles once to the Riso Christmas face and Classic Christmas colorway; settings persist an edition marker so users can switch back to another face or colorway without being overridden again.
- Settings opens on the Face tab, face style grids adapt to window width, and the update and changelog dialogs adopt the black-chrome dark theme with direct update actions and a compact update notice.

## 0.6.2

- The handwritten-text face keeps one text-to-background ratio at every window size: the fit used to freeze the text at its probe size on windows past about 343 px and multiply both caps on small ones, so the text sank to 40% of the background at the 130 px minimum and 38% at 800 px. It now scales by the single binding cap, holding near 89% width from 130 px to 800 px.
- The handwritten-text face's background gains a Placement setting (铺满窗口 / 文字内部). 文字内部 clips the image to the time-text glyphs through a shader fill and keeps the window transparent outside the strokes; the crop stays window-aligned, so switching placements never jumps the image. Dynamic wallpapers (Aurora Flow, Night Drift, Water Light, and the Day Cycle) fill the glyphs too, animated, via a per-frame canvas capture at device scale.
- The placement survives builtin picks, custom image files, online gallery downloads, and rotation switches; clearing the background resets it. Old settings files without the field load as 铺满窗口, and every other face renders byte-identically.

## 0.6.1

- Always on top now survives restarts: the pin state is saved with the rest of the settings (schema v5), so an unpinned clock stays unpinned after relaunch instead of snapping back to pinned.
- Rapid pin toggles from the toolbar land in the order pressed; the on-top state can no longer desync from the real window during quick clicks.
- `--shot` screenshot renders are deterministic on daylight-saving transition days: the fixed clock time is anchored to a transition-free date, so the same command produces the same pixels on any day in any zone.
- CI gains a race-detector job on every pull request; stress-test frame budgets scale under the race detector and the six animation marathons skip in `-short` mode so the race suite fits the CI window.

## 0.6.0

- The toolbar pill springs between its compact and full sizes like the Dynamic Island: crossing the 260 px window threshold now widens or narrows the pill with a 400 ms spring instead of snapping to the new size. The pill clips its contents during the spring so controls never render outside the capsule, blurring and fading them with the 120 ms animation while the capsule travels.
- The toolbar band keeps a constant height at every window size and the face renders below it, so the compact pill no longer overlaps the dial on small clocks.
- New iOS 26 clock face replicating the iOS 26 Liquid Glass Clock icon: the rounded-square tile itself is the face, with 60 tick marks hugging the border along an inset rounded square that bends around the corners, long major ticks at 12/3/6/9 only, and the orange second hand. Dark theme shows the dark tile variant, and the iOS face gains its own dark variant measured from Apple's iOS 18 dark-mode imagery with a dark gray dial, white numerals and hands, and a gold second hand. Both iOS faces sweep their hands smoothly.
- New iOS clock face replicating the Apple Clock app icon: black rounded-square tile, white dial (#f5f5f8) with 12 SF-style numerals and no tick marks, black hands with real blurred shadows, and the #ff9500 second hand sweeping smoothly. Fixed light look, always 12-hour, like the icon.
- About gains a GitHub repository button and a What's New row that reopens the What's New window; after an update the app shows What's New from the changelog embedded at build time, and the Software Update window falls back to those notes when the release has none.
- The previous-face hover card animates in and out instead of popping.
- Chrome radii across the UI unify on a shared scale (button, tile, card, overlay, window, pill): buttons, list rows, tiles, cards, floating menus, windows, and pills share consistent corner rounding, and tabs join the pill shape.

## 0.5.0

- Classic and handwritten dials stay legible at small sizes with fading ticks and reduced numerals, minimum stroke widths, and a continuous face area that removes the 260 px resize jump. Wheel zoom stays anchored at the top center.
- Handwritten text color palette with a theme-aware black/white default dot, solid color dots, a MyGo ColorPicker view, and a screen eyedropper (Windows) with a magnified 11x11 color preview window and dropper cursor. The Face tab's text color section adds a style selector for eight gradient palettes (Sunset, Ocean, Aurora, Candy, Gold, Neon, Galaxy, Mint) and three Liquid Glass styles (Clear, Frosted, Prism) that refract the background through the letters; specs persist in the existing `scriptColor` field so old profiles keep loading.
- Settings become a roomy, preview-friendly resizable borderless popup (default 640×720, minimum 560×480) that stays below other windows, with custom minimize, fullscreen, and close controls and an adaptive layout: the desktop-drag header spans the full top strip, the preview keeps a fixed 2:1 aspect ratio so faces never stretch or clip as the window changes size, wallpaper grids keep constant tile proportions by changing column counts instead of stretching, and the sidebar, color picker and content width follow the current window size, with fullscreen restoring the previous bounds. A single left sidebar holds General, Clock, Face, and About (pinned to the bottom, left-aligned labels, sliding white capsule). General holds theme and language; Clock adds a time zone card, 54-place picker with pinned places, time format, always on top, and start with Windows; Face fixes a live preview at the top above a horizontal row of Style and Background tabs (style-only for faces without backgrounds) with subtab scroll positions preserved, and About also hosts the online image cache.
- Only face settings are drafted and saved: face, handwriting font, text ink, and per-face backgrounds preview in Settings and commit to the desktop clock with Save (writing schema v4 `settings.json` with the previous face style as `previous`); every other setting (theme, language, time format, time zone, pinned places, always on top, start with Windows) applies immediately and persists. Closing without Save discards only the face draft. Previous face opens a full preview page through click and floats a rendered mini preview above the button only while hovered, showing previous-face-only info; restoring updates only the face draft until Save. Toolbar place and pin shortcuts apply immediately while preserving the face draft, and a toolbar face choice commits the chosen face.
- Settings lists scroll with a custom smaller-step smooth wheel glide across all tabs, subtabs, pickers, and pages, while precise touchpad scrolling stays native and scroll positions stay anchored across rebuilds and tab changes. Smooth transitions cover the rest of the UI: face switches crossfade with blur and scale, dropdown flyouts scale/fade in and out, place rows slide when pinned, and tabs, switches, choices, buttons, menus, and toolbar hover colors animate.
- Background design lives in the Face tab's Background subtab, which combines presets and custom images, the four live day-cycle wallpapers, and the online gallery in one scrollable page. Flip clock and Handwritten text each remember their own background configuration; Classic analogue and Handwritten neither show nor support backgrounds, and legacy global backgrounds migrate to both supported faces. Background offers twelve embedded Unsplash photos, a No background tile, custom images, and Single/Rotate rotation pool with intervals; selected rotate tiles use full brightness and a corner check badge without a border. Dynamic holds the four live day-cycle wallpapers, and the settings preview animates dynamic backgrounds instead of staying static. Online is an infinite-scroll Picsum gallery starting at page 11 that appends pages as the list nears the bottom, with loading skeletons, loading-more, error/Retry, end state, rising thumbnail sweep and bottom-up reveal, disk caching, and no manual pager. The online image cache lives in a section of the About tab, away from the Face tab; it reports cached count, clears non-active entries while keeping in-use images, and lists cached photos with in-use badges and per-photo remove buttons.
- Handwritten text horizontally centers its visible ink bounds, fixing small-size off-center rendering for script fonts such as Caveat.
- Procedural live wallpapers using MyGo shaders are now cinematic scene shaders: Aurora Flow renders layered ray curtains, a snow ridge and a rippling water reflection; Night Drift has a warped Milky Way, colored nebula, dust lanes, parallax star layers, halo stars and a periodic meteor; Water Light shows a moonlit ocean with layered waves, caustics, crest foam and a sparkling glitter path; Day Cycle follows the selected zone's local time through night, dawn, day and dusk with sun and moon arcs, lit clouds, layered snow-streaked ridges, a reflective lake and an organic forested shore. Each supported face's background section has Single and Rotate modes with a selectable rotation pool and 5 minute to 1 day intervals; dynamic rendering pauses when hidden and refreshes at 30 fps.
- Settings persistence upgrades to schema version 4 with per-face `wallpapers` for flip and script, the remembered `previous` look, and legacy v1-v3 `background`/`wallpaper` migration, wallpaper pool/interval normalization, and atomic temp-file replacement so updates preserve existing configuration.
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