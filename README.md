<p align="center">
  <img src="./resources/icon.png" width="88" height="88" alt="SayRel 应用图标">
</p>

<h1 align="center">SayRel</h1>

<p align="center"><a href="https://sayrel.yohoia.cn">https://sayrel.yohoia.cn</a></p>

<p align="center"><strong>随时随地大小说</strong><br>Say Real thing everywhere<br>在 macOS 上口述、翻译、提问，把说出的想法写进正在使用的应用。</p>

<p align="center">Go · mygo 原生界面 · Swift 原生能力 · 自选模型服务</p>

<p align="center">
  <a href="#三种方式开口即用">功能</a> ·
  <a href="#从源码运行">快速开始</a> ·
  <a href="#模型与数据">模型与数据</a> ·
  <a href="#开发状态">开发状态</a>
</p>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="./assets/readme/home-dark.png">
  <source media="(prefers-color-scheme: light)" srcset="./assets/readme/home-light.png">
  <img src="./assets/readme/home-light.png" width="100%" alt="SayRel 主窗口：口述、翻译、提问快捷键与本地使用热力图">
</picture>

SayRel 是一个正在开发中的 macOS 语音输入应用，使用 **Go + mygo 原生 UI** 实现。当前产品行为以 Typeless 2.10.0 为基准，保留用户指定的首页布局、实时字幕和自选服务商功能。逐模块依据与差异见[Typeless 复核记录](docs/typeless-parity-review.md)。

## 三种方式，开口即用

- **口述 · `Fn`**：将语音转为文字、润写后插入当前应用。
- **翻译 · `Fn + 左 Shift`**：用熟悉的语言说话，将译文插入光标位置。
- **提问 · `Fn + Space`**：口头提问，结合允许发送的应用上下文或选中文字，在答案卡中查看回复。

默认快捷键按一次开始、再按一次结束，可在设置中修改。录音过程中使用悬浮条查看状态、结束或取消；提问结果支持 Markdown、复制和长内容滚动。

### 每次表达，都能接着处理

- **历史记录**：按日期和模式查看结果，复制、下载录音、重新转写和删除；问答历史可重新查看答案或打开明确的网页动作。
- **个人词典**：添加、编辑常用词与专有名词，搜索、分类、批量删除及导入 CSV。自动学习采用 LiquidType 0.2.0 的观察、独立提词与编辑校验逻辑，明确启用后自动入库，通知支持停留撤销，撤销后持久记住拒绝；旧候选模式已替换。Typeless 云端 traits 与表达风格学习未接入。
- **实时字幕**：实时转写模型可在悬浮条上方预览最近两行文字，支持设置开关。
- **使用统计**：从本地历史计算字数、口述时长和活跃天数，用热力图查看使用节奏。
- **日常设置**：快捷键、翻译目标、语言变体、麦克风检测，以及原版 58 套界面语言和浅深色外观；本地服务商补充文案使用中英文。

<details>
<summary><strong>查看服务商、历史记录和设置界面</strong></summary>

#### 模型服务商

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="./assets/readme/providers-dark.png">
  <img src="./assets/readme/providers-light.png" width="100%" alt="SayRel 服务商页面：选择并配置语音转写或文本润写服务">
</picture>

#### 历史记录

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="./assets/readme/history-dark.png">
  <img src="./assets/readme/history-light.png" width="100%" alt="SayRel 历史记录页面：按日期查看口述与翻译结果">
</picture>

#### 设置

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="./assets/readme/settings-dark.png">
  <img src="./assets/readme/settings-light.png" width="100%" alt="SayRel 设置页面：配置三种模式的快捷键、界面语言和翻译目标">
</picture>

以上截图由当前代码渲染，内容为测试示例数据。

</details>

## 从源码运行

需要 **macOS 13 或更高版本、Go 1.27.3，以及提供 `swiftc` 的 Xcode Command Line Tools**。以下打包启动流程面向 Apple Silicon；当前启动脚本使用 `darwin-arm64` 产物目录。

在仓库根目录执行：

```sh
export GOCACHE=/private/tmp/mygo-sayrel-gocache

# 编译 Swift 原生能力层
bash native/build.sh

# 启动开发模式（使用本机已有的固定签名）
go tool mygo dev -sign 'SayRel Local Signing'
```

`SayRel Local Signing` 是本项目开发机已有的证书；其他电脑请通过 `-sign` 指定自己的固定签名。mygo 开发模式默认使用临时签名，重编译后旧权限可能失效，即使系统设置仍显示开关已开启。日常验证录音与快捷键时，请保持使用同一签名。

首次使用时：

1. 打开 **服务商**，分别配置语音转写和文本润写服务，填写凭据并选择模型。
2. 授予 **麦克风**与**辅助功能**权限，前者用于录音，后者用于全局快捷键和文字插入。
3. 将光标放进文本编辑器，按 `Fn` 开始说话，再按一次结束，核对插入结果。

### 构建应用

```sh
export GOCACHE=/private/tmp/mygo-sayrel-gocache
go tool mygo build -sign -
sh scripts/launch_app.sh
```

应用和 DMG 位于 `build/darwin-arm64/`。`-sign -` 使用本地 ad hoc 签名；仓库配置中的 `SayRel Local Signing` 是开发者本机证书，有自己的证书时可通过 `-sign` 指定。

正式应用请通过启动脚本或 Finder 打开 `.app`，以便 macOS 正确归属录音权限。仓库建议放在 `~/mygo-SayRel` 等普通目录，避免 Desktop / Documents 的 FileProvider 扩展属性干扰签名。

## 模型与数据

**转写与润写分别选择。** 内置 33 个服务商预设，其中 10 个用于语音转写、23 个用于文本润写，同时支持自定义服务商。本地 Whisper 需要另行准备 `whisper-cli` 与模型文件；本地润写可配置 Ollama 等服务。

处理流程为：**录音 → 转写 → 润写、翻译或回答 → 插入文字或显示答案卡**。实时转写支持的服务在失败时可使用完整录音走批量回退，具体能力取决于所选服务商和模型。

**历史保存在本机，模型请求发往你选择的服务。** 录音保存、保留时长、编辑学习及上下文发送由设置控制。选择远程模型时，相应录音、文字或已允许的上下文会发送到该服务商处理。

API 凭据与普通设置分开保存：使用 AES-256-GCM 加密后写入本地 SQLite，密钥保存在独立的本地文件中，普通设置 JSON 不保存明文密钥。该方案不提供主密码保护；备份与恢复时需要同时保留凭据数据库和密钥文件。细节见[本地凭据存储](./docs/credentials.md)。

## 开发状态

当前版本为 **0.1.0**，主要功能已接入，仍在对齐交互细节并进行实机验收。已有真实口述和提问模型链路记录；完整翻译插入、不同目标应用、设备切换及长录音等场景仍需继续验证。

2026-11-10：按用户选择接入 LiquidType 0.2.0 模型热词学习，明确启用后使用当前润写模型分析口述编辑并自动入库，旧规则和候选模式已替换。来源、使用和验证见[学习适配](docs/liquidtype-learning-implementation.md)。表达风格学习尚未实现，F09 方案继续暂存研究。

首次使用引导与三种互动练习已接入，见 [M6 记录](./docs/m6-onboarding.md)。Ask anything 已加入回答/替换分流、选文原位改写和只读内容答案卡，见[对齐记录](./docs/ask-anything-alignment.md)；网页跳转、四站点搜索结果页，以及答案卡联网回答与来源引用已接入，见[网页功能记录](./docs/web-actions.md)。联网检索默认关闭，支持 Firecrawl 和 Tavily 独立配置、连接测试与默认服务选择。已接入 [GitHub 自动更新与发布流程](docs/updates.md)，正式公证和线上升级尚待验证。个性化统计仍在开发中，当前范围与差异以[Typeless 逐模块复核](./docs/typeless-parity-review.md)为准。功能接入、模拟协议测试和真实设备验收分别记录，实机结果见[原生验收记录](./docs/native-acceptance.md)。

### 参与开发

根目录 `main.go` 负责启动，应用实现与对应测试位于 `internal/app/`。界面使用 mygo 原生组件，业务逻辑位于 `internal/`，Swift 与 Go 的原生桥接位于 `native/`。快捷键、录音状态机和模型协议尽量保留原版行为。

开发入口见[文档索引](./docs/README.md)、[项目目录说明](./docs/project-structure.md)与[检查脚本说明](./scripts/README.md)。

```sh
GOCACHE=/private/tmp/mygo-sayrel-gocache go test ./...
```

原生测试依赖已编译的 helper，部分检查需要 macOS 图形会话及相应权限。构建产物与原生 dylib 不提交。

| 进一步了解 | 文档 |
| --- | --- |
| 功能范围与剩余工作 | [Typeless 逐模块复核](./docs/typeless-parity-review.md) |
| 页面、悬浮条与答案卡 | [Typeless UI 对齐记录](./docs/typeless-ui-alignment.md) |
| 历史、音频导出和重试 | [逐模块复核：历史界面与重试](./docs/typeless-parity-review.md#逐模块结果) |
| 字数、天数与热力图口径 | [首页统计](./docs/home-statistics.md) |
| 自动热词学习 | [词典学习](./docs/dictionary-learning.md) |
| 本地凭据与迁移行为 | [凭据存储](./docs/credentials.md) |
