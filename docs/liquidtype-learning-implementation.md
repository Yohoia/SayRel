# LiquidType 0.2.0 热词学习替换记录

日期：2026-11-10。用户先选择“像 LiquidType 一样自动加入，并提供撤销”，随后明确要求用完整链路替换旧逻辑。当前只有 LiquidType 路线：旧规则提词、候选确认/忽略和双开关已移除。Typeless 2.10.0 继续作为其他产品功能的基准；本功能为用户授权扩展，不是 Typeless 云端算法。

## 来源与实际实现

固定来源为官方 `LuliYanng/LiquidType` v0.2.0 提交 `f74e168dd05d411ccf09d9f8b1314e85c9135fb5`。本地副本：`reference/LiquidType/rea-LiquidType/source-v0.2.0/`。使用其实际源码，不用 0.3.5 的客户端骨架推测不可见云端实现。

| 来源 | 原版行为 | 当前实现 |
| --- | --- | --- |
| `Sources/LiquidType/HotwordLearner.swift:47–85,98–229` | 350ms 首读、最多五次定位、500ms 重试/轮询；光标离开与稳定文本、6/15 秒空闲、45 秒总限；新口述封存上一段 | `internal/learning/model_tracking.go`；Go 管理观察与异步任务 |
| 同文件 `:129–159,236–328,357–390` | 插入定位、24 UTF-16 锚点、最近锚点查找、dictatedSpan、kept、typedOver、标点与 Character 语义 | `native/swift/LearningHelper.swift` 直接复用纯函数，`native/learning.go` 提供同步 JSON 桥接；`internal/learning/passage.go` 和 `model_words.go` 调用 |
| 同文件 `:330–350,392–416` | 去空白后的 before/after，独立 prompt 与 15 秒请求；取最外层 JSON 数组，保留非空字符串；≤40 Character、原文不含、typedOver 校验 | `internal/providers/learn.go` 使用原 prompt 与解析规则；原生桥接执行字符过滤；不再增加中文扩词示例、五词上限或严格纯数组限制 |
| `Polisher.swift:185–258` | 复用润写模型，temperature 0.2、max_tokens 2048，OpenRouter/DashScope 关闭 thinking | 原有服务商传输保持；OpenAI-compatible 学习请求采用这些参数及对应域名选项，其他协议按其请求格式适配 |
| `Config.swift:166–219` | 自动添加、大小写去重、撤销拒绝最近 200、手动重加解除拒绝 | `internal/history/learning.go` 与 Manager，SQLite 持久化；保留手动词典 |
| `AppDelegate.swift:23–31,230–234`；`HUD.swift:237–265` | 忙时合并待通知，idle 显示；`min(6,4+0.4*(n-1))` 秒，hover 停留、移出 1.5 秒，撤销确认 1.6 秒 | `internal/app/learned_notice.go` 与 `ui/floating/learned_notice.go`；取消原独立五秒撤销令牌 |
| Typeless `analysis/beautified/renderer/static/js/DOsqn1Op.js:1301–1326` | 自动添加文案、词名截短、同行撤销、通知外观 | 沿用现有 Typeless 壳层颜色、字体和单词文案；按用户要求取消词名截短，扩展多个词与倒计时圆环；时间与忙闲逻辑按 LiquidType |
| LiquidType `Sources/LiquidType/LearnedNoticeView.swift:51–73,90–168` | 多词用间隔点展示、辅助说明；撤销圆环线性减少，hover 冻结，离开从当前进度继续 | `ui/floating/learned_notice.go` 在现有 Typeless 通知内实现；长词可换行，大批次内部滚动，保留“撤销”文字和批量撤销 |
| Typeless `analysis/deobfuscated/main.index.deobf.js:18670–18735` | `/user/traits` 返回 auto_add_dictionary，服务端算法不可见 | 不接该服务，不声称实现了同一算法 |

许可与版权见 [THIRD_PARTY_NOTICES.md](../THIRD_PARTY_NOTICES.md)，包内包含 `resources/licenses/LiquidType.txt`。没有接入 LiquidType 私有接口或 Jev。

## 使用与迁移

设置 → 词典只有“自动学习热词”一个开关，默认关闭。开启后，本次已插入口述和归属于它的改后片段交给当前润写模型，校验后的名称/术语自动入词典；通知中可撤销。所选本地模型走本地协议，所选远程模型发送至其服务商。没有可用模型或请求失败时反馈失败，不回退到旧规则。

保留 `dictionaryModelLearning` 配置键，已明确启用过模型分析的选择继续有效。旧 `dictionaryLearning=true` 被忽略并在下次保存时移除，不会自动变成模型启用。已有 SQLite 词条和手动增删改/CSV 保留。

已删除 `edit_learning.go` 及其旧规则测试，Manager 不再暴露建议列表、确认、忽略、按键稳定提词和旧候选过期 API；词典页不再显示候选区。原生诊断探针也已迁移到模型自动学习接口。

## 链路与一致性边界

1. 只在普通 final 口述发送原生插入且捕获原输入框时追踪。插入验证成功，或因缺选区/较长输入导致无法验证时，学习仍必须在后续五次 begin 中找到真实已插入口述才会开始。翻译、提问、历史重试和练习不学习。观察插入后的文本，建立锚点，再轮询归属片段；无原文定位则不学习。
2. 使用原版 dictatedSpan 排除口述两端续写，使用原版 kept 与长度增长保护。文本稳定后光标离开可提前结束，空闲及 45 秒上限作兜底。开始新录音封存旧片段，取消或关闭则丢弃。
3. 每个封存片段最多一个学习请求，期限 15 秒。移除了此前网络期间继续追踪、revision 重试最多三次的额外策略。关闭、停止或服务商/凭据变化仍阻止晚到结果保存。
4. 提词结果经过原版字符校验后按顺序自动保存 `source=auto`，不建立“错词→正确词”的强制替换规则。词典快照继续供后续 ASR 和润写使用。
5. 忙时排队，到 idle 才展示合并通知；hover 保持撤销可用。撤销删除当前批次仍属于自动学习且词面未变的词，持久记住拒绝。普通删除不拒绝，手动重加解除拒绝；不删除用户已改过的词。

以下是保留的实质差异，因此不能宣称整个 App 与 LiquidType 逐项完全一致：

- **原生读取（后续已对齐）**：新增独立 LearningInputHelper，持有原 AX 元素，先读取其最终修改，再按“文字稳定且切换焦点/前台应用”结束。允许无光标信息和 20,000 UTF-16；插入前捕获句柄、插入后定位原文，避免依赖严格插入快照。现有 InputHelper ABI 不变。仍未移植原版独立 AssistiveMode 浏览器 AX 树开启/恢复模块；拿不到初始 AX 元素时仍无法观察。
- **输入法/取消保护**：保留 HasMarkedText 和 secure-input 保护，组词时不分析，禁用时取消待处理任务。属性不受支持的编辑器仍可能暴露中间拼音；真实输入法需单独实测。
- **持久词库**：SQLite 没有 LiquidType 共享手动/自动词表的 80 词淘汰策略，避免自动删除已有词。拒绝上限 200；撤销增加 ID/词面/source 所有权校验。现有手动词典的 100 UTF-16 保存限制仍适用，极长组合字符词可能通过 40 Character 校验但保存失败并反馈。
- **服务商与应用范围**：保留全部已有协议，选用原服务商凭据和模型；其他协议请求参数并不等于原版仅支持的两种传输。保持现有 ASR 权重与 `preferred_spellings` 润写词表，不照搬原版 Qwen/Cartesia 权重预算。
- **通知外观**：外观跟随当前 Typeless 壳层，时长/hover/排队采用 LiquidType。按用户后续要求增加多词完整展示和撤销圆环，未引入另一套原版 HUD；超长词允许断行，大批次限制词区高度并内部滚动，是适配现有 750×500 通知窗口的本地策略。

## 中文与模型边界

纯函数不再用 Go rune/Myers 或不同 Unicode 分段器近似原算法。Swift 保留 CollectionDifference 对重复字的对齐、Character 长度与规范等价、NSString 锚点的实际匹配长度。

例如 `甲甲乙→甲乙乙` 的旧 Go 移植只保留前两个 UTF-16 单位，原版保留三个，已修正。`Café` 与 `Cafe\u0301` 等价，25 个组合音标字母按 25 Character 计算。完整原链路仍会裁掉纯中文段尾追加（如“今天去青煵→今天去青煵书店”）；未保留上一轮自加的中文扩词策略。`商店→青煵书店` 是否符合原 prompt 的同音/近音纠错目标由模型决定，不能保证会学习。

程序校验只证明编辑关联，不能证明名称语义或值得长期保存。未验证真实模型提词准确率。

## 本轮验证（续接会话）

- Swift 原文独立探针与修复前 Go 比较，在重复汉字上稳定失败；修复后 196 组 span 对照通过。正式回归覆盖五组歧义对齐、中文尾部裁剪、拉丁补词、规范等价、40 Character、emoji 锚点及 NSString 组合字符匹配。临时探针位于 `/private/tmp/sayrel-liquidtype-resume/`，不提交。
- 全仓库测试通过；为避免读取用户当前选文/输入，跳过 native 的 `TestSelectedText`、`TestCurrentInputState`、`TestFocusedAppInfo`、`TestFocusedElementInfo`、`TestFocusedVisibleText` 五个环境读取测试。没有把跳过项记成通过。`go vet ./...` 通过。
- 学习、历史、服务商、应用、流程、录音、设置与悬浮界面的竞态检查通过；Hub 全套竞态检查也通过（约 264 秒）。
- `python3 scripts/check_native_flow.py --dictionary-learning --build-only` 通过；运行该隔离 Cocoa 探针，真实 AX 插入 verified、合成模型自动入临时 SQLite、撤销拒绝、不可读非空输入保护与剪贴板恢复均通过。使用合成文本与合成模型，不是用户备忘录、真实语音/模型或真实中文组词验收。
- 新设置生成浅深色/宽窄四张测试截图，人工查看浅色窄版与深色宽版，文案及单开关可见，无重叠。还生成并人工检查空闲学习通知截图，同行撤销可见。图片位于 `/private/tmp/sayrel-liquidtype-resume/ui/`。首轮因截图目录不存在失败，创建目录后通过。
- `bash native/build.sh LearningHelper` 构建 universal arm64/x86_64；工具链给出 x86_64 compatibility archive 警告，链接完成，`lipo` 确认两个架构；本机只执行 arm64 验证。
- `GOCACHE=/private/tmp/mygo-sayrel-gocache go tool mygo build -sign 'SayRel Local Signing'` 与 `codesign --verify --deep --strict` 通过；正式包包含新 helper 与许可。
- 未更改正式用户开关、词典或凭据，未请求真实模型，未提交或推送。此前会话的实机与构建结果不自动沿用为本次验收。


## 后续决定：原输入框对齐、无限词库保留、热词应用先评估

用户明确要求第一处对齐，第二处保留现有策略，第三处先评估。已使用独立原生观察句柄替换前台快照读取，不再因为用户刚改字就切走而只使用切走前旧缓存；无 caret 使用字段尾部定位和六秒兜底，学习字段上限 20,000。句柄在失败插入、取消和观察结束时释放。没有改变用户原词库或热词权重。

第三处结论及官方文档证据见[热词应用评估](hotword-application-evaluation.md)。建议保留多服务商和润写参考，后续按模型做预算/优先级；不将所有词直接提升到 50。


本轮后续验证：

- `TestLastEditIsReadFromOriginalFieldAfterFocusSwitch` 在修复前失败，修复后通过；新增无光标六秒结束、15,000 字符读取、严格插入契约不放宽、原句柄读取及释放、无选区无法验证插入时仍由 begin 定位、插入失败丢弃句柄回归。
- 相关学习/插入/流程/应用竞态、全仓库测试（仍跳过五项当前用户输入读取测试）、vet、mygo 构建和严格签名校验通过。
- 更新隔离 Cocoa 探针，改字后立即聚焦同窗口另一个输入框，旧框最终修改仍被读取并学习；另一个无选区的原生控件 15,000 字符读取通过，释放后的句柄不可再读；自动入库、撤销拒绝、不可读保护及剪贴板恢复均通过。新增无光标探针的首次运行因初始窗口焦点未就绪失败，重跑通过，没有将失败记为通过。
- 测试数据/SQLite 均隔离，模型输出合成；不代表真实用户输入法、Chrome/Electron AX 树或真实模型精度验收。本轮没有重启正式用户进程，也没有更改正式设置、词库或权重。

## 后续界面：Typeless 通知内展示多个词与撤销倒计时

本次为现有通知增加功能，保持既有深色背景、边框、8px 圆角、14px 正文、12px 辅助文字与灰色撤销胶囊。单词沿用 Typeless 自动添加句式；多个词完整展示并用间隔点分隔，下方显示“已添加到您的词典”。长词换行，词区最高 220px，超出时内部滚动，右侧撤销按钮保持可用。未新建设计规范文件，规范依据仍是 Typeless 对应通知实现与现有 palette。

圆环从完整逐渐减少，与通知撤销窗口一致。显示时长仍为 4–6 秒；hover 冻结当前圆环，移出后从冻结进度用 1.5 秒走完；撤销成功显示 1.6 秒确认，失败保留按钮与重试提示。批量撤销和学习策略没有变化。

验证：`go test ./ui/floating ./internal/app -count=1` 通过。实际 UI 测试器覆盖单词、多词、中英文、340px 窄窗口、组合字符、40 词滚动、hover 冻结/恢复、批量撤销及失败重试。截图位于 `/private/tmp/sayrel-learned-multi/ui/`，人工检查多词半程、窄版长词、滚动底部和失败状态；这不是正式用户实机验收。尝试派发独立截图评审，但执行者因额度限制未能运行，本轮只有主执行者视觉自查。

相关两包 `go test -race`、`go vet`、`git diff --check` 通过；`go tool mygo build -sign 'SayRel Local Signing'` 及 `codesign --verify --deep --strict build/darwin-arm64/SayRel.app` 通过。正式包已更新，未重启用户正在测试的进程，新通知需退出重开后生效。
