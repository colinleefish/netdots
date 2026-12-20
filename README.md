# NetDots · 网点

See which hosts are reachable, which services are slow, and which checks failed
without leaving your Mac’s menu bar. Each of the nine dots matches the same
position on the dashboard.

[![NetDots in the Mac menu bar with nine live checks and their response times](store/app-store/screenshots/en/05-menubar.png)](store/app-store/screenshots/en/05-menubar.png)

## Install

NetDots runs on **Apple silicon Macs with macOS 13 or later**.

```sh
brew install --cask colinleefish/netdots/netdots
```

Or download the macOS ZIP from the [latest release](https://github.com/colinleefish/netdots/releases/latest),
unzip it, and drag **NetDots.app** into **Applications**.

**Upgrading from 0.1.3 or earlier?** Version 0.1.4 changes the check names in
the configuration file. Quit NetDots and move `~/Library/Application Support/NetDots/config.json`
to a backup location before opening 0.1.4. NetDots will create a fresh set of
checks. You can refer to the backup when re-entering custom targets.

## Read the dots

Click the menu bar icon to [see the latest readings](docs/images/menu-bar-demo.png). Choose **Dashboard** to
edit your checks.

| Color | Meaning |
| --- | --- |
| 🟢 Green | The check succeeded within your latency threshold. |
| 🟡 Yellow | The check succeeded but took longer than the threshold. |
| 🔴 Red | The check failed or timed out. |
| ⚪ Gray | The slot is empty, disabled, paused, or waiting for a result. |

On first launch, NetDots starts nine checks against AliDNS, DNSPod, Google DNS,
Baidu, Apple, and GitHub. The default interval is 10 seconds, the slow threshold
is 200 ms, and the timeout is 2 seconds.

## Set up your own checks

<p align="center">
  <a href="store/app-store/screenshots/en/01-dashboard.png"><img src="store/app-store/screenshots/en/01-dashboard.png" width="49%" alt="Dashboard with a timeout on Staging and a slow response from Docs"></a>
  <a href="store/app-store/screenshots/en/02-editor.png"><img src="store/app-store/screenshots/en/02-editor.png" width="49%" alt="Editor showing an HTTP check with its target, interval, timeout and slow threshold"></a>
</p>

Click a slot, enter a name, and choose a check type. Use **Test** to try the
target once, then **Save**. Drag one slot onto another to swap them.

| Type | Example target | What it measures |
| --- | --- | --- |
| PING | `192.168.1.1` | Time for an ICMP echo reply |
| TCP | `github.com:443` | Time to open a connection to a port |
| HTTP | `https://example.com` | Time to retrieve a response, including its body, over HTTP or HTTPS |

HTTP checks stop at the first response. Redirects are not followed. Status
codes of 400 or higher count as failures.

**Pause checks** keeps the last readings on screen. Closing the dashboard
leaves checks running. To quit, click the menu bar icon and choose **Exit**.
In **Settings**, you can switch between dots and squares or enable **Launch at login**.

## Privacy and support

Checks go directly to the configured targets. NetDots stores settings locally
in plain text, so keep passwords and tokens out of URLs. No account is required.

[Privacy policy](store/app-store/privacy-policy.md) ·
[Report an issue](https://github.com/colinleefish/netdots/issues) ·
[Build from source](docs/development.md) ·
[MIT license](LICENSE)
