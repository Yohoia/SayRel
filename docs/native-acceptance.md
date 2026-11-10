# 原生联调记录

## 2026-11-10：Kero 插入后出现核验弹窗

用户再次报告文字已在 Kero 输入框内，仍弹出“无法验证插入结果”。只读查询最近两条历史的时间及 insertion 状态字段（未输出正文/凭据），两次均为 `unknown/native/text-mismatch`，排除了这两次走 unreadable-input 或 target-changed 分支。后续只读 AX 探针返回焦点 AXUnknown，原输入框当前未暴露为可检查的文本控件；未在用户编辑器模拟粘贴，不能据此回推当时具体字符差异。

目前待区分：编辑器改变末尾空格/空格编码/换行；粘贴更新超过 400ms；前后正文其他变化。原始记录没有字符差异诊断，因此本轮不宣称确定了空格是原因，不改成无条件成功，也不增加重复粘贴。

增加无正文诊断：失败时记录 before/expected/actual UTF-16 长度、首个差异位置、读取次数，以及固定分类 `unchanged`、`added-trailing-space-removed`、`space-encoding`、`line-endings`、`outer-whitespace`、`other`。数据随原有 insertion metadata 保存，不新增目标文本、目标标识、录音或凭据。分类只是诊断，不放宽核验。等待用户再次复测后只读这些字段确认精确原因。

回归 `TestTextMismatchDiagnosticsDistinguishEditorChanges` 修复前四个分支均失败，补充后通过；同时断言只插入一次、未验证结果不报成功、诊断不含输入词。插入、历史、流程、应用四包 race 与 vet 通过。没有把合成测试当作 Kero 实机修复通过。

用户随后复测，诊断为 `difference=other`：before/expected/actual 分别为 1093/1113/1055 UTF-16，首差异位置 0，读取 10 次；已排除本次仅末尾空格或换行规范化导致的匹配失败，仍未锁定 Kero 读回内容变化的具体原因。该条记录已完成，但用户报告 Thinking 悬浮条偶发停留；未修改收尾代码，按用户要求重启后，用户确认悬浮条恢复正常消失，暂时观察。隔离 `check_answer_window.py` 四场景通过，不将其算作偶发收尾问题已修复。

## 2026-11-10：未说话时出现实时字幕

用户截图显示按 Fn 后、尚未说话时字幕出现“不是”。静态检查：`showStarting` 和 idle/取消会清空 Partial，Machine 和主线程分别检查 session，原生 audioStart 也清空 pending PCM。未读取用户当前输入、录音、历史或凭据，未请求真实模型，因此截图个案的精确来源仍待实机验证。

可重复缺口：`go test ./internal/recording -run '^TestSilentSessionDoesNotDisplayProviderWords$' -count=1 -v` 在修复前失败，未收到音频和收到全零 PCM 时，服务商合成 partial“不是”均被转发。测试直接调用实际 Machine partial 路径，无网络、无录音。

修复为 session 保存 `previewHasSound`，本轮 PCM 通过现有 `soundInWindow` 后才向字幕订阅者转发 partial。沿用 Typeless `analysis/beautified/renderer/static/mjs/BHIm7wKJ.mjs:3983–4033` 的声音检测，不改无声六秒提示、最终转写或字幕布局。新 session 自动重置门控；已检测声音后的停顿不阻止字幕修正。它只能过滤尚无音频/静音时的猜词，不能区分人声与环境声、提示音，也不能根除识别服务幻觉。

回归测试由失败转为通过，正常 partial、旧 session/停止后的 partial 保护通过。录音、应用、悬浮三包 race 与 vet 通过；全仓测试通过（仍跳过五个会读取用户实时输入的 native 测试）。未将合成验证记作用户截图场景实机通过。

正式 `mygo build -sign 'SayRel Local Signing'`、严格签名校验及 diff 检查通过；经 LaunchServices 重启正式应用，新进程 PID 39074。未使用真实录音或真实模型验收本次字幕问题。

日期：2026-11-05。按“真实听写 → 操作及异常 → 翻译与提问 → 数据功能 → 发布”的顺序推进；界面截图、模拟协议和真实设备分别记录，不相互替代。

| 项目 | 当前证据 | 结论 |
| --- | --- | --- |
| 录音权限 | 直接执行包内二进制时 TCC 把请求归属 Codex；经 LaunchServices 启动后用户确认可录音 | 启动方式已修正，使用 `sh scripts/launch_app.sh` |
| 真实口述 | 两条历史记录含 `asr.kind=final`、润色 `completed` | 已有真实转写及润色成功证据 |
| 真实提问 | 一条 `ask_anything` 记录含最终转写与润色完成 | 模型链路已有成功证据，回复窗口实机交互仍需验收 |
| 真实翻译 | 当前记录的 ASR 结果为空，未产生可核验插入结果 | 待用户在空白编辑器中配合一次有效语音测试 |
| 文字插入 | 独立原生编辑框中插入中文和表情符号，AX 返回 `verified`，逐字一致，剪贴板恢复 | 原生插入检查通过；此前两条真实口述仍为 `unknown/unreadable-input`，外部目标应用待验证 |
| 快捷键 | 从 SayRel 移植的 Swift 回放检查，62 个 Fn、组合键、捕获及 Globe 回声用例通过 | 原版处理函数回放通过；未向系统发送键盘事件，不代替实体键盘验收 |
| 取消、重试与模式切换 | 修复取消与倒计时竞争后，状态机、处理链路及原生绑定 race 检查通过 | 自动回归通过，见下方具体缺口与修复 |
| 原生窗口 | 无边框、关闭后隐藏、隐藏/可见窗口下退出检查通过 | 自动检查通过，全屏层级与真实焦点仍待验收 |
| 回调启停 | 三个隔离测试复现启动/停止持有回调锁，修复后含 race 检查连续三次通过 | Go 绑定已修复，不持有回调分发锁跨原生启停调用 |
| 使用指导 | M6 已开放三种练习，修复帮助入口的 overlay 层级；用户检查反馈无明显问题 | 界面与入口本轮验收通过，详见 [M6 记录](m6-onboarding.md) |
| Ask anything 选文处理 | 当前模型三种分流检查通过；独立原生窗口内中文/表情选区替换 `verified`、前后文一致、剪贴板恢复 | 本地适配与原生替换已接入；不同外部应用的真实录音仍待验收，见[对齐记录](ask-anything-alignment.md) |
| 外部应用回归准备 | 已生成非敏感测试语音和 TextEdit 测试文稿；临时签名程序确认原生层可用、辅助功能权限有效，但取样时系统前台仍为 Kero | 目标检查在模型请求及插入之前拦截；用户已选择跳过，本轮不计作跨应用验收通过，临时进程与私有凭据副本已清理 |
| 网页功能 | 当前模型 7 项分流/目标检查、搜索动作及失败反馈自动检查通过；后续 DeepSeek 公开查询联调与答案卡引用检查见下文 | 搜索结果页跳转、答案卡联网回答与来源引用已接入；不替代麦克风或外部应用验收，见[网页功能记录](web-actions.md) |

记录只核对状态、模式和长度，不保存用户语音、识别文本或凭据。

## 回调锁修复

原版 `sessionController.ts` 要求停止确认发生在尾部音频交付之后；`KeyboardHelper.swift` 的 `stopMonitor` 会同步发送最终取消按键。Go 绑定此前在原生启停期间持有 `audioMu` / `kbMu`，而对应回调分发也需要这些锁，形成互相等待。

现将设备生命周期的串行锁与回调分发锁分开；PCM 回调在原生停止完成前仍可交付，启动失败后清除回调。Swift 源码和录音协议未改动。`native/lifecycle_test.go` 用有时间上限的原生函数替身重现该等待关系，不申请权限、不打开麦克风、不发送按键。

```sh
GOCACHE=/private/tmp/mygo-sayrel-gocache go test -race ./native -run 'TestAudio(StartAllows|StopDrains)|TestKeyboardStopDrains|TestAsyncRequestStress' -count=3
GOCACHE=/private/tmp/mygo-sayrel-gocache go test ./internal/app ./internal/recording ./internal/flow -count=1
python3 scripts/check_quit.py --check-overlays
```

以上均已通过。真实长录音、设备切换、断网、耳机时序和录音中退出仍需设备验收。

## 核心链路检查（2026-11-05）

按计划第一步，先核对实际原生插入，再验证取消、失败重试和模式切换。新增两个可重复检查入口：

```sh
python3 scripts/check_native_flow.py
python3 scripts/check_native_hotkeys.py
GOCACHE=/private/tmp/mygo-sayrel-gocache go test -race ./... -count=1
```

`check_native_flow.py` 对照 SayRel 的 `scripts/diagnostics/audio/insertion-native.cjs`，用 Go overlay 构建独立临时窗口，调用现有 InputHelper 和插入服务。仅向自身已聚焦、可读的编辑框写入固定测试内容；核对中文、表情符号、AX 校验及剪贴板恢复。不录音、不读取钥匙串、不请求模型、不修改正式设置或历史。结束和超时均清理自己的临时进程。实测四项均通过。它不能证明外部应用焦点、全屏层级或实际翻译效果。

`check_native_hotkeys.py` 直接移植 SayRel 同名诊断脚本，仅调整 Swift 文件位置。调用原版 Swift 处理函数回放合成事件，不安装 event tap、不发送系统按键；62 项通过。

本轮发现并修复：

- **取消后仍插入**：模型返回后、AX 读取目标期间取消，原 Go 处理链未传递 `IsCancelled`，仍插入并写成完成。回归测试先复现失败，再按原版 `requireActive(session)` 和 `insertText(..., isCancelled)` 补上阶段检查与插入期间检查；取消返回 `context.Canceled`，不插入、不标记完成。
- **快速切换时倒计时竞争**：`runCountdown` 启动后无锁读取共享计时器，可能与取消/模式切换同时清空或替换。`go test -race ./internal/recording -run TestShortcutChordUpgradeKeepsAudioAndSwitchesMode -count=3` 复现竞争。现创建协程时在锁内传入本次会话的计时器，不再读取共享字段；原有取消、重试、倒计时和切换检查通过。

另尝试用系统生成的语音做真实厂商联调，临时签名副本在 `SecItemCopyMatching` 读取钥匙串处等待，尚未进入模型请求。已终止并移除该临时副本，未修改钥匙串授权、正式配置或历史；此尝试不计为模型验收通过，也未将这条未验证的自动化路径加入检查脚本。真实翻译仍通过正式应用配合确认。

## 当前人工配合点

在空白备忘录或文本编辑器内短按 `Fn+Shift`，说一句非敏感中文，再按同一快捷键结束，核对目标语言与光标处结果。测试期间保留用户对界面的控制，不由自动化同时操作窗口或重启应用。用户反馈后再继续定位未通过环节。

独立原生走查：`/root/native_translation_answer_ux`，通过实际界面完成入口及指导检查，未自行录音；结束时已恢复首页。此项不代表翻译录音和结果插入通过。


## 网页检索阶段（2026-11-06）

按用户选择继续跳过外部应用实机回归，推进答案卡联网功能。当前 DeepSeek Flash 已通过同厂商 Search API 的公开查询联调，引用卡片与配置页完成离屏 UI 交互和截图检查，详见[网页功能记录](web-actions.md)。这些证据不替代麦克风、外部应用焦点或文本插入验收。未改变正式设置中的网页检索开关。

## 2026-11-06：引导页授权刷新修复

复现：系统“设备控制和数据访问”中 SayRel Dev 已开启，但引导页仍有辅助功能“允许”按钮，且“继续”禁用。返回并点击应用窗口仍未恢复。

对照 Typeless `JIU9bOLS.mjs` 的 m1（每 1000 ms 检查权限）、主进程 `main.index.deobf.js:20479` 的授权变化监听，以及 SayRel onboarding 的 1 秒刷新和 `system.ts` 的键盘恢复逻辑，补充 `internal/app/permissions.go`：在主线程定期读取真实权限，发生变化时刷新界面；辅助功能从未授权变为已授权时重启键盘监听，撤销时停止。退出时停止轮询并丢弃已排队的刷新，避免退出后重启监听。

自动回归 `TestPermissionGrantUpdatesOnboardingWithoutFocus` 用真实引导视图验证无焦点事件时授权按钮消失、继续可用、监听恢复、撤销及退出时的排队回调；全量测试、应用包竞态检查和 go vet 通过。

同时确认 mygo dev 默认临时签名的指定要求仅包含当前二进制 cdhash；改用本机已有 `SayRel Local Signing` 后，指定要求稳定为应用 identifier 与证书指纹。后续开发启动命令使用 `go tool mygo dev -sign 'SayRel Local Signing'`。不更改系统信任策略，不自动把界面标为已授权。

实机复核：用户明确允许重新授予当前开发版辅助功能权限，并亲自完成触控 ID 验证后，通过系统设置添加当前 `.mygo/dev/darwin-arm64/SayRel Dev.app`，确认开关开启。引导页的辅助功能“允许”按钮已消失，随后实际窗口显示首页。本轮未重做外部应用插入或主动录音测试。

## 2026-11-06：答案卡后台显示与置顶

用户反馈 Fn+Space 返回答案后，有时需要点击 Dock 才能看见答案卡。对照 Typeless `analysis/deobfuscated/main.index.deobf.js:13898`，答案卡使用 `setAlwaysOnTop(true, "screen-saver", 1)`，并跨工作区、全屏显示；原有移植只使用 mygo 的 `AlwaysOnTop`，在 macOS 上实际为普通浮动层级 `3`。

`internal/app/answer_panel_darwin.go` 从 CoreGraphics 查询屏保层级并加一，与原版一致；每次展示前恢复该层级。显示先使用 mygo `ShowInactive`（macOS `orderFrontRegardless`）跨应用前置，再 `Focus` 使答案卡可交互，避免仅调用 `makeKeyAndOrderFront` 时后台面板仍被遮挡。保留已有跨工作区与全屏辅助面板配置。

回归命令：`python3 scripts/check_answer_window.py`。脚本通过 Go overlay 调用真实 `answerWindow.Show`，另起一个自有测试进程保持前台，依次检查后台返回、关闭后重开、浮层覆盖、应用隐藏后返回。检查原生 `occlusionState`，不只检查 `IsVisible`。所有进程、文件均为临时测试对象，不读取设置、凭据或用户文档，不调用录音、模型和插入服务。

对照命令：`python3 scripts/check_answer_window.py --baseline-ref 339197e`。旧版在浮层覆盖场景为 `visible=true, onScreen=false, level=3`；修复后为 `onScreen=true, level=1001`。独立前台测试还捕获过仅提高层级时应用隐藏后未显示，补充跨应用前置后通过。本轮没有重新执行真实 Fn+Space 录音，也没有实测多显示器或全屏 Space 切换。

## 2026-11-06：F06 无声音检测

从已清理的早期功能清单保留验收结论：用户已在正式版确认无声音停止与提示、计时起点、历史记录及提示外观通过。实现依据为 Typeless `BHIm7wKJ.mjs` 的 recording_active 检测与 `so()` 提示：进入 active 1 秒后检测 5 秒，无声音时停止麦克风，不继续转写；长按及未收到首帧音频按原版分支跳过。自动回归见 `internal/recording/nospeech_test.go`、`internal/flow/nospeech_history_test.go`。此结论不扩展为设备切换或全部录音场景通过。

## 2026-11-06：F07 选文与页面上下文

用户确认 Claude 已完成 F07 验收，本轮据此同步状态。实现包括提问模式选文补读、飞书选文字符处理、页面 URL、默认屏幕文字采集与内置采集黑名单，源码契约见 `reference/Typeless/analysis/deobfuscated/main.index.deobf.js` 的 `getSelectedText`、`audio_context`、内置 `Sp`，以及悬浮条初始化选文逻辑；当前行为见[逐模块复核](typeless-parity-review.md)。用户未转述逐项验收日志，因此不将此结论扩展为所有外部应用、浏览器与录音场景均通过。

同步文档前的独立检查：`go test ./...`、`go vet ./...`、`python3 scripts/check_context_flow.py --build-only` 通过；最后一项仅编译探针。本轮没有重复启动实机探针、录音或模型请求。

## 2026-11-06：F08 本地词典学习闭环

设置开关、词典候选确认/忽略和 5 秒撤销已接入。验证使用合成输入读取、键盘订阅替身和临时 SQLite，覆盖从编辑产生候选到界面确认、忽略、撤销；开关及确认词条重启保留，未确认候选与撤销状态不恢复。关闭学习、新录音、取消、禁用与练习范围清理，以及重复词、过期、词条编辑/删除、存储错误和历史并发删除均有回归。实现与原版依据见[词典学习](dictionary-learning.md)。

`go test ./...`、`go vet ./...`、`go test -race ./internal/learning ./internal/recording ./internal/flow ./internal/app`、`go test -race ./ui/hub -run TestDictionaryLearning -count=1` 通过。浅深色、窄窗口截图已检查。`go tool mygo build` 使用本机固定签名成功生成应用与 DMG，`codesign --verify --deep --strict build/darwin-arm64/SayRel.app` 通过；未启动构建应用、替换运行中实例或发布。真实外部应用编辑学习仍待实机验收。

## 2026-11-07：F08 空白备忘录快照修复

用户两次反馈苹果备忘录中将「商店」改为「星河书屋」后没有候选，并出现输入框不可读的结果卡。诊断仅记录状态和字数：焦点存在、ASR final、学习开启，但空白输入框的 AXValue=noValue 导致插入前快照缺失、插入 unknown，学习未启动。直接读取测试便笺确认 AXNumberOfCharacters=0、选区有效；未修改用户的测试正文。

对照 Typeless 原始 InputHelper 的 readNativeInputText，补齐确定为空的输入框快照：仅接受 noValue、零字符和 (0,0) 选区，其他不可读状态仍拒绝。Swift 变更已记入 CHANGES.md。

新增原生回归 `python3 scripts/check_native_flow.py --dictionary-learning`，以自建 Cocoa 编辑框模拟备忘录的空值契约，通过真实 AX、Swift helper、Go 插入服务和学习 Manager 验证；同一探针搭配修复前 helper 报 empty_native_input_snapshot_missing，修复后插入 verified、生成候选、剪贴板恢复及非空不可读保护通过。全量 Go 测试和 go vet 通过，已重新构建本地应用。随后用户明确确认「当前功能正常了测试通过了」，据此将苹果备忘录的 F08 实机验收记为通过；不扩展为全部外部应用和输入法已通过。用户另报词典 hover 文字偏移，作为独立界面问题处理，见词典学习记录。
