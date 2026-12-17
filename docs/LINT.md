# Lint policy

The repository pins golangci-lint 2.16.0 and encodes the no-comment policy
and the development lessons in `.golangci.yml`. Every enabled linter and
every exclusion traces to a trial run or a named lesson below.

## Install

Install the pinned binary with:

```sh
go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0
```

On Windows the Go bin directory is not on the shell `PATH`. Add it before
running the commands:

```sh
export PATH="$(go env GOBIN):$PATH"
```

```powershell
$env:PATH="$(go env GOBIN);$env:PATH"
```

To bump the version, update the pin in `.github/workflows/ci.yml`, the
install command on this page, and rerun the default and trial runs so the
counts below stay current.

## Run

```sh
CGO_ENABLED=0 golangci-lint run ./...
GOOS=windows CGO_ENABLED=0 golangci-lint run ./...
GOOS=darwin CGO_ENABLED=0 golangci-lint run ./...
golangci-lint fmt
```

`golangci-lint fmt` rewrites files with `gofmt`, `gofumpt`, and `goimports`.
Before the formatter commit, `gofumpt` flagged 15 files and `goimports` 14,
while `gofmt` was clean. A second `golangci-lint fmt` run changes nothing. The
Linux host run covers the `!windows` stub in `screen_color_other.go` that
darwin also builds. `GOOS=windows` adds `screen_color_windows.go`, which the
Linux build cannot see.

## What each enabled linter encodes

`default: standard` enables `errcheck`, `govet`, `ineffassign`,
`staticcheck`, and `unused`, from the simplify-pass lesson. The first run
reported 42 findings: 21 `errcheck`, 17 `unused`, 2 `ineffassign`, and 2
`staticcheck`. The dead symbols, ineffectual assignments, two `QF1001` De
Morgan checks, and one unchecked close in `screenshots_verify_test.go` were
fixed in code. `golangci-lint` runs `govet` over `./...`; `go tool mygo vet .`
covers the root package plus `uivet`.

- `staticcheck` runs with `checks: ["all", "-ST1000"]`. The trial with `all`
  reported 1 finding, `ST1000` on `clock/clock.go`. The no-comment gate bans
  package comments, so `ST1000` stays off.
- `usetesting`, `errname`, `misspell`, `asciicheck`, `whitespace`, `dupword`,
  `bidichk`, `exptostd`, and `gomoddirectives` each had a trial of 0 findings.
- `exhaustive` runs with `default-signifies-exhaustive: true`. Trial: 3
  findings, the two `dropdown.go` switches that omitted `dropdownNone` and the
  `handlePointer` switch in `main.go`. The cleanup commit added default arms.
- `gochecknoinits` reported 2 findings, the deliberate `init` functions in
  `backgrounds.go` and `fonts.go`. The config excludes those two paths.
- `thelper` reported 2 findings in `newHoverCardTester` and `newSettingsTester`.
  Both helpers now call `t.Helper()`.
- `forcetypeassert` reported 8 findings, in 3 production sites and 5 test
  sites. The cleanup commit rewrote each site with the comma-ok form.
- `predeclared` reported 2 findings, `close` in `toolbarControls` and `min` in
  `settingsBackgroundSection`. The cleanup commit renamed both locals.
- `prealloc` reported 3 findings in `settings_face_test.go` and
  `tools/nocomment/gate_test.go`. The cleanup commit added capacity.
- `bodyclose` guards the HTTP response body close in `online_gallery.go`.
  Trial: 0 findings.
- `copyloopvar` guards loop-variable capture in goroutines. Trial: 0 findings.
- `errorlint` guards `%w` error wrapping, as in `screenshots_verify_test.go`.
  Trial: 0 findings.
- `perfsprint` flagged 3 calls in `settings_background_ui_test.go`: 2 in the
  deleted unused `pagedGalleryPhotos` helper and 1 in `galleryPagePhotos`.
  The surviving call now uses `strconv.Itoa`; the trial is clean.
- `gocritic` reported 6 findings, all `ifElseChain` style. The cleanup
  commit rewrote all six as switch statements and keeps every check on.
- `gosec` reported 25 findings, all deliberate desktop-app patterns. The
  config excludes:
  - `G103`: `unsafe.Pointer` in Win32 calls in `screen_color_windows.go`.
  - `G115`: bounds conversions in `screen_color_windows.go`,
    `live_wallpaper_shader_test.go`, and `online_gallery_test.go`.
  - `G104`: discarded cleanup errors, also covered by the `errcheck`
    exclusions below.
  - `G301`: `0o755` directory mode for user data.
  - `G304`: user-chosen paths in `appstate.go`, `background.go`, and
    `prefs.go`.
  - `G306`: `0o644` file mode for user data in `background_test.go` and
    `main.go`.
  - `G602`: slice indexing in `clock/clock_test.go` and a settings test.
  - `G703`: path traversal notes in `tools/nocomment/main.go`, which walks
    the repository on purpose.
- `forbidigo` encodes these lessons:
  - `.*GetPixel.*`: repeated `GetPixel` calls took about 0.8 s per 11x11
    frame and froze the eyedropper. PR #3 (`de6a3ea`) changed
    `screen_color_windows.go` to blit the block once with `BitBlt` into a
    reusable 32-bit DIB. A probe confirmed the rule fires.
  - `^panic$`: a panic in a build pass crashes the UI. Only `backgrounds.go`
    and `clock/clock.go` fail fast on embedded data and zone load, and the
    config excludes those two paths from this rule. A probe confirmed the
    rule fires.
  - `^fmt\.Print` and `^println$`: stray stdout output is invisible in the GUI
    app, and tests use `t.Log` instead. A probe confirmed both rules fire.
- `errcheck` exclusions name the deliberate unchecked calls:
  `(*os.File).Close` and `os.Remove` for cleanup paths in `prefs.go` and
  `online_gallery.go`, `(io.ReadCloser).Close` for the deferred
  `resp.Body.Close()` in `online_gallery.go`, `(*syscall.LazyProc).Call`
  for Win32 cleanup calls in `screen_color_windows.go`, and
  `(github.com/egoist/mygo.ShellModule).OpenExternal` for the fire-and-forget
  `go` calls in `settings_menu.go` and `update.go`.

## Rejected with trial counts

Linter counts below come from trial runs with golangci-lint's default output
caps.

- `go get -tool golangci-lint@v2.16.0`: added 224 lines to `go.mod` and 928
  to `go.sum`, and forced `golang.org/x/sys` from 0.48 to 0.50 plus `x/net`
  and `x/crypto` into the shipped module. The repo uses a pinned `go install`
  instead.
- `errcheck` with `check-blank: true` reported 45 findings. Deliberate `_ =`
  discards dominate.
- `errcheck` with `check-type-assertions: true` reported 23 findings before
  the type-assertion fixes. Those were the same 8 assertion sites
  `forcetypeassert` flagged plus the ordinary unchecked-call findings. After
  the fixes it reports 20, the same unchecked-call set as plain `errcheck`.
  `forcetypeassert` covers the assertion check without the wider linter, so
  it is enabled and this setting stays off.
- `revive` reported 32 findings with its default rules. Of those, 17 demand
  comments the no-comment gate rejects (14 `exported` and 3
  `package-comments`), 14 are `unused-parameter`, and 1 is `blank-imports`.
  With `exported`, `package-comments`, and `blank-imports` disabled,
  `unused-parameter` still reports 14 findings at the cap (29 uncapped) in
  test callbacks and two UI helpers at `settings_face.go:343` and
  `settings_window.go:101`. The cleanup commit removed the one
  `redefines-builtin-id` finding.
- `govet` `shadow` reported 15 findings, every one in a `_test.go` file.
- `unparam` reported 13 findings. They mix designed seams such as the
  `beginCheck` user flag, test helpers that return results for uniformity,
  and parameters held constant by current callers. Signature churn across the
  settings UI builders buys little.
- `goconst`, `gochecknoglobals`, `paralleltest`, `funlen`, and `lll` each hit
  the 50-issue per-linter cap. `goconst` flags repeated i18n keys and color
  literals. `gochecknoglobals` flags the embedded bitmap and table globals.
  `paralleltest` asks for `t.Parallel`, which is unsafe because tests share
  global UI and bitmap state. `funlen` flags the monolithic UI builders in
  `main.go`. `lll` flags long i18n and URL lines.
- `gocyclo` reported 29 findings at the default threshold.
- `modernize` reported 16 style-only rewrites.
- `godot` reports 0 findings, but the result is vacuous because the no-comment
  gate already rejects every comment it would police. `godoclint` and
  `nolintlint` need doc comments or `//nolint` directives, and
  `tools/nocomment` rejects every comment except `//go:` directives.

## Lessons no stock linter encodes

- **Defer window changes.** A `SetSize`, `SetAlwaysOnTop`, or `Close` issued
  synchronously from a button `OnClick` did not reach the real window.
  Commit `ba1dbf0` fixed this by landing the call on the next main-loop turn,
  as in the coalesced `w.pin` wire in `main.go`. Any new window mutation from
  a press handler must defer, and deferral through a `coalesce` wire also
  keeps repeated calls in submission order.
- **Keep the previous hover card unmounted on page-exit frames.** In MyGo
  v0.11.1, mounting an element while a keyed page exit ghost is pending can
  panic. `settings_previous.go` suppresses the card with
  `hovered && !pressed && !s.previousPreviewOpen`; click and close leave the
  pointer off the card. Regression tests live in `settings_previous_test.go`,
  including `TestPreviousFaceFooterHoverCardExitSettlesToIdle`.
- **`Painter.Line` draws only axis-aligned rectangles.** A diagonal drawn
  with `Line` renders as a dash. PR #3 (`de6a3ea`) switched the settings close
  glyph to `StrokePolyline`; use `StrokePolyline` for every diagonal.
- **Blit instead of sampling with `GetPixel`.** `gridCapturer` in
  `screen_color_windows.go` copies an 11x11 block once per frame and reads
  the DIB directly because `GetPixel` loops took about 0.8 s per frame. The
  `forbidigo` `.*GetPixel.*` rule guards this shape.

## Line endings

`.gitattributes` sets `*.go text eol=lf`. With `core.autocrlf=true` and no
attribute, all 68 Go files showed as modified while the blobs were LF, and
`gofmt` flagged all 68. CRLF stays out of the Go tree so local runs and Linux
CI read the same bytes.
