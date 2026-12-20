# NetDots · 网点

[![Desktop build](https://github.com/colinleefish/netdots/actions/workflows/build.yml/badge.svg)](https://github.com/colinleefish/netdots/actions/workflows/build.yml)

Nine dots in your system tray. Each position tracks one network check.

![Tray and monitor editor mockups](design/preview.png)

## Try the prototype

Click the tray icon. The nine example rows are **simulated** and generate no traffic.
Select a row, enter a TCP address such as `localhost:8080` or an HTTPS URL you control,
then save. Positions run left to right, top to bottom. In a mixed grid, **D** marks
the remaining demos. Pause checks to turn the dots gray.

- Green means the check succeeded in 250 ms or less. Amber means a slower success.
- Red means a connection error, a four-second timeout or HTTP status 400 or higher.
- TCP measures connection time. HTTPS uses GET and measures time to response headers without following redirects.
- The webview requests checks every ten seconds while running. Sleep and background timer throttling can delay checks.

Configuration stays in webview local storage in plain text. Avoid secrets in URLs.
This early build has nine fixed slots. ICMP, resizing the grid and background scheduling in Go are future work.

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
Set `NETDOTS_PREVIEW=1` to show the panel at launch.
For macOS, `make mac` creates an ad hoc signed app for local use.
The [CI workflow](.github/workflows/build.yml) produces platform-specific build artifacts.
These are development builds without distribution signing or notarization.

## Design

Open [NetDots.op](design/NetDots.op) in OpenPencil to edit the tray and monitor editor.
The design uses sample data. Saving a real monitor requires an explicit target.

[MIT](LICENSE)
