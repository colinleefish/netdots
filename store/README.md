# NetDots 发布清单

## 版本和本机验证

1. 在仓库根目录的 [VERSION](../VERSION) 填写版本号，例如 `0.1.4`。在 [Info.plist](../build/Info.plist) 单独递增 `CFBundleVersion` 构建号，保留 `@VERSION@` 占位符。
2. 运行 `make test`、`go test -race ./...` 和 `go vet ./...`。用 `make mac` 生成本机临时签名包，核对设置、托盘、暂停、拖拽、首次启动、配置保存与重开和版本显示。
3. 核对 README、应用内隐私页、商店文案和截图。确认提交中包含需要分发的文件。原始截图放在 captures，商品页成图放在 screenshots。按[开发文档](../docs/development.md#readme-screenshots)更新截图。

## GitHub Release 和 Homebrew

1. 在 Apple silicon Mac 上运行 `make dist`。这一步生成 Developer ID 签名的 zip，公证另行完成。
2. 提交公证，确认通过后给应用附加公证票据，重新压缩并验证最终下载包。用 `shasum -a 256` 计算最终 zip 的校验值。
3. 核对标签、版本号和文件名，发布 GitHub Release。确认 README 的最新发布链接可用，更新 [cask](homebrew/netdots.rb) 的版本与校验值，再更新[独立 tap](homebrew/README.md)。验证安装和升级。

## Mac App Store

`make mas` 使用 Apple Development 签名和 [沙盒权限](../build/NetDots.mas.entitlements)，仅供本机检查。提交时另用分发证书和描述文件打包。确认公开隐私政策和支持网址可访问。

## App Store Connect 要填的材料

在 App Store Connect 新建 macOS 应用后，按 [app-store/listing.md](app-store/listing.md) 填写名称、副标题、描述、关键词和分类。然后上传：

- [app-store/screenshots/en](app-store/screenshots/en) 或 [app-store/screenshots/zh-Hans](app-store/screenshots/zh-Hans) 中的 5 张截图
- 构建产物中的 1024 图标
- 隐私政策网址
- 支持网址。该页需要能联系到你，GitHub 仓库首页通常不够。
- 隐私问卷。按当前实现，选择“不收集数据”。
- 年龄分级问卷
- [app-store/review-notes.md](app-store/review-notes.md) 中的审核备注

Mac 截图必须是 16:10，并且不能带透明通道。应用预览视频可选。引导说明已经做进这 5 张截图的标题里，应用内不必再做一套首次启动页。提交前核对截图与当前界面是否一致。

如果要在中国大陆区上架，还要准备 ICP 备案号。没有备案时，可以先不上架中国大陆区。

欧盟区需要声明你是否属于《数字服务法》中的交易者。个人免费工具通常选非交易者，以你在 App Store Connect 里看到的问卷为准。
