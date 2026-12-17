# Global Clock

A desktop clock built with Go and [mygo](https://github.com/egoist/mygo);
`mygo.json` is the app's single source of version and packaging config.

Before touching `.github/workflows/release.yml`, `mygo.json`, version
numbers, or cutting a release, read [docs/RELEASE.md](docs/RELEASE.md) —
its "one rule" (every release carries every shipped target's update
manifest) exists because breaking it makes installed apps miss updates
silently.

Run `go test ./...` before committing; `main_test.go` keeps `appVersion`
in `main.go` equal to `version` in `mygo.json`.
