# Global Clock

A small desktop clock widget for macOS and Windows, written in pure Go with
[MyGo](https://mygo.run). No cgo, no webview.

![Global Clock](screenshots/10-08-42.png)

## Features

- 56 time zones. China · Shanghai and Serbia · Belgrade are pinned on top, with
  Shenzhen and Huizhou right after Shanghai at the front of the picker; pin
  or unpin any place from the menu.
- Eight faces: classic analogue, handwritten, flip clock, handwritten text
  (`HH:mm` in the script font, sized to fill the window), an iOS clock
  face replicating the Apple Clock app icon from iOS 11 through 18 (black
  rounded-square tile, white dial with 12 SF-style numerals and no tick
  marks, black hands with blurred shadows, orange second hand; the dark
  variant is the iOS 18 dark icon with a dark gray dial, white numerals
  and hands, and the gold second hand), an iOS 26 clock face in the
  Liquid Glass redesign (the tile itself is the face: 60 minute ticks with
  longer hour marks, 12/3/6/9 numerals, black hands, orange second hand,
  dark tile in dark mode), and Riso Christmas, a risograph poster on cream
  or charcoal paper with fixed MERRY CHRISTMAS copy, an oversized Bricolage
  Grotesque countdown to Christmas Day at midnight in the selected time zone,
  a breathing red misregistration layer that stamps on each new minute,
  offset pills, a cut-paper tree with a spinning star, a 25 starburst sticker,
  halftone dots and paper grain, and a seamless cobalt marquee band. The
  Face tab offers four Riso colorways: Classic Christmas (the default; warm
  ivory or charcoal paper with holly red, pine green and deep evergreen inks),
  Original (follows the light or dark theme), Cobalt Pop (cobalt paper with a
  charcoal band) and Tomato Pop (red paper with a charcoal disc and cobalt
  band), each with its own midnight overprint edition. Upgrading to this
  release switches existing profiles to the Riso Christmas face and Classic
  Christmas colorway once; another face or colorway can be chosen at any time
  afterward. Outside the last half day the countdown shows the number
  of days remaining; for the final 12 hours it switches to a larger
  hours:minutes:seconds countdown. At midnight on Christmas Day the poster
  becomes a midnight overprint edition that works in both light and dark
  themes, with a stacked MERRY CHRISTMAS headline, star rays, heavier snow
  and extra confetti; December 26 shows a SEE YOU IN N DAYS afterglow card
  before the next year's countdown resumes. The time zone menu offers a Christmas countdown shortcut that
  switches to this face and sets Shanghai as the countdown target. The Riso
  face runs a smooth display-rate paint loop (marquee, sticker bob, tree
  sway, misregistration, tree star, falling confetti and drifting snow) that
  stops for fixed-time shots and hidden windows, and its poster follows the
  pointer with layered parallax. It scales continuously between 130 and
  800 px inside rounded corners: at small windows pills, squiggle, tree,
  sticker and extra microcopy fade away, leaving a larger centered countdown
  over the paper, backdrop shapes, marquee, snow and confetti; as the window
  grows those details fade in, pills unstack into place, and paper grain and
  halftone stay on at every size. Dev builds with the `devbadge` tag add a
  preview row in the face and time zone menus that cycles auto, midnight
  overprint and afterglow states; production builds omit the row and follow
  the calendar only. Both iOS faces have smooth-sweeping hands and stay on a
  12-hour dial. Every other face supports light and dark themes and a
  12-hour or 24-hour clock. Small analogue dials
  simplify their ticks and numerals as they shrink; handwritten text keeps its
  visible ink horizontally centered at small sizes. Switching faces crossfades
  with blur and scale instead of sliding vertically. Pixel Weather is a live
  pixel-art forecast poster: a lake, mountain and cottage scene in four
  dithered inks follows the selected place's local time of day through sun,
  moon, stars, clouds, rain, snow, fog and storms, with rolling pixel
  temperature numerals and an hourly temperature bar strip scrubbed by drag,
  fling, or arrow, Page, Home and End keys. Forecasts come from Open-Meteo
  using each place's coordinates, with loading and Try again states, and the
  Clock settings add °C/°F and Reduce motion options.
- Six bundled handwriting fonts (Caveat, Shadows Into Light, Indie Flower,
  Sacramento, Dancing Script, Pacifico) plus the system script stack,
  selectable for the handwritten faces. Handwritten text also offers a text
  style selector with solid color dots, eight gradient palettes, and three
  Liquid Glass styles that refract the background through the letters, plus
  a theme-aware black/white default, a color-space picker, and a screen
  eyedropper on Windows that magnifies the pixels around the cursor in a live
  preview and swaps the pointer for a dropper. The Face tab in Settings keeps
  a large live preview fixed at the top while the content below scrolls,
  follows the draft face, theme, 12/24-hour time, handwriting font, text ink,
  and the selected face's own background, and animates live and day-cycle
  backgrounds in the preview. Only face settings are saved with Save; every
  other setting applies to the desktop clock immediately and persists.
- Face and background design live together in the Face tab, with Style and
  Background tabs in a horizontal row under the fixed preview for the Flip
  clock and Handwritten text faces; Classic analogue and Handwritten show only
  the Style content. The Background tab combines the per-face photo presets,
  Dynamic live wallpapers, and the Online gallery in one scrollable page.
  Backgrounds are per face: the two background-capable faces remember their
  own configuration. Twelve embedded Unsplash photo backgrounds sit in a
  responsive thumbnail grid alongside a No background tile, custom background
  images (PNG, JPEG, WebP, BMP, GIF), the Dynamic live wallpapers, and an
  infinite-scroll Online gallery of curated Picsum photos loaded over the
  network and cached on disk for offline use. Grids adapt to the window width
  by changing column counts while keeping tile proportions fixed. Online
  pages append automatically as the list nears the bottom, with Loading more,
  end-of-gallery, error and Retry states and no manual pager. In Rotate mode,
  selected pool tiles are full brightness with a small check badge in the
  corner and unselected tiles are dimmed, without a border highlight. Online
  thumbnails show a rising loading sweep and reveal from the bottom up as they
  become bright and clear. Online image cache management lives in the About
  tab, where it reports how many online images are cached, clears non-active
  cache entries while keeping online images in use, and shows a gallery of
  cached photos with in-use badges and per-photo remove actions.
- Procedural live wallpapers rendered by GPU shaders (with a CPU fallback):
  Aurora Flow with layered ray curtains and a water reflection, Night Drift
  with a Milky Way band, dust lanes, star fields, and meteors, Water Light
  with a moonlit ocean and glitter path, and a time-synced Day Cycle landscape
  that follows the selected time zone through night, dawn, day, and dusk with
  layered ridges, clouds, and a reflective lake. Each supported face's
  background can be single or rotate through a chosen pool every 5 minutes to
  1 day; animations pause while the window is hidden and refresh at 30 fps.
- A hover toolbar with time zone, face, settings, pin on top, and close for
  quick access. Settings open as a wider borderless popup with a solid pure
  black surface, a custom minimize, fullscreen, and close header, and the
  header's top strip drags the window. The window is resizable by dragging its
  edges, starts at 640×720, and keeps a minimum size of 560×480; the page
  layout, fixed-aspect 2:1 preview, column-adaptive grids, and color picker
  adapt to the current window size without stretching or clipping the face,
  and the fullscreen button still restores the previous bounds. The settings
  window is not kept on top of other windows. A single left sidebar lists
  General, Clock, Face, and About with left-aligned labels and About pinned at
  the bottom; the selected item carries a full-round white capsule that slides
  smoothly between rows, including down to About. The roomy, preview-friendly
  pages cover everything the toolbar can do: theme and language in General; a
  time zone picker with pinned places, local time preview, time format, always
  on top, and start with Windows in Clock; face switching, handwriting font,
  text ink, and per-face background design in Face; and updates plus the
  online image cache in About. Only face settings edit a draft that previews
  inside Settings and applies on Save, writing `settings.json`; closing
  without Save discards the face draft while immediate global settings stay
  applied. The Previous face control opens a full preview page through click,
  or floats a rendered mini preview above the button only while the pointer
  hovers over it; it restores the previous face style into the face draft.
  Toolbar place and pin shortcuts used while settings is open apply immediately
  without disturbing the face draft, while a toolbar face choice commits the
  face. Settings scroll containers use a custom smooth wheel glide with a
  smaller step and stable scroll positions across page and subtab changes
  while precise touchpad scrolling stays native; dropdown menus, tabs,
  switches, choices, and toolbar hover states transition smoothly.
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

Requires Go 1.27.4+.

```sh
go build .
./global-clock                          # macOS / Linux
go build -ldflags="-H=windowsgui" .     # Windows, no console window
./global-clock.exe
```

Dev builds can identify their instance: a branch-name badge on the window, a
`Global Clock [branch]` tray tooltip and tray menu row, and a single-instance
lock keyed on `GLOBAL_CLOCK_DATA_DIR` so two worktree instances coexist.

```sh
go build -tags devbadge -ldflags="-X main.devBranch=$(git branch --show-current)" .
```

```powershell
go build -tags devbadge -ldflags "-H=windowsgui -X main.devBranch=$(git branch --show-current)" .
```

`mygo dev` has no `-X` path; the tag alone is enough, the badge resolves the
branch with git at run time:

```sh
GOFLAGS=-tags=devbadge go tool mygo dev
```

Production commands (`go tool mygo build`, CI, release.yml) stay unchanged:
without `-tags devbadge` the badge code is not in the binary.

Render a fixed time:

```sh
./global-clock --shot=10:08:42 --out=clock.png
./global-clock --utc=2026-06-15T12:00:00Z --zone=Shanghai --out=clock.png
./global-clock --shot=10:08:42 --face=script --lang=zh-Hans --out=script.png
```

`--face` takes `classic`, `handwritten`, `flip`, `script`, `ios`, `ios26`,
`riso` or `pixel`; add `--dark` or `--hour12`. `--zone` takes a place id
(`tokyo`, `belgrade`), a city or country name in English or Chinese. Set
`GLOBAL_CLOCK_DATA_DIR` to give an
instance its own settings.json.

Signed builds, the Windows installer and the macOS package come from
`go tool mygo build`; `.github/workflows/release.yml` builds the macOS assets
on `v<version>` tags. See [docs/RELEASE.md](docs/RELEASE.md).

## Tests

```sh
go test ./...       # headless pixel tests + committed screenshot verification
go tool mygo vet .
golangci-lint run ./...
```

Comments are default-deny. `tools/nocomment` rejects every comment except the
`//go:` compiler directives (`//go:embed`). `go test ./...` and CI both run it.
A comment that feels necessary is a design smell: encode the fact in a type,
name, test, or the docs instead. Lint rules, exclusions, and rejected linter
trials are in [docs/LINT.md](docs/LINT.md).

## License

[MIT](LICENSE). Release notes in [CHANGELOG.md](CHANGELOG.md); deferred faces
in [ROADMAP.md](ROADMAP.md). The bundled fonts under `resources/fonts` use the
SIL Open Font License, including the Riso poster families (Bricolage
Grotesque, Space Mono and Unbounded); their licenses are in
`resources/fonts/licenses`. The bundled background photos are from Unsplash
under the Unsplash License; their sources are listed in
`resources/backgrounds/CREDITS.md`. Further dynamic background ideas are
noted in `ROADMAP.md`.