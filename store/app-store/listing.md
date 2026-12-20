# App Store 商品页文案

把下面各栏直接贴进 App Store Connect。主语言建议用 English (U.S.)，再加 Simplified Chinese。应用界面目前只有英文，中文商品页可以继续使用带中文标题的截图。

提交前先把隐私政策页和支持页放到可公开访问的网址。草稿见 [privacy-policy.md](privacy-policy.md) 和 [privacy-policy-zh.md](privacy-policy-zh.md)。

## English (U.S.)

| Field | Limit | Value |
| --- | --- | --- |
| Name | 30 characters | NetDots |
| Subtitle | 30 characters | Nine checks in your menu bar |
| Promotional Text | 170 characters | Watch nine TCP, Ping, and HTTPS checks from the menu bar. Green is healthy, yellow is slow, red is offline. |
| Keywords | 100 bytes | ping,tcp,https,latency,monitor,status,tray,network,uptime,dns |
| Primary Category | — | Utilities |
| Secondary Category | — | Developer Tools |
| Copyright | — | 2026 GUANGHUI LI |
| SKU | — | netdots-mac |
| Bundle ID | — | com.colinleefish.netdots |

### Description

```
NetDots puts nine network checks in your menu bar.

Each slot can watch one target with TCP, Ping, or HTTPS. The nine-dot icon shows the latest result: green is healthy, yellow is slower than your threshold, red is offline, and gray means the slot is empty, disabled, or paused.

Open the window to see latency in milliseconds. Click a slot to edit its name, target, interval, timeout, and slow threshold. Drag one slot onto another to swap their positions. Test runs a single check before you save.

Closing the window keeps NetDots running. Use Open or Quit from the menu bar icon. You can pause every check, switch the dots between circles and squares, and launch NetDots at login.

Configuration stays on this Mac. NetDots does not create an account and does not send your targets to the developer.
```

### What’s New

首发版本不填这一栏。

## 简体中文

| 字段 | 上限 | 填写 |
| --- | --- | --- |
| 名称 | 30 个字符 | NetDots 网点 |
| 副标题 | 30 个字符 | 菜单栏里的九格网络检查 |
| 推广文本 | 170 个字符 | 在菜单栏查看九项 TCP、Ping 和 HTTPS 检查。绿色正常，黄色偏慢，红色离线。 |
| 关键词 | 100 字节 | 网络监控,延迟检测,菜单栏,连通性,状态灯,端口检查 |
| 版权 | — | 2026 GUANGHUI LI |

关键词栏必须用英文逗号分隔，这是 App Store Connect 的字段格式。每个词要超过 2 个字符。

### 描述

```
NetDots 在菜单栏显示九项网络检查。

每个格子可以用 TCP、Ping 或 HTTPS 监视一个目标。九宫格图标显示最近一次结果：绿色表示正常，黄色表示慢于你设定的阈值，红色表示离线，灰色表示格子为空、已停用或已暂停。

打开窗口即可看到毫秒级延迟。点一个格子，可以编辑名称、目标、间隔、超时和偏慢阈值。把一个格子拖到另一个格子上，即可对调位置。保存前可以先点 Test 做一次检查。

关闭窗口后，NetDots 继续运行。通过菜单栏图标可以重新打开或退出。你可以暂停全部检查，把圆点改成方块，并选择登录时启动。

配置只保存在这台 Mac 上。NetDots 不创建账号，也不会把你填写的目标发给开发者。
```

## 截图

Mac 截图必须是 16:10，可选尺寸为 1280×800、1440×900、2560×1600、2880×1800。这里准备的是 2880×1800 PNG，无透明通道。每种语言最多 10 张，至少 1 张。

建议上传顺序：

1. `screenshots/en/01-dashboard.png` 或 `screenshots/zh-Hans/01-dashboard.png`
2. `02-editor.png`
3. `05-menubar.png`
4. `03-settings.png`
5. `04-paused.png`

截图使用演示目标：Gateway、GitHub、Apple、DNS、Home NAS、Docs、CDN。提交前如果界面又改过，按同样构图重拍。

应用预览视频可选。Mac 预览必须是 1920×1080，时长 15～30 秒。首发可以不传。

## 图标

`icon/AppIcon-1024.png` 是 1024×1024、无透明通道的方形图。系统会自己裁圆角，不要预先裁切。`make mac`、`make dist` 和 `make mas` 会把这张图做成 `NetDots.icns` 并打进应用包。App Store Connect 没有单独的图标上传栏。

## 审核备注

见 [review-notes.md](review-notes.md)。
