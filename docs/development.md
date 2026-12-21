# Developing NetDots

Install Go 1.26 or later and Node.js 24 or later. The
[Go module](../go.mod) pins Wails v3. The build embeds the Vue bundle from
`frontend/dist` in the Go binary. No global Wails CLI is required.

## Local builds

Run commands from the repository root. Use `make test` first to install locked
frontend dependencies, build the web views, and run the Node and Go tests.
Then run `go vet ./...` and `go test -race ./...` on a race-enabled platform.

| Platform | Requirements | Build and run |
| --- | --- | --- |
| macOS | Xcode Command Line Tools | `make mac` then `open bin/NetDots.app` |
| Ubuntu 24.04 | build-essential, pkg-config, libgtk-4-dev, libwebkitgtk-6.0-dev, tray with StatusNotifierItem | `make build` then `./bin/NetDots` |
| Windows | WebView2 runtime | Run the commands below in PowerShell |

```powershell
Set-Location frontend
npm ci
npm test
npm run build
Set-Location ..
go test ./...
go build -trimpath -tags production -ldflags="-H windowsgui" -o NetDots.exe .
```

`make run` launches the desktop app with the current user's settings. A fresh
profile starts nine public network checks. The macOS config lives at
`~/Library/Application Support/NetDots/config.json` or inside the app container
for a sandboxed build.

## Repository map

| Path | Responsibility |
| --- | --- |
| [main.go](../main.go), [backend.go](../backend.go), [tray.go](../tray.go) | Wails lifecycle, service methods, windows, menu bar icon |
| [internal/monitor](../internal/monitor) | Configuration, scheduling, network checks and results |
| [internal/autostart](../internal/autostart) | Platform-specific launch at login |
| [frontend/src](../frontend/src) | Dashboard, tray panel, shared presentation and status events |
| [build](../build) | macOS bundle template and entitlements |
| [privacy](../privacy) | Offline privacy page embedded in the app |
| [design](../design) | OpenPencil [desktop design](../design/Desktop.op), earlier studies in archive, exports in previews |
| [store](../store/README.md) | Distribution checklist, App Store material and Homebrew cask |

## README screenshots

With Google Chrome installed, run `cd frontend && npm ci && npm run screenshots`.
The [capture script](../frontend/scripts/screenshots.mjs) renders the production
Vue bundle in headless Chrome at the desktop and tray window sizes. It supplies
fixed sample readings through a mock Wails bridge. No user settings or network
targets are used. The script writes the paired images and standalone menu bar demo to
[images](images), plus five 2880 × 1800 previews per language under
[App Store screenshots](../store/app-store/screenshots). The menu bar around
the Vue panel is a mockup. Check native appearance before submission.

## Distribution

[VERSION](../VERSION) supplies the app version, bundle short version and zip
name. Increment the build number in [Info.plist](../build/Info.plist) separately.
[CI](../.github/workflows/build.yml) produces development artifacts.
See the [release checklist](../store/README.md) for signing and distribution.

## GitHub release workflow

1. Open an issue with the observed behavior and a reproducible acceptance check. Link the fix to it and run CI. Bump VERSION and the macOS build number before packaging.
2. Publish a GitHub **pre-release** from the tested commit using the final version tag. Follow the [signing checklist](../store/README.md) and include the SHA-256 of the signed, notarized and stapled ZIP. Keep the previous stable release and public Homebrew tap unchanged.
3. Back up the installed app and configuration. Download the pre-release from GitHub, verify its checksum and Gatekeeper assessment, and reinstall without removing user data. Test the issue on that installation, including a restart. If verification fails, restore the previous version and leave the candidate unpublished as a stable release.
4. After acceptance, merge the fix and promote the same GitHub release to **Latest**. Keep the tag and asset unchanged. Verify the published checksum, then update the Homebrew cask and tap.
