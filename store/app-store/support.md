# NetDots support

NetDots runs in the Mac menu bar. Click the nine-dot icon and choose **Dashboard** to open the window. Closing the window keeps checks running. Choose **Exit** in the menu bar panel to quit.

## A check is red or yellow

Click the slot and select **Test**. A yellow dot means the response exceeded your **Slow above** setting. A red dot means that particular check failed. A host may block PING even when its website works. For a website, try HTTP with the full URL, including `https://`. For a port, try TCP with a target such as `example.com:443`.

## The dots are gray

Choose **Resume checks** if the dashboard is paused. Open the slot to confirm that it has a target and **Enabled** is on. An empty slot stays gray.

## Launch at login

Turn on **Launch at login** in NetDots Settings. If the app does not start at login, check Login Items in macOS System Settings.

## Contact

[Contact the developer on GitHub](https://github.com/colinleefish/netdots/issues/new). Include your macOS version, the NetDots version shown in the sidebar, the check type and the error message. Issues are public. Omit private hostnames, IP addresses, tokens, and configuration files.

[Privacy policy](privacy-policy.md)
