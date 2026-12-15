# Global Clock

A tiny desktop clock widget for macOS and Windows, written in pure Go with
[MyGo](https://mygo.run) — no cgo, no webview; the face is GPU-drawn. It shows
Belgrade, Huizhou or Shenzhen time with a quartz-step second hand.

Hover the clock for its toolbar: switch place, zoom (320–640, anchored so the
toolbar stays under your cursor), pin on top, close.

![Global Clock](screenshots/10-08-42.png)

## Build and run

Requires Go 1.27+.

```sh
go build .
./global-clock                     # live clock, Belgrade by default
./global-clock --shot=10:08:42 --out=clock.png        # render a fixed time
./global-clock --utc=2026-06-15T12:00:00Z --zone=Shenzhen --out=clock.png
go test ./...                      # headless pixel tests + shot verification
go tool mygo vet .
```

`CGO_ENABLED=0` everywhere; the Windows binary cross-compiles from any machine
(`GOOS=windows GOARCH=amd64 go build .`) and embeds its time-zone database.

## Verification

- `go test ./...` drives the view headless through `ui.Tester` with a frozen
  clock and asserts hand positions by sampling rendered pixels — angles come
  from the wall time, never from the code under test.
- `screenshots/` holds real-window captures at fixed times; a test decodes
  each PNG and samples along the hand rays, so the committed artifacts stay
  verified on every machine that reruns the tests (checked on macOS and
  Windows).
- Time-zone behavior is pinned by unit tests, including the EU DST
  transitions.
