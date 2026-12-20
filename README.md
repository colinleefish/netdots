# NetDots · 网点

[![Desktop build](https://github.com/colinleefish/netdots/actions/workflows/build.yml/badge.svg)](https://github.com/colinleefish/netdots/actions/workflows/build.yml)

Nine dots in your system tray. Each position tracks one network check.

![Nine-slot dashboard](design/nine-1.png)

## Preview the desktop UI

Click a dot or an empty slot to open the inspector. Escape or Cancel closes it.
Settings previews the shape of the indicators and the login switch. Closing the
window keeps NetDots in the tray. Use Open or Quit from the tray menu.

**Preview mode** uses five simulated monitors. Save changes the preview for this
session only. Test, Pause checks and Launch at login do not control real probes
or operating system settings. The original webview storage is left untouched.

## Go monitoring service

The Wails service in [backend.go](backend.go) exposes Load, Save, Snapshot, Test
and Pause. The preview does not call them yet. The service starts empty unless
it finds an existing NetDots/config.json in the OS user configuration directory.
On macOS this is ~/Library/Application Support/NetDots/config.json. The JSON
file stores targets in plain text. Avoid credentials in URLs.

Each enabled slot runs a single cancellable goroutine. Empty and disabled slots
have no worker. Saving validates all nine slots and writes the configuration via
a temporary file before replacing changed workers. Each slot sets intervalMs,
timeoutMs and slowAboveMs. TCP measures connection time. HTTPS checks response
headers without following redirects and treats status codes of 400 or more as
failures. Closing the window does not stop the scheduler.

Run **go test -race ./...** for concurrency and lifecycle checks.

## Develop

Install Go 1.26+ and your platform's desktop prerequisites. Wails v3 is pinned in
[go.mod](go.mod). The HTML, CSS and JavaScript are embedded directly by Go.
No separate JavaScript build or global Wails CLI is needed.

| Platform | Prerequisites | Local build |
| --- | --- | --- |
| macOS | Xcode Command Line Tools | `make mac` then `open bin/NetDots.app` |
| Windows | WebView2 runtime | `go build -tags production -ldflags="-H windowsgui" -o NetDots.exe .` |
| Ubuntu 24.04 | build-essential, pkg-config, libgtk-4-dev, libwebkitgtk-6.0-dev, a tray supporting StatusNotifierItem | `make build` then `./bin/NetDots` |

Run `go test ./...` and `go run .` at the repository root.
For macOS, `make mac` creates an ad hoc signed app for local use.
The [CI workflow](.github/workflows/build.yml) produces platform-specific build artifacts.
These are development builds without distribution signing or notarization.

## Design

Open [NineSlots.op](design/NineSlots.op) in OpenPencil to edit the dashboard and inspector.

[MIT](LICENSE)
