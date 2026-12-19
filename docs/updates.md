# SayRel 自动更新与发布

## 用户如何收到更新

从 0.1.1 起，使用正式构建并安装在可写目录的 Apple Silicon 版会在启动约 10 秒后检查 [GitHub 最新正式版](https://github.com/Yohoia/SayRel/releases/latest)，持续运行时默认每 24 小时检查。应用关闭时不会收到通知。开发模式和直接从只读 DMG 启动时无法自动更新。

发现更高版本会显示更新说明，可选择安装、稍后提醒或跳过。默认需要确认安装，用户可在更新窗口选择后续自动下载安装。安装后可重启生效。点击侧栏版本号、菜单或「关于」页的「检查更新」可查看已跳过的版本。MyGo 将偏好和检查时间保存在应用数据目录的 `updater.json`。

0.1.0 没有内置发布源和公钥。已有用户需手动安装一次新版。首个正式版发布之前，手动检查可能提示请求失败。

## 发布一个版本

1. 修改 `mygo.json` 的 `version`，例如 `0.1.2`。在 `CHANGELOG.md` 顶部加入同名的 `## 0.1.2` 段落和面向用户的更新说明。每次发布使用更高的新版本号。
2. 在 macOS 上运行 `bash scripts/release.sh local`。脚本从 Git 已跟踪的源码构建 Swift 库和应用，新增源码应先加入 Git。测试产物在 `build/releases/local/<版本>/`，使用临时应用签名，仅供本地验证。
3. 提交并推送准备发布的代码，保持工作区干净。确认 GitHub CLI 已登录且能写入 Yohoia/SayRel。配置 Developer ID Application 证书和已存入钥匙串的 notarytool 配置，执行以下命令。脚本会提交 Apple 公证，在 GitHub 创建草稿并上传三个文件。

```sh
export SAYREL_SIGN_IDENTITY='Developer ID Application: 你的名称 (团队 ID)'
export SAYREL_NOTARY_PROFILE='你的公证配置名称'
bash scripts/release.sh draft
```

4. 在 [Releases](https://github.com/Yohoia/SayRel/releases) 核对草稿的提交、标签 `v<版本>`、说明、DMG、完整更新包 `sayrel-<版本>-darwin-arm64.tar.gz` 和 `update-darwin-arm64.json`。确认后发布为 Latest 正式版。草稿和预发布版不会进入默认检查渠道。保持仓库公开，保留对应标签和附件。
5. 用上一版已接入更新的应用检查，核对说明、下载、重启后版本号，再确认同版本不会重复提示。首次可在本地测试包上验证检查，实际跨版本验收需要第二个更高版本。

## 更新签名

更新私钥与 Apple 应用签名证书分开管理。脚本默认读取
`~/Library/Application Support/mygo/update-keys/SayRel/mygo-update.key`，
也支持从安全的秘密管理工具注入 `MYGO_UPDATER_PRIVATE_KEY`。请在首次发布前加密备份私钥，切勿提交或上传到 Release。公钥已写入 `mygo.json`。更换密钥会使旧客户端无法验证新包。脚本默认只发布完整包，暂不生成增量包。
