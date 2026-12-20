# Homebrew 收录准备

NetDots 是带窗口的 Mac 应用，Homebrew 应收成 cask，不应做成从源码编译的 formula。

官方仓库 `homebrew/cask` 现在还收不了这个项目。GitHub 仓库 `colinleefish/netdots` 创建于 2026 年 12 月 20 日，目前是 0 star、0 fork、0 watcher。官方政策要求仓库通常满 30 天，并且达到公开关注门槛。仓库所有者自己提交时，门槛更高，通常要 225 star，或 90 fork / 90 watcher。未达到门槛时，先用个人 tap。

## 个人 tap

tap 仓库是 [colinleefish/homebrew-netdots](https://github.com/colinleefish/homebrew-netdots)，cask 在 `Casks/netdots.rb`。安装包是经过 Developer ID 签名并公证的 GitHub Release zip。

用户安装：

```
brew install --cask colinleefish/netdots/netdots
```

Homebrew 7 默认要求信任非官方 tap。上面这条完整 cask 名称会自动添加 tap，并且只信任 `netdots`。如果先执行 `brew tap colinleefish/netdots`，再执行 `brew install --cask netdots`，Homebrew 会拒绝加载，需要先信任这个 cask。

本机已有证书 `Developer ID Application: GUANGHUI LI (N4YPJBRBN4)`。公证凭据使用 keychain profile `rmb-notary`。

## 本机 tap

本机 tap 仓库放在 `~/Virginia/colinleefish/homebrew-netdots`。需要从本机路径验证时：

```
brew tap colinleefish/netdots ~/Virginia/colinleefish/homebrew-netdots
brew trust --cask colinleefish/netdots/netdots
brew install --cask netdots
```

## 以后提交官方 cask

达到关注门槛后，按 Homebrew 的 Adding Software 流程提交。cask 必须满足这些条件：

- 下载地址由你本人发布。
- 应用通过 Gatekeeper，不要求关闭 SIP。
- 提供可用的 `livecheck`。
- 写明卸载和 `zap` 路径。
- 在当前最新的 macOS 上能运行。

当前构建只有 arm64。如果以后提供 Intel 包，再改 `depends_on arch`。

Mac App Store 版本和 Homebrew 版本不是同一个包。App Store 包走沙盒和 Apple 分发证书。Homebrew 包走 Developer ID 和公证。如果以后只在 App Store 提供最新版，官方 cask 会失去资格。
