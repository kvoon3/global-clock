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
  color palette with a theme-aware black/white default, solid color dots, a
  color-space picker, and a screen eyedropper on Windows that magnifies the
  pixels around the cursor in a live preview and swaps the pointer for a
  dropper.
- Twelve embedded Unsplash photo backgrounds selectable from a thumbnail grid
  (six landscapes plus six architecture, minimal, and moody presets), plus
  custom background images (PNG, JPEG, WebP, BMP, GIF). Analog dials render the
  photo inside the circular dial with a theme wash and contrast halos so ticks,
  numerals, and hands stay crisp; flip and handwritten text fill the rounded
  window behind the face.
- A hover toolbar with time zone, face, settings, pin on top, and close.
  Settings open as a wider borderless popup with a solid pure black surface,
  a custom minimize, fullscreen, and close header, and an adaptive height
  capped to the display work area with scrolling past the maximum. A single
  left sidebar lists General, Face, and About; the selected item carries a
  full-round white capsule that slides smoothly between rows. Theme, language,
  12/24-hour time, and face-specific options such as the handwriting font,
  text color, and background live there. Dropdown menus, tabs, switches,
  choices, and toolbar hover states transition smoothly.
- Stepless resizing from 130 to 800 px off the corner handle, or the mouse
  wheel. The clock starts at 130 px, its toolbar compacts to fit, and wheel
  zoom stays anchored at the top center.
- English and Simplified Chinese UI. Follows the system language, or set it
  with `--lang en|zh-Hans`.
- System tray menu, automatic updates with a top-right pill.
- One instance runs at a time; launches restore the existing clock. Settings,
  window state and UI language persist in `settings.json`.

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
sources are listed in `resources/backgrounds/CREDITS.md`. Dynamic backgrounds
are noted as a future direction in `ROADMAP.md`.