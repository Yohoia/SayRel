# mygo-SayRel 开发计划

- 日期：2026-11-03
- 来源项目：`/Users/yohoia/Desktop/Yohoia/SayRel`（Electron + React + Swift helper）
- 目标：用 Go 和 mygo 原生 UI 重写 SayRel。原生能力层沿用现有 Swift helper（方案 A），Go 通过 purego 在运行时加载。
- 项目路径：`/Users/yohoia/mygo-SayRel`（勿放 `~/Desktop` 下构建，见下方构建环境注意）。
- 状态：M0–M4 已完成；M5 进行中（步骤 1 已搭骨架：Typeless 主题、隐藏标题栏、侧边栏导航与六个页面占位，托盘点击打开主窗口）。

## 1. 已确认的决定

| 事项 | 决定 |
| --- | --- |
| UI | mygo 原生 `package ui`，不用 WebView 和 React |
| 原生能力层 | 方案 A：复用 SayRel 的 4 个 Swift helper，新增 `AudioHelper` |
| FFI | purego，不用 cgo，构建保持 mygo 默认的 `CGO_ENABLED=0` |
| 设计 | 借重写重新设计，不要求和旧版像素一致 |
| 第一版服务商 | 润写只做 DeepSeek，转写只做阿里云 Qwen ASR（实时和批量） |
| 旧版数据 | 不导入，新版首次启动按全新安装处理 |
| 仓库 | 独立 git 仓库，不放进 SayRel |

## 2. 技术栈

| 层 | 选型 | 说明 |
| --- | --- | --- |
| 语言 | Go 1.27 | 本机已装 1.27.3 |
| 桌面框架 | mygo v0.7.4，锁定版本 | 0.x 版本，升级单独提交 |
| UI | `mygo/ui`，图表用 `ui/chart`，Markdown 用 `ui/markdown` | |
| 项目配置 | `mygo.json` | 原生 UI 项目没有前端，kero 和 mygo-cloudmusic 都用 `mygo.json` 而不是 `mygo.config.ts` |
| 原生能力 | Swift helper 编译成 dylib，`@_cdecl` 导出 C ABI | 和 SayRel 现在的做法一样 |
| FFI | `github.com/ebitengine/purego` v0.11.1 | mygo、kero、mygo-cloudmusic 用的都是这个版本 |
| 存储 | SQLite：mygo `plugins/sqlite` | 已选定；purego 加载原生库，无 cgo；M4 建表 |
| 音频编码 | Opus：`github.com/tphakala/go-opus` | 已查证；纯 Go 编码器，无 cgo；仅开启“保存音频”时需要 |
| 网络 | `net/http`，WebSocket 用 `coder/websocket` 或 mygo `plugins/websocket` | kero 用的是 `coder/websocket` |
| 凭据 | macOS 钥匙串 | 实现方式在 M4 定（Swift helper 或 purego 调 Security.framework） |
| 日志 | `log/slog` | 可选 `sentry-go` |
| 打包更新 | `mygo build`、签名公证、mygo 自动更新 | 替代 electron-builder 和 electron-updater |

## 2.1 构建环境注意（M0 排查结论）

- 不要把这个仓库放在 `~/Desktop`（或 `~/Documents`）等 iCloud/FileProvider 托管目录里构建。
- 这些目录会被系统自动给 `.app` 打上 `com.apple.FinderInfo` 和 `com.apple.fileprovider.fpfs#P`，导致 `codesign --verify --deep --strict` 报 `resource fork, Finder information, or similar detritus not allowed`。
- `com.apple.provenance`（本机几乎所有新文件都有）不影响签名，无需处理。
- 本项目已移到 `/Users/yohoia/mygo-SayRel`，`mygo build` 后严格签名校验可通过。

## 3. 参考项目的做法

查看了 egoist/kero 和 egoist/mygo-cloudmusic 的源码（2026-11-03 的 main 分支）：

| | kero | mygo-cloudmusic |
| --- | --- | --- |
| cgo | 不用 | 不用 |
| purego 用途 | 调 `libSystem`、CoreFoundation | `Dlopen` 加载随应用分发的 sherpa-onnx dylib，`RegisterFunc` 绑定函数；用 `purego/objc` 调 AppKit |
| 原生回调 Go | 没有 | 没有 |
| 配置文件 | `mygo.json`，`infoPlist` 里写了 `NSMicrophoneUsageDescription` | `mygo.json` |

SayRel 加载 Swift dylib 的方式和 mygo-cloudmusic 加载 sherpa-onnx 一样。两个项目都没有原生代码回调 Go 的例子，SayRel 的 Fn 键和音频采集都需要回调，这是要先验证的风险。
## 4. 原生层设计（purego）

### 4.1 加载方式

1. `native/build.sh` 用 `swiftc -emit-library` 把每个 helper 编成 universal（arm64 + x86_64）dylib。
2. 产物放在 `resources/darwin/lib/`。按 mygo 的平台资源规则，只有 macOS 构建会打包这个目录，`mygo build` 会连同应用一起签名。
3. 启动时用 `mygo.App.Path(mygo.PathResources)` 找到目录，`purego.Dlopen` 加载，`purego.RegisterLibFunc` 绑定函数。
4. 任意一个 dylib 加载失败时不崩溃，对应能力标记为不可用，在 UI 里提示。

### 4.2 现有函数和绑定方式

| Helper | 导出函数 | 形式 |
| --- | --- | --- |
| KeyboardHelper | `startMonitor(cb)`、`stopMonitor`、`updateTargetShortcuts`、`setShortcutCaptureEnabled`、`resetPressingKeycodes`、`setWatcherInterval`、`getKeyboardDeviceList`、`processEvents`、`freeString` | `startMonitor` 注册常驻回调，回调参数是 JSON 字符串 |
| InputHelper | `insertText`、`insertRichText`、`deleteBackward`、`getSelectedText`、`getCurrentInputState`、`checkAccessibilityPermission`、`freeString` | 同步调用，返回 `int` 或需要释放的字符串 |
| ContextHelper | `getFocusedAppInfoAsync`、`getFocusedElementInfoAsync`、`getFocusedElementRelatedContentAsync`、`getFocusedVisibleTextAsync`、`setFocusedWindowEnhancedUserInterface`、`freeString` | 异步函数，每次调用传一个回调 |
| UtilHelper | `checkAccessibilityPermission`、`deviceIsLidOpen(Async)`、`getDeviceId`、`getAudioDevicesJSON(Async)`、`isAudioMuted`、`muteAudio`、`unmuteAudio`、`launchApplicationByName`、`freeString` | 同步和异步都有 |
| AudioHelper（新增） | `audioStart(deviceId, cb)`、`audioStop`、`audioLevel`（M1 已定稿） | 常驻回调，每 2048 帧 PCM 回调一次，附 RMS 电平 |

### 4.3 purego 的限制和对策

- **回调数量有上限**：purego 文档写明，一个进程至少能创建 2000 个回调，创建后的内存不会释放。SayRel 现在的 ContextHelper 每次调用都新建一个回调（koffi 用完会注销），照搬到 purego 会泄漏，频繁调用后会用光。
  - 对策：每类回调在启动时只创建一个。异步调用改成传请求 ID：Swift 侧函数签名改为 `func(requestId, cb)`，回调时带回 ID，Go 侧用 `map[ID]chan` 分发结果。超时的请求直接删掉，之后晚到的结果丢弃。
- **回调参数类型受限**：参数不能大于指针宽度，不能按值传结构体。现有回调只传 `char*`，满足要求。音频回调定为 `(const int16_t* data, int32 frames, float level)`。
- **回调线程**：event tap 和 AVAudioEngine 在 Swift 自己的线程上回调。回调函数里只把数据复制出来，发到 Go channel，然后立即返回，不调用 mygo UI API，不做阻塞操作。音频回调里必须在返回前复制 PCM，Swift 侧的缓冲区返回后就会被复用。
- **字符串内存**：Swift 返回的 `char*` 由 Go 复制成 `string` 后，马上调用同一个 dylib 的 `freeString`。
- **函数签名没有编译期检查**：每个 helper 写一个 Go 测试，加载真实 dylib，逐个函数调用一次，检查返回值。

### 4.4 Swift 侧需要的改动

- ContextHelper、UtilHelper 的 `*Async` 函数加 `requestId` 参数。
- 新增 `AudioHelper.swift`：AVAudioEngine 采集，可选输入设备，转成 16 kHz、单声道、int16，每 2048 帧回调一次，同时给出音量。
- 需要主线程的 AppKit 调用在 Swift 内部派发到 main queue，Go 侧不管线程。
- 其余逻辑不改。修改都记在 `native/swift/CHANGES.md`，方便和 SayRel 的版本对照。

## 5. 风险与对策

| 风险 | 现状 | 对策 |
| --- | --- | --- |
| purego 回调在 Swift 线程上的稳定性 | 参考项目都没用到 | M1 第一项：Fn 和组合键连续触发 1000 次以上，加 10 分钟持续音频回调，检查崩溃、丢事件和内存增长 |
| 悬浮条抢焦点 | mygo 文档：`Panel: true` 是 nonactivating NSPanel，显示时前台应用保持激活 | M1 实测：在备忘录、Safari、VS Code 里显示悬浮条后插入文本 |
| 裸 `Fn` 监听 | mygo 的全局快捷键不支持 `Fn` | 沿用 KeyboardHelper 的 event tap |
| 实时麦克风流 | Codex 的 POC 只验证了录 3 秒存 WAV | 新增 AudioHelper，M1 验证 |
| AppKit 和 mygo 主循环冲突 | POC 中用 cgo 把 AppKit 编进主程序后，`go run` 启动失败；mygo 官方 hello 示例用 `go run` 也失败 | 一律用 `mygo dev` 或 `mygo build` 运行；AppKit 调用留在 Swift dylib 里 |
| Opus 编码 | 只有开启“保存音频”才需要；纯 Go 的编码库还没查证 | M0 查证；没有可用的纯 Go 实现时，在 Swift 侧用 AudioToolbox 编码 |
| UI 重写工作量 | 旧版 48 个 React 组件、6 个 Hub 页面 | 分 M3、M5、M6 三阶段，先出设计稿 |
| mygo 是单作者的 0.x 项目 | API 变动快 | 锁定版本；常用 UI 组件做一层薄封装 |

如果 M1 的回调稳定性测试不通过，暂不预设备选方案，先停下来和你讨论。当时可考虑的方向：Swift 独立辅助进程（通过 stdin/stdout 或 Unix socket 传 JSON，不需要跨语言回调，但要实测权限归属）、只把回调部分改用 cgo（需要 `CGO_ENABLED=1`）。

## 6. 目录结构

```
mygo-SayRel/
├── main.go                  # 入口：App 生命周期、托盘、窗口创建
├── mygo.json                # 名称、identifier、infoPlist、签名、更新
├── go.mod
├── native/                  # 原生能力层
│   ├── swift/               # 从 SayRel/swift 复制，新增 AudioHelper.swift
│   ├── build.sh             # 编译 universal dylib 到 resources/darwin/lib/
│   ├── loader.go            # Dlopen、函数绑定、可用性
│   ├── callbacks.go         # 常驻回调与请求 ID 分发
│   ├── keyboard.go
│   ├── input.go
│   ├── context.go
│   ├── audio.go
│   ├── util.go
│   └── native_test.go       # 逐个函数的调用测试
├── internal/                # 业务逻辑，不依赖 ui/
│   ├── recording/           # 录音状态机，对应 recordingMachine.ts
│   ├── asr/                 # Qwen ASR 实时和批量，对应 providers/audio.ts、realtime*.ts
│   ├── refine/              # DeepSeek 润写与 prompt，对应 chat.ts、postprocess.ts、prompts.ts
│   ├── insertion/           # 插入与插入校验，对应 insertion.ts
│   ├── context/             # 前台应用上下文
│   ├── hotkeys/             # 快捷键注册与录制
│   ├── store/               # SQLite
│   ├── settings/            # 设置模型和默认值
│   ├── dictionary/          # 词典与编辑学习
│   ├── commands/            # 桌面命令
│   └── i18n/
├── ui/                      # 原生 UI
│   ├── theme/
│   ├── components/
│   ├── floating/            # 悬浮条
│   ├── hub/                 # 主窗口和各页面
│   ├── onboarding/
│   ├── card/                # 交互卡
│   └── sidebar/
├── resources/
│   ├── icon.png
│   ├── fonts/
│   └── darwin/lib/          # Swift dylib（构建产物，不提交）
├── locales/
├── scripts/
└── docs/
```

`internal/` 不依赖 `ui/` 和 `native/` 的具体实现，通过接口注入，业务逻辑可以不开窗口、不加载 dylib 直接测试。
## 7. 里程碑

每个里程碑结束时都要能用 `mygo build` 打出可运行的 `.app`，并通过该阶段的验收项。

### M0 项目骨架与工具链（1–2 天）

- `git init`，`go mod init`，锁定 mygo v0.7.4 和 purego v0.11.1，用 `tool` 指令引入 mygo CLI（参考项目都这样做）。
- `mygo.json`：名称、identifier、`NSMicrophoneUsageDescription`、最低系统版本。
- 复制 4 个 Swift helper，写 `native/build.sh`，产出 universal dylib。
- `native/loader.go`：加载 dylib，先绑定 `checkAccessibilityPermission` 一个函数。
- 托盘图标、`ActivationPolicyAccessory`、关掉所有窗口后应用继续运行。
- 选定 SQLite 方案，查证 Opus 编码方案。

验收：`mygo build` 打出 `.app`，托盘可见，托盘菜单能显示辅助功能权限状态。

### M1 原生能力层（4–6 天）

1. 回调稳定性测试（决定能否继续的检查点）：KeyboardHelper 的 Fn 回调和 AudioHelper 的 PCM 回调，按第 5 节的标准测试。
2. Swift 侧改动：异步函数加请求 ID，新增 AudioHelper。
3. Go 侧完整绑定 4.2 节所有函数，写 `native_test.go`。
4. 悬浮条测试：`Panel: true` 窗口显示时，在备忘录、Safari、VS Code 里插入文本。

验收：调试窗口里按住 Fn 开始录音，松开后把固定文本插进前台应用，前台应用保持焦点；稳定性测试通过。

### M2 录音与转写主链路（5–7 天）

- 状态机：严格复刻原版 `src/main/services/recordingMachine.ts` 的 6 个阶段 `idle / long_pressing / starting / recording / finishing / error`，带 session ID，旧会话的事件一律丢弃。转写→润写→插入是 `process()` 内部流程，不是阶段。
- 实时 ASR：阿里云 Qwen realtime 模型。保留旧版的约束：排队音频上限 15 秒、连接确认超时 15 秒、结束超时 45 秒、失败后用缓存的完整音频走同一服务商批量重试（`batch-fallback`）。
- 批量 ASR：阿里云 Qwen batch 模型，同时用于 `batch-fallback`。
- ASR 结果类型：`final`、`empty`、`failed`，带服务商、模型、采集路径和时间戳。
- 润写：DeepSeek，`openai-chat` 兼容协议，prompt 从 `prompts.ts`、`refinementPrompt.ts` 移植。
- 转写和润写都按协议抽象，以后加服务商只需加预设或新协议实现，不改状态机。
- 插入与插入校验，插入后恢复用户原来的剪贴板。

验收：按住 Fn 说话，松开后润写结果插入前台应用；断网或 ASR 失败时触发批量重试；状态机和超时有单元测试。

### M3 悬浮条（设计 2–3 天，实现 4–6 天）

- 先出设计稿：录音中、处理中、错误、完成几种状态。可参考旧版的 `docs/typeless-floating.md`、`recording-interactions.md` 了解交互需求。
- 实现：波形和音量效果（`ui` 的 canvas 或 shader），实时字幕预览，可选居中字幕，跟随光标所在屏幕，显示和隐藏动画。

验收：和设计稿一致；录音全程前台应用不失焦。

### M4 存储与设置（3–4 天）

- SQLite 建表，结构参考旧版的 `history_v2`、`dictionary`、`recording_event`，不需要兼容。
- 历史分层保存：原始 ASR、润写结果、最终插入的文本；按保留期清理。
- 设置模型和默认值，参考 `src/shared/settings.ts`；API 密钥存钥匙串。
- 开启“保存音频”时编码并保存（已实现：`internal/audio` 用 `go-opus/oggopus` 编码为 16 kHz 单声道 32 kbps VBR Ogg/Opus，`flow.Process` 在转写前落盘并回写 `audio_local_path`，启动时按 `audioRetentionDays` unlink 过期音频）。
- 词典与编辑学习（已实现：`internal/learning` 移植 `editLearning.ts` 的 `dictatedRegion`/`correctedWords` 与 jsdiff `diffWordsWithSpace`，以及 `dictionaryLearning.ts` 的输入追踪/词建议；`flow.Process` 在成功插入后触发学习；`internal/textutil` 提供 UTF-16 切片并修正插入校验的中文索引问题）。

验收：录音结果写入历史；重启后设置保留；过期历史按保留期删除。

> Opus 实现差异：旧版 `opusWorker.ts` 用 `opusscript`（libopus
> `Application.AUDIO`，SILK+hybrid+CELT）并手写 Ogg 页封装；Go 版用
> `github.com/tphakala/go-opus` 的 `oggopus` 容器（RFC 7845，granule/preSkip/
> end-trim 由库保证），但其 v1.3.0 编码器目前是 CELT-only。参数（16 kHz、
> 单声道、32000 bps、VBR、复杂度 9、20 ms 帧）保持一致，文件可正常解码。

### M5 Hub 主窗口（设计 3–5 天，实现 8–12 天）

先出整体设计稿，再按顺序实现：

1. 主题、标题栏、导航
   - 已搭骨架：`ui/hub/theme.go`（Typeless slate 色阶 + `#62bbf3` 主色，
     深色 `#242121`/浅色 `#FFFFFF`）、`ui/hub/hub.go`（侧边栏六个页面：
     首页统计/服务商/历史/词典/设置/关于，隐藏标题栏可拖拽，traffic light
     {26,24} 对齐原版 `hub.ts`；窗口尺寸按用户要求缩小为 900×620、
     最小 720×520）。
   - `main.go` 已接入：托盘点击 `Show`/`Focus`，关闭窗口改为 `Hide`
     （托盘常驻）；设置页读取真实 `settings.Store` 与原生权限状态，
     关于页提供“授权辅助功能”与“退出”。
   - 导航图标已接入：`ui/hub/reference-icons.json` 从原版 SayRel 的
     `shared/reference-icons.json` 逐字复制（该文件注明 paths/viewBox 来自
     Typeless 2.8.2 UI），`ui/hub/icons.go` 用 `go:embed` 解析为 `ui.SVG`。
     首页/历史/词典/设置用同名图标；“服务商”暂用 `sparkle`、“关于”暂用
     `help`（原版无对应图标，待设计定稿后替换）。
   - 设置页已可交互：外观（浅色/深色/跟随系统）+ 按住说话、实时转写、
     自动标点、词典学习、保存音频、开机启动六个开关，改动立即
     `settingsStore.Save` 并 `mygo.Theme.SetSource` 应用外观；启动时按
     `appearancePreference` 恢复。
   - 待后续：快捷键录制、麦克风选择与电平表、语言；服务商/历史/词典/
     首页统计的真实内容与交互。
2. 设置：快捷键录制、麦克风选择与电平表、权限状态、语言、外观
3. 服务商：DeepSeek 和阿里云 Qwen ASR 的密钥、模型和连通性测试
   - 已实现后端能力：`internal/providers/connect.go` 移植原版
     `testProvider`（润写发 “Reply with OK.”，转写发 200ms 静音，返回
     ok/message/latencyMs）与 `listProviderModels`（转写复用配置模型，
     openai-chat/responses 走 GET /models）；测试在 `connect_test.go`。
   - 待后续：服务商页 UI（密钥录入、模型选择、调用上面两个接口做连通性
     测试并展示结果）。
4. 历史：虚拟列表、搜索、详情、复制、删除
5. 词典
6. 首页和统计：使用统计、活动热力图（`ui/chart`）

验收：和设计稿一致；设置改动立即生效。

### M6 其余窗口（3–5 天）

- 引导：权限申请、快捷键说明、功能导览。
- 交互卡：回答展示（`ui/markdown`）、复制、关闭。
- 侧边栏。
- 桌面命令。

### M7 打包、更新与发布（2–3 天）

- Developer ID 签名、公证、dmg；配置自动更新和发布源。
- 崩溃日志，可选 Sentry。
- 在一台干净的 macOS 上测试首次安装：权限申请、首次录音、自动更新。

### M8 回归与切换（3–5 天）

- 把旧版 `verify:*` 脚本覆盖的行为（第一版范围内的部分）整理成清单，逐项在新版验证。
- 对比两个版本：Fn 松开到插入完成的延迟、内存、包体积、启动时间。
- 自己试用一周，再决定是否替换旧版。

## 8. 时间估计

按一个人全职算，合计约 8–11 周，比上一版多出的时间是设计稿。M1 的回调稳定性测试和悬浮条测试是检查点：不通过就先停下来重新评估，后面的里程碑不开工。

## 9. 测试策略

- `internal/` 的逻辑写 Go 单元测试：状态机、超时、协议解析、prompt 拼装、设置默认值。
- 服务商测试回放录好的 HTTP 和 WebSocket 响应，不调真实接口。
- `native/` 写调用测试，加载真实 dylib。
- UI 用 mygo 的 UI 测试能力（`docs/ui/testing.md`）。
- 原生能力和端到端流程按手工清单在真机验证。

## 10. 第一版不做的内容

- 除 DeepSeek 和阿里云 Qwen ASR 之外的服务商
- 导入旧版数据
- macOS 以外的平台
- 本地 Whisper 等本地模型
