# Global Clock

A small desktop clock widget for macOS and Windows, written in pure Go with
[MyGo](https://mygo.run). No cgo, no webview.

![Global Clock](screenshots/10-08-42.png)

## Features

- 54 time zones. China · Shanghai and Serbia · Belgrade are pinned on top; pin
  or unpin any place from the menu.
- Four faces: classic analogue, handwritten, flip clock, handwritten text
  (`HH:mm` in the script font, sized to fill the window).
- Light and dark themes, and flip clock 12/24-hour format.
- A hover toolbar: time zone, face, theme, format, settings, pin on top, close.
- Stepless resizing from 260 to 800 px off the corner handle, or the mouse
  wheel.
- English and Simplified Chinese UI. Follows the system language, or set it
  with `--lang en|zh-Hans`.
- System tray menu, Settings window, automatic updates with a top-right pill.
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
in [ROADMAP.md](ROADMAP.md).