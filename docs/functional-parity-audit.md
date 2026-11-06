# 功能逻辑对照与补齐清单

日期：2026-11-06。按用户要求，发布工作后置，先对照原版查漏补缺。

## 范围与判定

本轮对照录音状态机、实时/批量转写、润写、翻译、Ask anything、网页动作与引用、插入、历史、词典学习、个性化、设置和首次引导。基准是仓库里的 Typeless 2.10.0 原始格式化源码；云端实现不可读时，再读 `/Users/yohoia/Desktop/Yohoia/SayRel` 的对应源码。分析报告只作索引，结论回查代码。

“已接入”表示存在运行链路，不表示所有厂商、所有应用和真实设备都已验收。本轮是代码对照与自动检查，没有恢复用户此前明确跳过的外部应用实机回归。未调用付费搜索或润写服务；本轮新增验证均用本地协议替身与临时 SQLite。

账户、订阅、支付、云同步、旧版数据导入和非 macOS 平台仍按已确认范围排除。用户指定的四项托盘菜单、无帮助按钮、本地服务商页、隐藏滚动条等差异不算复刻遗漏。独立桌面命令没有 Typeless 对应独立模式，不列为必补功能。

## 本轮已补齐

| ID | 问题与影响 | 原版证据 | 修复与验证 |
| --- | --- | --- | --- |
| F01 | 新录音处理失败/取消后，历史仍显示 processing。原实现只给 historyRetry 补写终态。 | SayRel `recordingMachine.ts` 的 `fail()` / `cancel()` 对已写历史记录分别落 failed / cancelled；Typeless 同样区分完成、错误和取消。 | `internal/flow/flow.go` 记录 processing 是否已成功写入，异常退出更新终态。真实 Store 使用 UpdateExisting，删除中的记录不会重建；关闭历史时不新建记录。`TestNewSessionFailureFinalizesHistory` 修复前复现三种 processing 残留，修复后 ASR 失败、问答失败、取消、删除和关闭历史五项通过。 |
| F02 | 即时答案有原选文，但历史再打开时丢失。 | Typeless `DgIickWL.mjs` 的历史查看回调读取 `mode_meta.selected_text` 并传给结果卡。 | `history.Meta` 保存原版 `selected_text` 字段，Ask anything 完成时写入，历史结果卡读回。旧记录缺字段仍可读；安全输入不保存选文。问答流程及历史卡测试覆盖选文和 Unicode。 |
| F03 | 旧实时会话关闭后仍可能排出缓冲 partial，覆盖新会话字幕；停录后的 partial 也未过滤。 | SayRel `recordingMachine.ts:154–158` 在广播前检查 active(session) 和 session.stopped。 | `Machine.emitPartial` 校验会话、停止与取消状态；主界面在 UI 队列实际执行时再次校验 sessionId 和录音阶段。`TestLatePartialsCannotReachAnotherOrStoppedSession` 修复前失败，修复后与已有字幕路由测试通过。 |

对应代码：[处理流程](../internal/flow/flow.go)、[录音状态机](../internal/recording/recording.go)、[历史结果卡](../ui/hub/history_page.go)、[新增历史失败回归](../internal/flow/failure_history_test.go)。

## 确认需要继续补齐的功能

P1 优先补使用闭环；P2 在其后处理完整性与长期运行。

| ID / 优先级 | 功能 | 当前缺口与复现条件 | 原版对照与下一步 |
| --- | --- | --- | --- |
| F04 / P1 / 已修复 | 润写失败恢复 | 原问题：fallback 被按普通成功结束，没有即时仅润写重试。 | 2026-11-06：保留原转写、ASR、时长和原会话保留策略，显示 refinement 提示；重试使用当前润写模型/偏好与当前隐私开关，无需历史、麦克风或再次 ASR，结果只进卡片。连续失败继续可重试，取消/新录音/禁用/进入导览清除旧请求。 |
| F05 / P1 / 已修复 | 插入失败及不确定结果反馈 | 原问题：插入详情未交给卡片，clipboard/unverified 无反馈，目标变化被误描述成密码/IME。 | 2026-11-06：Outcome 贯通即时结果与历史，剪贴板/未验证结果进入现有卡片并展示原因；复制只含正文。目标变化、只读/不可读、密码/IME 分别提示。原生 dispatch 异常直接报告 unknown/native-dispatch-error，禁止第二次粘贴和成功误报。 |
| F06 / P1 / 已补齐 | 开录后无声音检测 | 原问题：没有原版音量检测 actor，静音录音会一直持续，结束后只能依赖 ASR 返回空结果。 | 2026-11-06：按 Typeless `BHIm7wKJ.mjs` 移植。计时：进入 recording_active 1s 后检测 5s；轻按在松开快捷键时进入，初始化期间已松开或免提开始在开始时进入（与麦克风启动无关），超过 600ms 未松开转长按，不检测；SayRel 的按住风格开始后即进入 pushToTalk。采样：检测开始时才“接入分析器”，只看此后的音频；每 100ms 读最近 2048 个样本，按 getByteTimeDomainData 的 \|b−128\|≥1 判定；1s 时尚未收到首帧音频则跳过本次检测（原版 mediaStream 不存在，错误被忽略）。模式组合切换不重新计时；完成、取消、长按、新会话取消检测。无声音时停止麦克风、不转写、不保留悬浮条重试；历史记为 failed（原版 error）并按“保存历史/保存音频”开关保存录音，练习不记录。提示按原版 so()：错误图标、文案、5s 自动关闭、单个灰色胶囊按钮“打开系统设置”（打开本地设置弹窗）。回归测试见 `internal/recording/nospeech_test.go`、`internal/flow/nospeech_history_test.go`。2026-11-06 用户已在正式版实机验收通过（无声音停止与提示、计时起点、历史记录、各类提示外观）。 |
| F07 / P1 | 选文与页面上下文 | BeginSessionContext 没有在 AX 选文缺失时调用已有 ReadSelectedText 后备；Lark 特殊字符归一化也未移植。FocusedApp 结构和 referenceContext 丢弃页面 URL。SendScreenContext 默认 false 且没有设置入口，当前“询问页面内容”无法依赖完整可见页面文本。 | Typeless `BHIm7wKJ.mjs` 的 vo/选文准备、主进程 collectFullContext/getSelectedText/Vo 明确提供 Lark 处理、带限制的选文及页面/光标上下文。按应用限制和剪贴板恢复补后备，保留现有安全输入与用户隐私开关，不直接打开屏幕采集。 |
| F08 / P1 | 词典学习闭环 | correction diff、短期追踪、候选词、接受和撤销 API 都有；main 创建 Manager 后未保留给 UI 的访问入口，没接 OnChanged、ListSuggestions、AcceptSuggestion、UndoLearnedWord。DictionaryLearning 默认关闭，现有设置/词典页面也没有启用入口。因此不能称为用户可用的自动学习。 | SayRel `dictionaryLearning.ts` 提供本地候选确认路径；Typeless `/user/traits` 返回 auto_add_dictionary。先沿用可读的本地确认、入库和撤销，覆盖重启、过期、重复、删除与取消。不要把“有算法包”算作功能完成。 |
| F09 / P2 | 个性化写作与统计 | `personalSection` 固定显示 -- 和“数据不足”；无画像持久化、启停、风格学习应用和分类统计。首页字数/热力图已经有数据，不能替代这里的能力。 | Typeless 有 `/user/traits` 的编辑反馈和 `/user/personal_stats` 展示，核心分类/权重/学习算法在云端。能直接移植采集条件、字段和 UI 协议；本地学习算法需先明确适配方案，不能凭空定义“个性化百分比”。 |
| F10 / P2 | 持续运行的保留与磁盘清理 | 当前只在启动或修改历史保留设置时清理历史，录音清理只在启动时执行；没有运行中的周期清理，也没有原版录音目录容量水位。长期开着应用可能超过所选保留期或持续占盘。 | Typeless `main.index.deobf.js` 的 sm/ac/rc 注册定时任务，录音超过 3 GiB 清至 2 GiB。原版 cron 原串是 `0 * * * * *` 和 `0 0 * * * *`；报告中的小时/每日解释不能直接照抄。移植时同时保护活动记录、删除文件与 DB 一致性。 |
| F11 / P2 | 新安装默认值与翻译前置条件 | 当前沿用 SayRel：LaunchAtLogin=false、AutoDetectLanguage=true、翻译目标默认 en。Typeless 分别是 true、false、空目标列表，未设目标进入翻译时提示设置。新安装行为与原版不一致。 | Typeless app-settings schema 及 translation 初始化守卫。逐项核对默认、首次设置和迁移，保留已有用户明确选择，避免只改 Defaults 导致 NormalizeTranslationTargets 又补回 en。 |
| F12 / P2 | 界面语言 | UI 目前只声明并提供 English/简体中文；Typeless 有 58 套语言资源。翻译目标的 109 项目录是另一功能，不能算界面多语言已完成。 | Typeless i18n 目录和语言菜单。直接复用资源并映射既有页面文案，同时处理框架语言匹配和新增本地适配文案，不能只增加菜单项。 |
| F13 / P2 | 历史中的外部网页动作 | 新结果按 external 打开浏览器已接入，但历史“查看答案”无条件显示卡片，没有沿保存的 external_action 重放显式网页动作。 | Typeless `DgIickWL.mjs` 历史查看回调：open_url 先走 page:open-url，再返回；其他结果显示卡片。只能由用户明确点击触发，不能让历史重试自动跳转，沿用当前 HTTP/HTTPS 校验。 |

## 已接入、但不能据此宣布完全验收

| 模块 | 已有链路 | 尚需确认的边界 |
| --- | --- | --- |
| 录音与快捷键 | 三模式、多绑定、长按提示、模式组合切换、停止排水、取消、9 分钟倒计时、重试 | 上述 F03/F06/F04；设备异常、休眠与真实长录音未验收。 |
| 转写与润写 | 多服务商实时/批量协议、词典提示、语言变体、润写级别/风格、实时失败后批量回退 | 每家真实接口与长录音未全部验收。实时传输 360s watchdog 与 9 分钟录音上限的组合需要长录音检查；它有批量回退，不能直接称为录音截断。 |
| 翻译 | 目标列表、最多三项、增删/排序、目标选择、模型调用和结果交付 | 默认目标差异 F11；有效语音翻译和目标应用插入仍需实机。 |
| Ask anything | reply/replace/external、目标快照校验、只读卡片、原位替换、练习隔离 | 上下文 F07；历史 F02 已补，F13 未补。 |
| 联网回答 | DeepSeek Search 复用凭据、Firecrawl 可选、正文过滤、来源编号校验、引用展示/历史保存 | DeepSeek 的 128 字符查询限制是当前适配边界；尚无长问题查询压缩。复杂 HTML/公式/脚注的引用另起一行，不完全等同原版内联布局。 |
| 插入 | 中文/表情 UTF-16、AX 结果核对、IME/密码拦截、剪贴板恢复、目标变化保护 | 反馈 F05；不同外部应用的焦点/权限/输入控件回归仍未完成。 |
| 历史与词典 | SQLite、原文/润写/插入层次、播放/下载/重试/重润写、分页、增删改/导入 | F01/F02 已补；保留周期 F10、学习 F08 未补。 |
| 引导与窗口 | 权限/麦克风/快捷键/完成设置、三种实际练习、独立结果卡、跨屏定位 | 真实权限首次授予、练习录音、全屏/多屏实机操作仍未重新验收。 |

## 不能直接认定为遗漏的事项

- **粘贴上一条转写**：原版有 pasteLastTranscript 默认配置，但主进程 reloadKeyboardShortcuts 明确排除该键；全量格式化产物目前没有找到可确认的执行消费者。记录为待核实，不先添加新功能。之前仅依据配置表判断“原版已完整支持”的口头结论应撤回。
- **空字符串删除选文**：分析报告称可能用于删除，但原始 `Qo` 明确在 refinedText.trim() 为空时 return。当前不执行空结果替换与可见原版一致，不按删除功能缺失处理。
- **原版云端模型和全部检索服务**：客户端只暴露 voice_flow 和 Google grounding 引用线索；不能由 URL 或响应字段确定全部云端算法。DeepSeek/Firecrawl 明确属于已记录的本地适配。
- **未实机验收**：单独记录，不与没有代码的功能混为一类，也不因为用户此前跳过而反复要求其配合。

## 接下来执行顺序

1. 先修现有问题：F04/F05 已完成；额外修复连续失败重试丢录音、进入导览后仍可消费旧外部录音、手动词典未装入会话和 native dispatch 异常可能误判成功。先完成本阶段回归，再进入新增功能。
2. F07：补选文后备和上下文获取（F06 已完成）。
3. F08 → F09：完成词典学习闭环，再处理个性化本地方案。
4. F10–F13：补持续清理、默认值、多语言及历史网页动作。
5. 功能缺口闭环后安排实机验收；M7 发布准备继续后置。

## 本轮验证

- 修复前复现：新会话失败/取消历史残留 processing、旧会话 partial 进入新会话。
- 修复后：上述回归，问答历史原选文/引用读回、现有历史重试和实时字幕测试通过；相关包竞态检查通过。
- 全量 Go 测试通过。没有做发布构建、推送或外部应用实机操作。


## 先修复问题阶段（2026-11-06）

用户将顺序明确为“先修复问题，再补齐功能”，本阶段没有新增 F06–F13 的功能入口。

- **润写失败恢复**：对照 SayRel `recordingMachine.ts` 的 complete/refinementRetry/retry 分支。原文独立保留于内存，关闭历史也可重试；重试使用原始转写和 ASR 身份、当前润写服务与写作偏好，沿当前隐私开关清理上下文，且不再插入。失败重试不会覆盖原来已完成的原转写历史。沿现有 UpdateExisting 保护已删除记录，不重新建行。
- **普通处理重试**：之前重试刚开始就清掉 retryInput，第二次失败后丢失继续重试能力；现在持续保留 PCM，直到成功、取消或新会话。普通重试保留原服务配置，只更新隐私开关；仅润写重试才应用当前润写配置，与可读原版一致。打开导览或禁用录音时清理旧外部请求，避免练习范围串入正式插入。
- **插入异常与反馈**：对照 SayRel insertion.ts 的 dispatch catch：panic 后立刻返回 unknown/native-dispatch-error。修复前测试可在 dispatch panic 后观察到 verification=verified 的误报，修复后不会回退为第二次粘贴。剪贴板、未验证和被拦截的结果通过卡片明确反馈，历史详情也展示插入/润写状态。warning 的 13px/20px、12px/16px 内边距沿用 SayRel secondary.css；浅深色截图检查通过，复制内容不含 warning。
- **手动词典实际生效**：新增复现确认 Session.Dictionary 从未初始化。对照 SayRel newSession 中 listDictionary().map(entry => entry.word)，新会话现在从现有 Store 冻结词条并复制，传给现有 ASR 热词/提示和润写 preferred_spellings 分支。录音途中编辑词典只影响下一会话；关闭历史不影响词典。读取词典失败时在开启麦克风前报错，不静默丢弃词条。ASR 厂商是否使用词典取决于原版协议能力，未向不支持的 Qwen 批量路径自创词典参数。

回归证据：`TestRefinementFallbackRetainsTranscriptAndRetriesWithoutAudio`、`TestRefinementRetryUsesOriginalTextCurrentModelAndNoSecondInsertion`、`TestRepeatedAudioRetryKeepsRetainedRecording`、`TestOpeningGuideDiscardsRetainedExternalAudioRetry`、`TestDispatchPanicIsReportedWithoutAnotherPaste`、`TestManualDictionaryIsFrozenAndSentToASRAndWriting` 均先观察到原问题，再验证修复。补充检查取消、隐私、词典读取错误、关闭历史、原选文与历史状态、卡片提示和复制。

全量 Go 测试与本阶段相关包竞态检查通过。本阶段未打包或发布，也没有恢复外部应用实机操作；后续目录迁移与回归记录见[项目目录说明](project-structure.md)。无声音检测、上下文扩展、候选词确认/撤销、个性化等缺失功能仍属下一阶段，不将本阶段的问题修复记成这些功能已完成。
