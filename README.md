# Global Clock

A small desktop clock widget for macOS and Windows, written in pure Go with
[MyGo](https://mygo.run). No cgo, no webview.

![Global Clock](screenshots/10-08-42.png)

## Features

- 54 time zones. China · Shanghai and Serbia · Belgrade are pinned on top; pin
  or unpin any place from the menu.
- Four faces: classic analogue, handwritten, flip clock, handwritten text
  (`HH:mm` in the script font, sized to fill the window). Every face supports
  light and dark themes and 12-hour or 24-hour time. Small analogue dials
  simplify their ticks and numerals as they shrink; handwritten text keeps its
  visible ink horizontally centered at small sizes. Switching faces crossfades
  with blur and scale instead of sliding vertically.
- Six bundled handwriting fonts (Caveat, Shadows Into Light, Indie Flower,
  Sacramento, Dancing Script, Pacifico) plus the system script stack,
  selectable for the handwritten faces. Handwritten text also offers a text
  style selector with solid color dots, eight gradient palettes, and three
  Liquid Glass styles that refract the background through the letters, plus
  a theme-aware black/white default, a color-space picker, and a screen
  eyedropper on Windows that magnifies the pixels around the cursor in a live
  preview and swaps the pointer for a dropper. The Face tab in Settings shows
  all four face styles as rendered cards with a large live preview that follows
  the draft face, theme, 12/24-hour time, handwriting font, and text ink.
- Twelve embedded Unsplash photo backgrounds selectable from a thumbnail grid
  (six landscapes plus six architecture, minimal, and moody presets), a
  No background tile, an Online gallery of curated Picsum photos with
  previous/next page navigation loaded over the network and cached on disk for
  offline use, and custom background images (PNG, JPEG, WebP, BMP, GIF) that
  fill the rounded window behind the current face. In Rotate mode, selected
  pool tiles are full brightness with a small check badge in the corner and
  unselected tiles are dimmed, without a border highlight. Online thumbnails
  show a rising loading sweep and reveal from the bottom up as they become
  bright and clear. The Background tab reports how many online images are
  cached and can clear the image cache while keeping online images currently in
  use.
- Procedural live wallpapers rendered by GPU shaders (with a CPU fallback):
  Aurora Flow with layered ray curtains and a water reflection, Night Drift
  with a Milky Way band, dust lanes, star fields, and meteors, Water Light
  with a moonlit ocean and glitter path, and a time-synced Day Cycle landscape
  that follows the selected time zone through night, dawn, day, and dusk with
  layered ridges, clouds, and a reflective lake. Backgrounds can be single or
  rotate through a chosen pool every 5 minutes to 1 day; animations pause
  while the window is hidden and refresh at 30 fps.
- A hover toolbar with time zone, face, settings, pin on top, and close for
  quick access. Settings open as a wider borderless popup with a solid pure
  black surface, a custom minimize, fullscreen, and close header, and a
  fixed height of 720 px that shrinks only when the display work area is
  smaller (480 px minimum, scrollable content). The settings window is not
  kept on top of other windows. A single left sidebar lists General, Clock,
  Face, Background, and About with left-aligned labels and About pinned at
  the bottom; the selected item carries a full-round white capsule that slides
  smoothly between rows, including down to About. The roomy, preview-friendly
  pages cover everything the toolbar can do: theme and language in General;
  a time zone picker with pinned places, local time preview, time format,
  always on top, and start with Windows in Clock; face switching with live
  preview, handwriting font, and text ink in Face; and backgrounds in
  Background. Settings edits preview live in a draft; Save commits them to
  `settings.json`, closing without Save restores the saved settings, and
  Previous settings reverts unsaved edits or returns to the remembered
  previous look. Toolbar face, place, or pin shortcuts used while settings
  is open commit the pending draft. Dropdown menus, tabs, switches, choices,
  and toolbar hover states transition smoothly.
- Stepless resizing from 130 to 800 px off the corner handle, or the mouse
  wheel. The clock starts at 130 px, its toolbar compacts to fit, and wheel
  zoom stays anchored at the top center.
- English and Simplified Chinese UI. Follows the system language, or set it
  with `--lang en|zh-Hans`.
- System tray menu, automatic updates with a top-right pill.
- One instance runs at a time; launches restore the existing clock. Settings,
  window state and UI language persist in `settings.json`; the versioned
  schema migrates older files and writes atomically so updates keep existing
  configuration.

## Build and run

Requires Go 1.27+.

```sh
go build .
./global-clock                          # macOS / Linux
go build -ldflags="-H=windowsgui" .     # Windows, no console window
./global-clock.exe
```

Render a fixed time:

```sh
./global-clock --shot=10:08:42 --out=clock.png
./global-clock --utc=2026-06-15T12:00:00Z --zone=Shanghai --out=clock.png
./global-clock --shot=10:08:42 --face=script --lang=zh-Hans --out=script.png
```

`--face` takes `classic`, `handwritten`, `flip` or `script`; add `--dark` or
`--hour12`. `--zone` takes a place id (`tokyo`, `belgrade`), a city or country
name in English or Chinese, or the legacy aliases `Shenzhen` / `Huizhou`. Set
`GLOBAL_CLOCK_DATA_DIR` to give an instance its own settings.json.

Signed builds, the Windows installer and the macOS package come from
`go tool mygo build`; `.github/workflows/release.yml` builds the macOS assets
on `v<version>` tags. See [docs/RELEASE.md](docs/RELEASE.md).

## Tests

```sh
go test ./...       # headless pixel tests + committed screenshot verification
go tool mygo vet .
```

Comments are default-deny. `tools/nocomment` rejects every comment except the
`//go:` compiler directives (`//go:embed`). `go test ./...` and CI both run it.
A comment that feels necessary is a design smell: encode the fact in a type,
name, test, or the docs instead.

## License

[MIT](LICENSE). Release notes in [CHANGELOG.md](CHANGELOG.md); deferred faces
in [ROADMAP.md](ROADMAP.md). The bundled fonts under `resources/fonts` use the
SIL Open Font License; their licenses are in `resources/fonts/licenses`. The
bundled background photos are from Unsplash under the Unsplash License; their
sources are listed in `resources/backgrounds/CREDITS.md`. Further dynamic
background ideas are noted in `ROADMAP.md`.