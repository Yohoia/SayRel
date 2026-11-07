# mygo-SayRel 开发计划

> 当前阶段以 [Typeless 逐模块复核](typeless-parity-review.md) 为产品实施依据。下文保留早期迁移和里程碑记录；旧 SayRel 的手动写作偏好与历史播放器已退出当前范围。首页布局、实时字幕、服务商功能和本地词典学习链路按用户要求保留。

> 2026-11-07 最新决定：保存并推送当前代码；本地词汇学习保留现状，自动学习的后续优化与 F09 表达学习待用户找到合适方案后再推进。F09 文档仅作暂存研究，下文较早的“实施顺序”“下一步”不作为当前排期。当前策略和源码证据见[自动学习核查](reference-auto-learning-research.md)。

- 日期：2026-11-06（原版功能逻辑对照与补缺；发布工作后置）
- 来源项目：`/Users/yohoia/Desktop/Yohoia/SayRel`（Electron + React + Swift helper）
- 目标：用 Go 和 mygo 原生 UI 重写 SayRel。原生能力层沿用现有 Swift helper（方案 A），Go 通过 purego 在运行时加载。
- 项目路径：`/Users/yohoia/mygo-SayRel`（勿放 `~/Desktop` 下构建，见下方构建环境注意）。
- 状态：M0–M2、M4 沿用此前完成记录；M3 已重新按 Typeless 核对并修正，M5 已接入首页、历史、词典、服务商和设置页面，继续做原版细节与实机验收。本次未重新验收 M0–M4 的真实录音链路；不能将渲染测试或协议回放视为真实厂商联调。
- 本轮交付与验收清单：[Typeless UI 对齐记录](typeless-ui-alignment.md)，包含服务商卡片规则、悬浮条参数、测试命令和未完成项。
- 退出：修复主窗口/隐藏答案卡拦截应用退出，接入单实例锁和原生键盘监控清理；`python3 scripts/check_quit.py` 检查真实进程退出、关闭窗口仍隐藏及清理回调，测试不加载 Swift helper。
- 翻译/回复窗口：已用 Typeless 原始组件渲染参照，修正语言菜单、SVG 图标、光效坐标、Markdown 排版和回复卡独立测高；浅深色与窄窗口截图经独立视觉复核，字体基线仍有轻微平台差异，详见对齐记录。
- 原生联调进展：[原生验收记录](native-acceptance.md)。独立原生编辑框的中文/表情插入、AX 校验与剪贴板恢复通过，62 项原版快捷键回放通过；修复取消后仍插入、快速模式切换的倒计时竞争。已有真实口述与提问模型链路记录；外部应用插入、有效语音翻译和设备异常仍待实机确认。

当前按用户要求先补齐功能逻辑，再考虑发布。2026-11-06 的[功能对照清单](functional-parity-audit.md)已记录原版证据、已修复项和待补顺序：润写失败恢复、插入反馈与手动词典会话装载已修复；无声音检测 F06 已实机通过，选文/页面上下文 F07 已由 Claude 完成验收并经用户确认。F08 本地词典学习闭环现已接入设置、候选确认/忽略和 5 秒撤销，自动检查通过；2026-11-07 修复空白备忘录快照后，用户已确认该应用内实机验收通过，详见[词典学习](dictionary-learning.md)。2026-11-07 用户补充 `reference/` 四款产品资料，F09 已恢复调研，完成[源码对照](f09-four-app-source-research.md)并完成[实施方案 v1.1](f09-implementation-spec.md)及[实施前核对](f09-implementation-readiness.md)，明确先接规则应用、再接共享采集与受控自动学习；尚未修改应用实现。运行保留清理、默认值、多语言及历史外部动作随后处理；实机验收仍单独记录，不把已有自动检查等同于实机通过。

## 1. 已确认的决定

| 事项 | 决定 |
| --- | --- |
| UI | mygo 原生 `package ui`，不用 WebView 和 React |
| 原生能力层 | 方案 A：复用 SayRel 的 4 个 Swift helper，新增 `AudioHelper` |
| FFI | purego，不用 cgo，构建保持 mygo 默认的 `CGO_ENABLED=0` |
| 设计 | 所有页面以 Typeless 原版为准，优先复用源码与素材；SayRel 只作移植参考，不重新设计（以 AGENTS.md 与用户最新要求为准） |
| 服务商 | 用户已扩大范围：加入 SayRel 全部 33 个预设（10 个转写、23 个润色），包含自定义及本地 Whisper |
| 服务商页面 | 左侧导航位于首页下方，作为独立页面，不放入设置弹窗；搬入 SayRel 的分组、卡片、表单和模型元素，外观使用 Typeless 控件 |
| 滚动条 | 全应用隐藏指示条与拖拽热区，保留滚轮、触控板、焦点与无障碍滚动；覆盖原版可见滚动条样式 |
| 不需要的模块 | 不实现账户、订阅、云同步；移除相关导航与推广 |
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
- 正式版实机验收用 `sh scripts/launch_app.sh`（经 macOS LaunchServices 打开 `.app`），不要从终端直接执行 `Contents/MacOS/SayRel`。2026-11-05 实测后者会把麦克风授权归属到启动它的 Codex；TCC 因 Codex 缺少音频 entitlement 拒绝请求，即使 SayRel 的签名、entitlement 和用途声明均有效，应用侧仍可能显示“尚未询问”却无法录音。使用已授权的系统应用入口启动后再验收，不重置或修改 TCC 数据库。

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

当前源码布局见[项目目录说明](project-structure.md)，完整文档入口见[文档索引](README.md)。

```text
mygo-SayRel/
├── main.go                  # 嵌入图标并调用 internal/app.Run
├── internal/
│   ├── app/                 # 应用实现、回归测试、嵌入提示音
│   ├── recording/           # 录音状态机
│   ├── flow/                # 转写、润写与结果处理流程
│   └── ...                  # 协议、存储、上下文与检索
├── ui/                      # hub、floating、brand，含原版界面素材
├── native/                  # Go 桥接、Swift 源码与构建脚本
├── resources/               # 图标与生成的 dylib
├── assets/readme/           # README 展示素材
├── scripts/                 # 检查工具与 fixtures 源码模板
├── docs/                    # 计划、对照与验收记录
└── mygo.json / go.mod / go.sum / sayrel.entitlements
```

`internal/app/` 组合界面与原生能力，其余业务包通过接口注入依赖，业务测试可独立执行。`build/`、`.build/`、`.oil-ui/` 和 `Typeless/` 分别保存构建产物、缓存、本地验收资料和原版参考，均忽略提交；具体保留规则见目录说明。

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

以下保留 M2 初期以 Qwen 和 DeepSeek 打通主链路的记录。当前服务商范围已扩展到 M5 所列全部预设与协议；本轮录音手势、超时及模式切换以 M3 和 [UI 对齐记录](typeless-ui-alignment.md) 为准。

- 状态机：严格复刻原版 `src/main/services/recordingMachine.ts` 的 6 个阶段 `idle / long_pressing / starting / recording / finishing / error`，带 session ID，旧会话的事件一律丢弃。转写→润写→插入是 `process()` 内部流程，不是阶段。
- 实时 ASR：阿里云 Qwen realtime 模型。保留旧版的约束：排队音频上限 15 秒、连接确认超时 15 秒、结束超时 45 秒、失败后用缓存的完整音频走同一服务商批量重试（`batch-fallback`）。
- 批量 ASR：阿里云 Qwen batch 模型，同时用于 `batch-fallback`。
- ASR 结果类型：`final`、`empty`、`failed`，带服务商、模型、采集路径和时间戳。
- 润写：DeepSeek，`openai-chat` 兼容协议，prompt 从 `prompts.ts`、`refinementPrompt.ts` 移植。
- 转写和润写都按协议抽象，以后加服务商只需加预设或新协议实现，不改状态机。
- 插入与插入校验，插入后恢复用户原来的剪贴板。

验收：按住 Fn 说话，松开后润写结果插入前台应用；断网或 ASR 失败时触发批量重试；状态机和超时有单元测试。

### M3 悬浮条（已按 Typeless 重新对齐，原生实机待验收）

来源：`BHIm7wKJ.mjs`（状态、几何、动画、9 分钟录音上限）、`DOsqn1Op.js`（快捷键卡、模式提示、语言菜单、声音/静音）、`BKM3Eizp.js`（答案卡）。

- 口述 70×34、免提 116×34、启动 54×12；两种处理中均按 Ra 的最终覆盖值 92×34，进度 1/2/3/4/5/10 秒到 80/90/95/97/98/99%，完成保持 100% 350ms。胶囊颜色、边框和 200ms 曲线沿用原版。
- 长按 600ms 取消并显示三组快捷键表；移除 SayRel 额外的实时文字条；翻译/提问展示原版模式提示及蓝/绿音量光效。菜单支持悬停、选择/保存目标、添加语言入口。
- 录音最长 9 分钟，最后 60 秒倒计时；超时经原生停止与 drain 确认后处理结果，不丢弃 completion。取消/新录音后丢弃旧处理结果，停止波形/进度定时器。
- 错误提示持续到关闭/重试；配置错误直达对应服务商标签，麦克风错误打开设备设置。窗口跟随指针屏幕、区域外点击穿透，空闲 250ms 后缩至 1×1。
- 交互声音直接复用原版 WAV、音量 0.4；录音开始 500ms 后按偏好静音，只恢复本次操作施加的静音。设备重连及耳机特定的声音延迟仍需实机核对。
- 提问通过模型处理并打开答案卡，翻译按已选目标处理后插入。提问 prompt 与选文共用两行折叠区，支持展开、复制及长答案滚动；新会话使用保存配置快照，录音期间切换翻译目标更新该会话快照。

验证：状态截图、菜单/答案卡点击、超时结果接收、配置隔离、模拟翻译/提问接口、声音与静音时序测试通过。独立视觉复核与无窗口交互复核通过；原生电脑控制连接超时，未宣称实机录音验收通过。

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

### M5 Hub 主窗口（已接入，待完整实机验收）

样式以本仓库 Typeless 2.10.0 原始资源和格式化源码为基准，不另做视觉设计。仅服务商页面的信息组织沿用 SayRel，视觉仍服从 Typeless。

1. **窗口与首页**：1080×750 默认窗口、侧栏、设置弹窗、字体和主题 token 对照原版；修正首页背景覆盖文字、案例卡片横排及键帽边框。保留原版九张案例卡片、三组快捷键；版本号与检查更新按用户要求移至左侧导航栏底部。统计无数据时显示原版 `--`。移除账户、订阅、推荐奖励等推广入口。
2. **历史**：接入现有 SQLite；保留时长、隐私面板、模式筛选、日期分组、分页加载、复制、单条/全部删除确认与失败反馈。隐私文案说明本地存储及发送到自选转写服务商，避免将 Typeless 的托管服务承诺套用到第三方接口。
3. **词典**：接入现有 SQLite；三列词汇网格、来源筛选、搜索、选择/批量删除、新增/编辑及保存失败保留输入。CSV 解析按 Typeless 的单列、5 MB、3000 词、100 UTF-16 单位上限处理，支持预览、去重和写入现有词典。
4. **设置**：恢复快捷键、语言、音频、常规四组排版，移除额外的 SayRel 设置分组；口述、翻译、提问均可录制快捷键。界面语言改为原版的就地搜索下拉，外观及变体选项使用下拉；翻译目标、语言变体、麦克风保留原版设置弹窗。翻译列表直接复制原版 109 项，支持搜索、最多三项、增删和拖拽排序。已修复语言声明缺失导致中文被框架匹配回英文的问题，并加载框架简体中文资源；回归测试覆盖中英文往返切换。配置保存失败会回滚显示并保留错误。快捷键注册、模式组合升级、按住/切换手势及新会话配置刷新已接入。Dock 显示与开机启动调用已有平台 API。
5. **服务商**：移到首页下方的独立导航页面，设置弹窗不再列出服务商；错误配置入口仍可直达对应服务标签。33 个预设名称、端点、模型、顺序和 Logo 从 SayRel 复制；页面按服务分组；默认两列、窄窗口一列，卡片固定 96px 高，名称及模型信息单行省略、悬停查看全文；支持自定义协议、凭据显示切换、火山鉴权、Azure API 版本、DeepSeek 思考模式、本地 Whisper 路径、模型获取/增删/选择、测试、保存及删除确认。关闭未保存草稿会确认；过期异步结果会丢弃；停用配置不会误清除其他服务商的默认模型。
6. **协议**：转写覆盖 `qwen-asr`、`openai-transcription`、`audio-chat`、`stepfun-asr`、`mimo-asr`、`soniox`、`elevenlabs`、`openai-realtime`、`volcengine-asr`、`local-whisper`；润色覆盖 `openai-chat`、`openai-responses`、`anthropic`、`gemini`、`ollama`、`azure-openai`。按 SayRel 请求结构、头部、结束条件和错误分支移植，新增 HTTP/SSE 与实时消息/二进制协议回放。
7. **凭据**：按用户后续选择改为本地 SQLite 密文及独立随机密钥文件，JSON 不含明文密钥；旧钥匙串仅一次性迁移、保留备份，重启不重复授权。迁移失败不会被无关设置覆盖，详见[本地凭据存储](credentials.md)。
8. **其他页面**：关于、帮助按原版设置行排版；个性化仅呈现无数据状态，不伪造统计。功能导览选择页复用原版三张背景，M6 已开放三种互动练习的开始按钮。

本轮验证覆盖：主页布局/动作、浅色/深色、750×520 小窗口、配置弹窗和设置底部滚动、词典 SQLite 保存后读回与失败保留输入、CSV 解析与写入、服务商保存/重新打开/失败/默认模型保护、凭据保留/删除、新会话配置隔离、快捷键模式切换，以及各协议本地模拟响应。开发进程 `go tool mygo dev` 已重新构建运行。原生电脑控制工具连接持续超时，实机交互验收未完成。

剩余工作：

- 首页老用户统计/热力图已接入全部本地历史，含过滤、字词统计、连续天数、刷新与异常重试，见[统计口径与验证](home-statistics.md)。个性化统计后端仍未接入，不编造百分比。
- 历史音频播放/下载/重试、当前设置重新润写与详情已接入，通过模拟接口、真实音频编解码、macOS 输出和 UI 操作检查；真实厂商重试及不同设备仍需正式应用验收。详见[历史音频记录](history-audio.md)。问答结果卡已接入显示与历史查看。
- 首次设置与互动练习已接入，中英文和翻译目标目录已具备；更多界面语言翻译、真实权限及练习录音仍待验收。
- 音频偏好的运行时接线与模拟时序验证已完成，原生权限/设备异常、耳机时序仍需实机验收。
- 使用用户自己的模型、凭据及本地 whisper-cli 做真实录音和接口联调。

验收以原版截图、操作结果和实机链路分别记录；不因界面能渲染而将未接入能力视作完成。

### M6 其余窗口（部分已接入）

- 已接入：答案交互卡（`ui/markdown`）、提问与选文两行折叠、展开/收起、复制、关闭及长内容滚动；即时结果和历史查看共用卡片组件。
- 已接入：Hub 侧栏、长按快捷键说明卡和功能导览选择页。
- 已接入：首次权限、麦克风预览、快捷键试按及完成设置，保存进度与完成状态；口述、翻译、提问互动练习接入真实处理链路，结果留在练习页，不写历史或保存音频。单元、协议、UI 与原生退出检查通过，真实权限/练习录音尚待验收，详见 [M6 记录](m6-onboarding.md)。
- 已接入：Ask anything 的 `reply`／`replace` 本地适配、可编辑选文原位改写与起草、只读内容答案卡。经用户允许补写模型路由 prompt，当前模型分流与独立原生替换检查通过，见[选文处理对齐](ask-anything-alignment.md)。`external` 网页跳转与四站点搜索结果页已接入，见[网页功能记录](web-actions.md)；答案卡联网回答和原版 `web_metadata` 引用已接入，DeepSeek Search 复用当前润写凭据，默认关闭；公开查询真实联调通过，Firecrawl 仅完成协议模拟检查。
- 范围澄清：SayRel 的独立“桌面命令”属于扩展，未在 Typeless 2.10.0 找到对应独立模式，不作为 M6 必做项；后续是否移植另行决定。

### M7 打包、更新与发布（功能补齐后再启动）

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

- 账户、订阅、云同步
- 导入旧版数据
- macOS 以外的平台
