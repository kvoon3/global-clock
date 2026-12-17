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
golangci-lint fmt
```

`golangci-lint config verify` checks `.golangci.yml` before CI runs the
first two commands. `golangci-lint fmt` applies `gofmt`, the only enabled
formatter. The host run covers the `!windows` stub in
`screen_color_other.go` that darwin also builds. `GOOS=windows` adds
`screen_color_windows.go`, which the Linux build cannot see.

## What each enabled linter encodes

`default: standard` enables `errcheck`, `govet`, `ineffassign`,
`staticcheck`, and `unused`, from the simplify-pass lesson. The first run
reported 42 findings: 21 `errcheck`, 17 `unused`, 2 `ineffassign`, and 2
`staticcheck`. The dead symbols, ineffectual assignments, two `QF1001` De
Morgan checks, and one unchecked close in `screenshots_verify_test.go` were
fixed in code. `golangci-lint` runs `govet` over `./...`; `go tool mygo vet .`
covers the root package plus `uivet`.

- `bodyclose` guards the HTTP response body close in `online_gallery.go`.
  Trial: 0 findings.
- `copyloopvar` guards loop-variable capture in goroutines. Trial: 0 findings.
- `errorlint` guards `%w` error wrapping, as in `screenshots_verify_test.go`.
  Trial: 0 findings.
- `perfsprint` flagged 3 calls in `settings_background_ui_test.go`: 2 in the
  deleted unused `pagedGalleryPhotos` helper and 1 in `galleryPagePhotos`.
  The surviving call now uses `strconv.Itoa`; the trial is clean.
- `gocritic` reported 3 findings, all `ifElseChain` style. The config
  disables `ifElseChain` and keeps every other check on.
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
- `forbidigo` encodes two lessons:
  - `.*GetPixel.*`: repeated `GetPixel` calls took about 0.8 s per 11x11
    frame and froze the eyedropper. Commit `6b0935a` changed
    `screen_color_windows.go` to blit the block once with `BitBlt` into a
    reusable 32-bit DIB. A probe confirmed the rule fires.
  - `^panic$`: a panic in a build pass crashes the UI. Only `backgrounds.go`
    and `clock/clock.go` fail fast on embedded data and zone load, and the
    config excludes those two paths from this rule. A probe confirmed the
    rule fires.
- `errcheck` exclusions name the deliberate unchecked calls:
  `(*os.File).Close` and `os.Remove` for cleanup paths in `prefs.go` and
  `online_gallery.go`, `(io.ReadCloser).Close` for the deferred
  `resp.Body.Close()` in `online_gallery.go`, `(*syscall.LazyProc).Call`
  for Win32 cleanup calls in `screen_color_windows.go`, and
  `(github.com/egoist/mygo.ShellModule).OpenExternal` for the fire-and-forget
  `go` calls in `settings_menu.go` and `update.go`.

## Rejected with trial counts

- `go get -tool golangci-lint@v2.16.0`: added 224 lines to `go.mod` and 928
  to `go.sum`, and forced `golang.org/x/sys` from 0.48 to 0.50 plus `x/net`
  and `x/crypto` into the shipped module. The repo uses a pinned `go install`
  instead.
- `revive`: 32 findings. 16 demand comments the no-comment gate rejects: 13
  `exported` and 3 `package-comments`. 14 flag unused parameters, 1 flags a
  blank import, and 1 flags a redefined builtin.
- `modernize`: 16 style-only rewrites.
- `exhaustive`: 4 findings in intentional zero-value switches in
  `dropdown.go`, `main.go`, and `settings_background.go`.
- `godot`, `godoclint`, and `nolintlint`: these need comments, doc comments,
  or `//nolint` directives, and `tools/nocomment` rejects every comment
  except `//go:` directives.
- Before the cleanup, `gofumpt` flagged 17 files and `goimports` 16, while
  `gofmt` flagged 2 files. At this commit `gofumpt` flags 15 files and
  `goimports` 14, and `gofmt` is clean. Only `gofmt` is enabled.

## Lessons no stock linter encodes

- **Defer window changes.** A `SetSize`, `SetAlwaysOnTop`, or `Close` issued
  synchronously from a button `OnClick` did not reach the real window.
  Commit `ba1dbf0` fixed this by landing the call on the next main-loop turn,
  as in `go w.pin(v)` in `main.go`. Any new window mutation from a press
  handler must defer.
- **Keep the previous hover card unmounted on page-exit frames.** In MyGo
  v0.11.1, mounting an element while a keyed page exit ghost is pending can
  panic. `settings_previous.go` suppresses the card with
  `hovered && !pressed && !s.previousPreviewOpen`; click and close leave the
  pointer off the card. Regression tests live in `settings_previous_test.go`,
  including `TestPreviousFaceFooterHoverCardExitSettlesToIdle`.
- **`Painter.Line` draws only axis-aligned rectangles.** A diagonal drawn
  with `Line` renders as a dash. Commit `6af055e` switched the settings close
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
