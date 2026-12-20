# NetDots 上架准备

这份说明对应两件事：把 NetDots 提交到 Mac App Store，以及让 Homebrew 能安装它。商品页文案、截图、图标和隐私政策草稿放在 `store/` 里。

Mac App Store 和 Homebrew 要发两种包。App Store 包必须沙盒化，并用 Apple 的 Mac App Store 证书签名。Homebrew 包必须用 Developer ID 签名，并完成 Apple 公证。`make mac` 只做 ad hoc 签名，供本机开发使用。`make dist` 用 Developer ID 签名。`make mas` 打出带沙盒权限的本机检查包。

## 当前已经具备的条件

- Apple Developer 账号可用。钥匙串里有 `Developer ID Application: GUANGHUI LI (N4YPJBRBN4)` 和 `Apple Development: GUANGHUI LI (NXYVGWZK69)`。
- 本机已安装 Xcode。
- Bundle ID 已定为 `com.colinleefish.netdots`。
- 源码仓库公开，许可证是 MIT。
- 商品页英文和简体中文文案、2880×1800 截图、1024 图标草稿已经备好。
- 程序已改完下面 6 项里能在仓库内完成的部分。详见下一节。

## 程序侧已经改完的事项

1. `make mas` 使用 [build/NetDots.mas.entitlements](../build/NetDots.mas.entitlements)，打开 App Sandbox、网络客户端权限和网络服务器权限。Homebrew 和本机开发包不加沙盒，配置仍写在原来的 Application Support 目录。
2. macOS 的“登录时启动”改用 `SMAppService`。启动时会删掉旧的 `~/Library/LaunchAgents/com.colinleefish.netdots.plist`。该选项默认关闭。
3. macOS 上的 Ping 只用 ICMP 套接字，不再调用 `/sbin/ping`。
4. 配置路径仍通过系统的用户配置目录解析。沙盒构建里，这个目录会落到应用容器内。
5. 应用包带上图标、`LSApplicationCategoryType`、版权信息和最低系统版本 13.0。
6. 设置页提供 Privacy Policy 和 Support。隐私政策页打进应用，打开后在浏览器中显示。

HTTPS 检查使用系统加密。出口合规问卷通常可以声明应用只使用豁免加密。隐私问卷按当前实现可以选择“不收集数据”。

## 提交前还缺的事项

1. 用 Mac App Store 证书和描述文件打包。现在只有 Developer ID 和 Apple Development 证书，还没有 App Store 分发证书，也没有 App Store Connect API 密钥。`make mas` 只能做本机沙盒检查，不能直接上传。
2. 把隐私政策和支持页发布到可公开访问的网址。App Store Connect 要填这两个网址。应用内入口已经有了，公开网址还没有。
3. 配置 `notarytool` 凭据并完成公证。本机还没有保存公证凭据。
4. 发布带版本号的 GitHub Release，并计算 zip 的 SHA-256。
5. 官方 `homebrew/cask` 仍不够门槛。仓库创建于 2026 年 12 月 20 日，目前关注数不够。先用个人 tap。

## App Store Connect 要填的材料

在 App Store Connect 新建 macOS 应用后，按 [app-store/listing.md](app-store/listing.md) 填写名称、副标题、描述、关键词和分类。然后上传：

- [app-store/screenshots/en](app-store/screenshots/en) 或 [app-store/screenshots/zh-Hans](app-store/screenshots/zh-Hans) 中的 5 张截图
- 构建产物中的 1024 图标
- 隐私政策网址
- 支持网址。该页需要能联系到你，GitHub 仓库首页通常不够。
- 隐私问卷。按当前实现，选择“不收集数据”。
- 年龄分级问卷
- [app-store/review-notes.md](app-store/review-notes.md) 中的审核备注

Mac 截图必须是 16:10，并且不能带透明通道。应用预览视频可选。引导说明已经做进这 5 张截图的标题里，应用内不必再做一套首次启动页。设置页在这次改动后多了 Privacy Policy 和 Support，提交前需要重拍设置截图。

如果要在中国大陆区上架，还要准备 ICP 备案号。没有备案时，可以先不上架中国大陆区。

欧盟区需要声明你是否属于《数字服务法》中的交易者。个人免费工具通常选非交易者，以你在 App Store Connect 里看到的问卷为准。

## Homebrew 要准备的材料

先发个人 tap，不要直接提交 `homebrew/cask`。仓库今天刚创建，star 数为 0，官方关注门槛还达不到。具体步骤见 [homebrew/README.md](homebrew/README.md)。

Homebrew 需要这些东西：

- Developer ID 签名并公证过的 `NetDots.app`
- 带版本号的 GitHub Release zip
- zip 的 SHA-256
- 可公开访问的项目主页
- 能自动发现新版本的 `livecheck`

本机还没有配置 `notarytool` 凭据。公证前先保存 Apple ID 的 App 专用密码，或 App Store Connect API 密钥。

## 建议顺序

1. 把隐私政策和支持页发布到 `colinleefish.com` 或 GitHub Pages。
2. 配置公证凭据，做 Developer ID 公证包，发 GitHub Release。
3. 把个人 Homebrew tap 的下载地址改成 Release zip。
4. 申请 Mac App Store 分发证书和描述文件，打沙盒包，上传 App Store Connect，提交审核。

商品页截图用的是演示目标，没有使用你本机配置里的工作域名。提交前如果界面又改过，需要重拍。
