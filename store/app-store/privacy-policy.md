# NetDots Privacy Policy

Effective date: 20 December 2026

NetDots is a Mac menu bar utility that checks network targets you enter. This policy describes what the app does with data.

## Data stored on your Mac

NetDots stores the monitor names, check types, targets, intervals, timeouts, appearance, and launch-at-login choice in a local configuration file. On macOS that file is `~/Library/Application Support/NetDots/config.json`. The Mac App Store build stores the same file inside the app sandbox container. You can open this policy from Settings in the app.

This configuration stays on your Mac. You can delete it by removing NetDots and deleting that file.

## Network checks

When a slot is enabled, NetDots contacts the target you entered. A TCP check opens a connection to the host and port. A Ping check sends an ICMP echo to the hostname or IP address. An HTTPS check requests the URL and reads the response headers. Those requests go to the hosts you chose. They do not go to the developer.

Do not put passwords or tokens in a target URL. The configuration file stores targets in plain text.

## Data the developer does not collect

The developer does not operate a NetDots server. The app does not create accounts, show ads, or include analytics. The developer does not receive your configuration, check results, or usage history.

## Third parties

NetDots does not share data with advertising networks or analytics providers. Your Mac, your network, and the hosts you choose to check may keep their own logs under their own policies.

## Children

NetDots is a general utility. It is not directed at children.

## Changes

If this policy changes, the updated text will be posted at the same URL, with a new effective date.

## Contact

GUANGHUI LI  
Email: replace-with-your-support-email  
Web: https://github.com/colinleefish/netdots
