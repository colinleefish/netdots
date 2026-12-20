# NetDots · 网点

[![Desktop build](https://github.com/colinleefish/netdots/actions/workflows/build.yml/badge.svg)](https://github.com/colinleefish/netdots/actions/workflows/build.yml)

Nine dots in your system tray. Each position tracks one network check.

![Nine-slot dashboard](design/desktop-1.png)

![Tray status panel](design/tray-1.png)

## Download

NetDots 0.1.3 runs on Apple silicon Macs with macOS 13 or later. The published
build is signed with Developer ID and notarized by Apple.

### Homebrew

```
brew install --cask colinleefish/netdots/netdots
```

Homebrew 7 adds the `colinleefish/netdots` tap and trusts only the `netdots`
cask. To upgrade later:

```
brew upgrade --cask colinleefish/netdots/netdots
```

### Zip

1. Open the [latest release](https://github.com/colinleefish/netdots/releases/latest).
2. Download `NetDots-0.1.3-macOS.zip`.
3. Unzip the file and move `NetDots.app` to Applications.
4. Open NetDots from Applications. macOS may ask you to confirm the first launch.

The current zip is also available directly:
[NetDots-0.1.3-macOS.zip](https://github.com/colinleefish/netdots/releases/download/v0.1.3/NetDots-0.1.3-macOS.zip).

## First launch

If `~/Library/Application Support/NetDots/config.json` is missing, NetDots
writes nine default checks:

| Slot | Name | Protocol | Target |
| --- | --- | --- | --- |
| 1 | AliDNS | Ping | 223.5.5.5 |
| 2 | DNSPod | Ping | 119.29.29.29 |
| 3 | Google DNS | Ping | 8.8.8.8 |
| 4 | Baidu | TCP | www.baidu.com:443 |
| 5 | Apple | TCP | www.apple.com:443 |
| 6 | GitHub | TCP | github.com:443 |
| 7 | Baidu Web | HTTPS | https://www.baidu.com |
| 8 | Apple Web | HTTPS | https://www.apple.com |
| 9 | GitHub Web | HTTPS | https://github.com |

Each default check runs every 10 seconds, times out after 2000 ms, and turns
yellow above 200 ms. Later launches keep the saved file. Clearing a slot does
not fill it again.

## Use

Each configured slot shows the name, protocol, and latest result, for example
`Ping | 12 ms`. Green means healthy, yellow means slow, and red means offline.
Click a slot to edit it. Drag one slot onto another to swap their positions.
The window stays at a fixed size and cannot be maximized.

Escape, Cancel, or a click outside the editor closes it. Remove clears a
configured slot. Settings chooses circle or square indicators and can register
Launch at login.

Closing the window keeps NetDots in the tray. Click the tray icon to open a
status panel with the same nine checks. Dashboard opens the main window. Exit
quits NetDots.

Pause checks stops the scheduler. Test in the editor runs one real check.

## Configuration

On macOS the configuration file is
`~/Library/Application Support/NetDots/config.json`. A sandboxed Mac App Store
build stores the same file inside the app container. The JSON file stores
targets in plain text. Avoid credentials in URLs.

TCP measures connection time. Ping sends one ICMP echo to a hostname or IP.
HTTPS checks response headers without following redirects and treats status
codes of 400 or more as failures. Closing the window does not stop the
scheduler.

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

The Wails service in [backend.go](backend.go) exposes Load, Save, Snapshot, Test,
Pause, Paused, Version, OpenPrivacy and OpenSupport. Run **go test -race ./...**
for concurrency and lifecycle checks.

## Design

Open [Desktop.op](design/Desktop.op) in OpenPencil to edit the dashboard and slot editor.

[MIT](LICENSE)
