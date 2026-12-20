# NetDots · 网点

[![Desktop build](https://github.com/colinleefish/netdots/actions/workflows/build.yml/badge.svg)](https://github.com/colinleefish/netdots/actions/workflows/build.yml)

Nine dots in your system tray. Each position tracks one network check.

![Nine-slot dashboard](design/desktop-1.png)

## Install

On Apple silicon Macs with Homebrew 7:

```
brew install --cask colinleefish/netdots/netdots
```

This installs the Developer ID signed and notarized build from the [latest release](https://github.com/colinleefish/netdots/releases/latest).

## Desktop UI

Click a monitor or an unused slot to open a modal editor. Drag one slot onto
another to swap their positions. Each configured slot shows its protocol next
to the latest result. The window stays the same size. Escape, Cancel
or a click outside the modal closes it. Unused slots stay visible as gray dots
or squares. Remove clears a configured slot. Settings chooses the indicator
shape. Closing the window keeps NetDots in the tray. Click the tray icon to open
a status panel with the nine monitors, each labeled with its name,
protocol and latest result. Dashboard opens the main window. Exit quits NetDots.

The dashboard loads the saved configuration, polls live results and writes edits
through the Go service. Test runs one real check. Pause checks stops the
scheduler. Launch at login registers NetDots with the operating system login
items.

## Go monitoring service

The Wails service in [backend.go](backend.go) exposes Load, Save, Snapshot, Test,
Pause, Paused, Version, OpenPrivacy and OpenSupport. The first launch writes a
nine-slot preset when NetDots/config.json is missing. Later launches keep the
saved file, including slots the user has cleared. On macOS this file is
~/Library/Application Support/NetDots/config.json.
A sandboxed Mac App Store build stores the same file inside the app container.
The JSON file stores targets in plain text. Avoid credentials in URLs.

Each enabled slot runs a single cancellable goroutine. Empty and disabled slots
have no worker. Saving validates all nine slots and writes the configuration via
a temporary file before replacing changed workers. Each slot sets intervalMs,
timeoutMs and slowAboveMs. TCP measures connection time. Ping sends one ICMP
echo to a hostname or IP. HTTPS checks response headers without following
redirects and treats status codes of 400 or more as failures. Closing the window
does not stop the scheduler.

Run **go test -race ./...** for concurrency and lifecycle checks.

## Develop

Install Go 1.26+, Node.js 24+ and your platform's desktop prerequisites. Wails v3
is pinned in [go.mod](go.mod). The Vue frontend lives in [frontend](frontend).
`make` builds that frontend into `frontend/dist` and embeds it in the Go binary.
No global Wails CLI is needed.

| Platform | Prerequisites | Local build |
| --- | --- | --- |
| macOS | Xcode Command Line Tools | `make mac` then `open bin/NetDots.app` |
| Windows | WebView2 runtime, Node.js | `cd frontend && npm ci && npm run build` then `go build -tags production -ldflags="-H windowsgui" -o NetDots.exe .` |
| Ubuntu 24.04 | build-essential, pkg-config, libgtk-4-dev, libwebkitgtk-6.0-dev, a tray supporting StatusNotifierItem | `make build` then `./bin/NetDots` |

Run `make test` and `make run` at the repository root.
For macOS, `make mac` creates an ad hoc signed app for local use.
`make dist` signs with Developer ID and writes `dist/NetDots-0.1.3-macOS.zip`.
`make mas` builds a sandboxed app for local Mac App Store checks.
The [CI workflow](.github/workflows/build.yml) produces platform-specific build artifacts.
These are development builds without distribution signing or notarization.

## Design

Open [Desktop.op](design/Desktop.op) in OpenPencil to edit the dashboard and slot editor.

[MIT](LICENSE)
