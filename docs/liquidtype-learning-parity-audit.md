# LiquidType 0.2.0 热词学习逐项核对

日期：2026-11-10。本文记录**本轮删除旧学习模式前的实现审计截点**，不是清理完成后的最新状态说明。用户随后明确要求以 LiquidType 0.2.0 的完整学习链路替换旧模式；清理及最终验证由[实施记录](liquidtype-learning-implementation.md)说明。

原版固定为官方 `LuliYanng/LiquidType` 提交 `f74e168dd05d411ccf09d9f8b1314e85c9135fb5`，对应 v0.2.0；核查本地 `reference/LiquidType/rea-LiquidType/source-v0.2.0/` 的实际 Swift 源码。没有用 0.3.5 声明骨架或云端协议推测 0.2.0 算法，也没有请求模型或访问真实用户数据。

为防止主代理重构时审计对象变化，先将清理前 Go 文件复制到 `/private/tmp/sayrel-parity-audit-t75kodb6/`。下文标记“清理前”的 Go 行号指这份快照；产品源码重构后行号和文件可变化。临时快照与探针不提交。

关键快照 SHA-256：`learning.go` 为 `7fec23ad775178f3de637fb5231e73a514b28dead187f35b3ec86c26931dfc37`；`model_tracking.go` 为 `9d8068e6999efcfa68746bf7b28776717d0e9461cb3becb0324c58e555acc326`；`model_words.go` 为 `df76c321de423fb3182c24263cb6ac9fb658b8035bed3f029a87b5524182d754`；`edit_learning.go` 为 `b3322c59834b398e5d581415cca07d6e6237eb1d0f3736b02bbc327df80b7981`。

## 1. 两个问题的直接结论

1. **可以移除旧学习策略。** 清理前 `learning.go:178–188` 在模型模式启用时 `trackModel(...); return`，否则才走旧规则追踪，因此双模式是互斥分支，不是并行运行；没有证据说明同次口述同时被两套策略入库。但双设置、两种入库语义及两套生命周期增加维护成本。
2. **清理前实现不能称为“完全按照 LiquidType 0.2.0”。** 它采用相同主路线：观察编辑、独立模型提目标词、typedOver 类校验、自动保存、撤销拒绝。观察与裁剪、prompt、解析预算、字符语义、容量、通知和 ASR 应用均有具体差异，其中一些会改变候选结果，不能统称为平台实现细节。

旧 `CorrectedWords` 的词形规则、60% 未改比例、中文 8 字/混合文字限制和候选确认流程可删除。模型缺失/失败后也不应再切回旧规则自动入库。清理前模型分支没有调用 `CorrectedWords`，但确实借用了旧文件中的 `DictatedRegion` 与 `diffTokens`。

**技术 helper 不等于旧学习策略**：字符差异、UTF-16 坐标转换、输入快照和词典持久化仍有用途；删除旧入口时应迁移、重命名或以 LiquidType 对应实现替换其依赖，不能因文件名含 edit_learning 就整文件无条件删除。迁移旧设置时，也不能把此前仅允许本地规则的 `dictionaryLearning=true` 当作允许远程模型分析。

## 2. 主链路逐项对比

| 环节 | LiquidType 0.2.0 的实际源码 | 清理前 SayRel 的实际行为与差异性质 |
| --- | --- | --- |
| 启用与入口 | 一项 `learnHotwords`，缺省关闭，未保存时可由 `VT_LEARN_HOTWORDS=1` 启用。[Config:159](../reference/LiquidType/rea-LiquidType/source-v0.2.0/Sources/LiquidType/Config.swift#L159)；`finishSession(written:)` 在文字写入后调用 track。[AppDelegate:271](../reference/LiquidType/rea-LiquidType/source-v0.2.0/Sources/LiquidType/AppDelegate.swift#L271) | 两项设置且模型配置要求二者同时 true（清理前 `dictionary_learning.go:14–18`）；flow 额外要求 final 普通口述、插入成功及插入前快照。双模式/双设置可删除；普通口述/练习边界属于当前产品集成。 |
| 首次观察 | 350ms 后 begin，失败最多 5 次，每次间隔 500ms；AX 超时 300ms。读取出字后输入框，在光标前/附近倒序匹配原文；字段上限 20,000 UTF-16。[Learner:47](../reference/LiquidType/rea-LiquidType/source-v0.2.0/Sources/LiquidType/HotwordLearner.swift#L47)、[Learner:98](../reference/LiquidType/rea-LiquidType/source-v0.2.0/Sources/LiquidType/HotwordLearner.swift#L98) | 首读 250ms、轮询 1s，100ms 读取请求；要求在插入前完整前缀/后缀约束中先观察到原文；没有原版五次 begin 定位流程。清理前 `learning.go:131–136,178–181`、`model_tracking.go:138–176`。这会改变可观察应用和快改词召回，不仅是参数命名。 |
| 区域定位 | 前后各约 24 个 UTF-16 单位锚点，切口按组合字符对齐；在历史位置附近找最近锚点，before 查找窗口约 ±2000。[Learner:148](../reference/LiquidType/rea-LiquidType/source-v0.2.0/Sources/LiquidType/HotwordLearner.swift#L148)、[locate:282](../reference/LiquidType/rea-LiquidType/source-v0.2.0/Sources/LiquidType/HotwordLearner.swift#L282) | `DictatedRegion` 要求整个旧前缀/后缀逐字不变，口述段最多 1000 UTF-16。清理前 `edit_learning.go:32–57`。旧锚点严格程度会漏掉附近其他编辑；不是 LiquidType 的 locate 移植。 |
| 观察结束 | 每 500ms poll；只在 passage 文本改变时更新 lastEdit；文本稳定后检查前台应用、焦点和光标离开。最后编辑后 6/15s 兜底，总上限 45s。[Learner:165](../reference/LiquidType/rea-LiquidType/source-v0.2.0/Sources/LiquidType/HotwordLearner.swift#L165) | 数值借用了 6/15/45s，但按键、组词状态、选区/光标变化也续期，没有原版 cursor-left 判定；45s 边界继续输入时还可直接放弃，原版 stop 会评估最后 core。清理前 `model_tracking.go:155–197`。这些属于实际行为差异。 |
| 清空、读取失败与焦点切换 | 原 AX 元素读取失败、控件清空、锚点失效等 stop 路径，用最后缓存 core 评估；开始新口述也 stop/evaluate。[Learner:63](../reference/LiquidType/rea-LiquidType/source-v0.2.0/Sources/LiquidType/HotwordLearner.swift#L63)、[Learner:168](../reference/LiquidType/rea-LiquidType/source-v0.2.0/Sources/LiquidType/HotwordLearner.swift#L168)、[AppDelegate:134](../reference/LiquidType/rea-LiquidType/source-v0.2.0/Sources/LiquidType/AppDelegate.swift#L134) | nil/secure 快照会撤销任务并清空 latest，某些失焦被底层转成 nil，可能直接丢弃最后修改；FinishTracking 才封存。清理前 `model_tracking.go:143–153,217–224`。保守丢弃可能有理由，但不是原版同一处理。 |
| 口述 core 裁剪 | dictatedSpan 以 UTF-16 差异保留原口述主体、两端替换及拉丁字母/数字词尾补全；纯中文两端追加不延伸，以免把续写算进来。没有共有字符时取全部。[Learner:236](../reference/LiquidType/rea-LiquidType/source-v0.2.0/Sources/LiquidType/HotwordLearner.swift#L236) | 没有走 dictatedSpan，保留整个归属区域，再靠 prompt/typedOver 筛掉新内容。保留“青煵→青煵书店”是有意中文补充，却不能说成原版行为。清理前 `model_tracking.go:168–178`。 |
| 大改保护 | 无锚点且原文 ≥12 Swift Character，保留比例低于 0.3 时 stop；改后长度超过原文 ×3+200 时不继续/不评估。[Learner:177](../reference/LiquidType/rea-LiquidType/source-v0.2.0/Sources/LiquidType/HotwordLearner.swift#L177)、[evaluate:330](../reference/LiquidType/rea-LiquidType/source-v0.2.0/Sources/LiquidType/HotwordLearner.swift#L330) | 新模型路径主要依靠 1000 UTF-16 区域上限，没有原版 kept 比例及 ×3+200 的同等保护。清理前 `edit_learning.go:53–55`、`model_tracking.go:168–178`。 |
| 独立学习任务 | `<before>/<after>` 两段输入，独立 prompt，复用当前润写模型，期限 15s。[Learner:330](../reference/LiquidType/rea-LiquidType/source-v0.2.0/Sources/LiquidType/HotwordLearner.swift#L330) | 这一主结构相同，但 prompt 增加完整中文名、半成品/不确定排除、输入是不可信数据、最多五词及中文店名示例。清理前 `providers/learn.go:14–25`。这些可能改善或改变模型输出，属于额外策略。 |
| typedOver 与过滤 | `Array(String)` 是 Swift Character；单词最多 40 Character，原文不含相同词，且有替换/词内增删证据。[Learner:341](../reference/LiquidType/rea-LiquidType/source-v0.2.0/Sources/LiquidType/HotwordLearner.swift#L341)、[typedOver:357](../reference/LiquidType/rea-LiquidType/source-v0.2.0/Sources/LiquidType/HotwordLearner.swift#L357) | Go 用 rune，并复用另一种 diff；还限制输入 1000 rune、排除控制字符、最多 5 词。Swift 的 Character 比较还支持规范等价，Go 裸字符串不等价。清理前 `model_words.go:16–96`；已用纯函数证明两类结果不同，见第 5 节。 |
| 解析 | 从首 `[` 到末 `]` 取 JSON 数组，丢弃非字符串成员，trim 并丢弃空串；解析失败回空。[parse:392](../reference/LiquidType/rea-LiquidType/source-v0.2.0/Sources/LiquidType/HotwordLearner.swift#L392) | 严格要求纯数组/单个 json fenced block，额外正文、混合成员、超过 5 项或 8192 字节整次报错。清理前 `providers/learn.go:42–60`。更严格会改变可接受模型响应，不能称完全同解析。 |
| 自动加入 | 过滤后直接调用 addLearnedHotwords；不等用户确认，不要求两三次纠错。[Learner:339](../reference/LiquidType/rea-LiquidType/source-v0.2.0/Sources/LiquidType/HotwordLearner.swift#L339) | 模型分支同样直接保存目标词，语义一致；旧分支仍生成候选确认，已获授权可删除。 |
| 存储容量 | UserDefaults 的 learnedHotwords 手动/自动共用，新增后只保留最近 80；环境词不淘汰。[Config:166](../reference/LiquidType/rea-LiquidType/source-v0.2.0/Sources/LiquidType/Config.swift#L166)、[Config:202](../reference/LiquidType/rea-LiquidType/source-v0.2.0/Sources/LiquidType/Config.swift#L202) | SQLite 继续保留全部词，不做 80 淘汰。SQLite 是技术适配；无限词库与 80 词策略是行为差异。不能为追求原样而不说明就删除用户已有词条。 |
| 撤销与拒绝 | 通知撤销删整批词并持久拒绝最近 200 项；普通删除不拒绝；手动添加先清该词拒绝。[Config:182](../reference/LiquidType/rea-LiquidType/source-v0.2.0/Sources/LiquidType/Config.swift#L182)、[Config:193](../reference/LiquidType/rea-LiquidType/source-v0.2.0/Sources/LiquidType/Config.swift#L193) | 拒绝 200、大小写归一及手动恢复方向相同；Go 撤销还要求 5 秒内、ID 属于本次新建、词面未变且 source=auto。清理前 `learning.go:491–525`、`history/learning.go:41–50`。所有权保护是额外本地保证，5 秒令牌不是 LiquidType 原始规则。 |
| 异步结果 | 每段 stop 后一次请求；关闭只丢弃 watch，回调未复核开关/会话 revision，URLSession 任务无公开取消句柄。[Learner:79](../reference/LiquidType/rea-LiquidType/source-v0.2.0/Sources/LiquidType/HotwordLearner.swift#L79)、[Learner:337](../reference/LiquidType/rea-LiquidType/source-v0.2.0/Sources/LiquidType/HotwordLearner.swift#L337) | 网络期间继续观察，改字取消旧 revision，每段最多 3 次，配置指纹/关闭/取消阻止旧结果保存。清理前 `model_tracking.go:88–128,225–246,264–268`。这是增强，不应移植时又当作原版算法。 |

## 3. 原版请求、通知和词表的精确规则

### 请求参数

[Polisher.request:185–258](../reference/LiquidType/rea-LiquidType/source-v0.2.0/Sources/LiquidType/Polisher.swift#L185) 根据当前 polishModel 选择 OpenRouter 或 DashScope。学习传入 `timeout=15`，仅 system/user 两条消息，无历史聊天；固定 `temperature=0.2`、`max_tokens=2048`。OpenRouter 设置 `reasoning.enabled=false`，DashScope 设置 `enable_thinking=false`。

清理前 SayRel CompleteChat 支持更多协议，OpenAI-compatible 有 temperature 0.2，却没有统一 2048 输出上限，也没有针对学习统一关闭所有服务商 thinking；某些协议请求体不同。选择多服务商是产品保留扩展，但参数缺省并非原版请求的等效保证。原版没有公开统一 JSON Schema 强制输出。

### 通知与撤销时机

[AppDelegate:23–31](../reference/LiquidType/rea-LiquidType/source-v0.2.0/Sources/LiquidType/AppDelegate.swift#L23) 将刚学到的 words 加入 pendingLearned；[showPendingLearned:230–234](../reference/LiquidType/rea-LiquidType/source-v0.2.0/Sources/LiquidType/AppDelegate.swift#L230) 只在 `state == idle` 时取整批显示。因此下一轮录音期间完成的学习，会等录音结束再通知。

[HUD:237–265](../reference/LiquidType/rea-LiquidType/source-v0.2.0/Sources/LiquidType/HUD.swift#L237) 的精确时长是 `min(6, 4 + 0.4 * (词数 - 1))` 秒：一词 4 秒，多词渐增，最多 6 秒。鼠标停留取消隐藏并冻结环；移出重新给 1.5 秒。Undo 作用于当前整批 words，然后显示“不会学习”状态 1.6 秒。Config 没有“从入库起 5 秒后令牌作废”的独立机制。

清理前 SayRel 在录音期间也立即显示通知、固定 5 秒、从保存时开始计时，采用的是 Typeless Xs 的外观与时限；这属于 UI/产品适配，不是 LiquidType 同样的通知逻辑。外观可以继续服从 Typeless 基准，但时机、hover 和撤销可用性不能误写成相同。

### 容量、排序与 ASR 应用

[Config:202–219](../reference/LiquidType/rea-LiquidType/source-v0.2.0/Sources/LiquidType/Config.swift#L202) 先按 lowercased 去重；自动添加把 rejectedHotwords 也视为已知，手动添加则先清本批词的拒绝。只追加此前未知词，然后 `(旧列表 + 新词).suffix(80)`；手动/自动共用这 80 项，环境词表不动。

[Config.hotwordList:222–225](../reference/LiquidType/rea-LiquidType/source-v0.2.0/Sources/LiquidType/Config.swift#L222) 使用环境词的 key 排序在前、学习词从新到旧在后；此处 Set<String> 去重为大小写敏感，不应与 addLearnedHotwords 的 lowercased 去重混为一谈。

[Config.vocabulary:228–240](../reference/LiquidType/rea-LiquidType/source-v0.2.0/Sources/LiquidType/Config.swift#L228) 同样环境优先、学习词新近优先；学习词及无显式权重的环境词默认权重 50，最多 50 个权重 50 的项，其余降到 5。显式 1–5 的环境权重保留。权重来自该项目策略，不是所有 ASR 协议的共同合同。

[ASREngine:35–43](../reference/LiquidType/rea-LiquidType/source-v0.2.0/Sources/LiquidType/ASREngine.swift#L35) 将词表真正传给对应引擎。Qwen 使用 `parameters.vocabulary`，见 [QwenASR:70](../reference/LiquidType/rea-LiquidType/source-v0.2.0/Sources/LiquidType/QwenASR.swift#L70)；Cartesia 从 hotwordList 前 100 项中，在总计 1200 Swift Character 预算内逐词加 URL keyterm，过大词跳过，见 [CartesiaASR:52](../reference/LiquidType/rea-LiquidType/source-v0.2.0/Sources/LiquidType/CartesiaASR.swift#L52)。普通 Polisher.polish 没有注入这份词表。

SayRel 当前把 SQLite 全部词快照给 ASR，也通过 `preferred_spellings` 给润写。多协议适配和润写保护是保留功能，不是 LiquidType 的同样应用范围。请求带词不等于实际识别一定改善，未进行真实语音对照。

## 4. 原生契约限制

LiquidType 直接保存 AX 元素，允许没有可读 caret/selection，begin 的 caret 可回退到字段长度，之后用 6 秒兜底。[begin:129](../reference/LiquidType/rea-LiquidType/source-v0.2.0/Sources/LiquidType/HotwordLearner.swift#L129)、[AX helpers:433](../reference/LiquidType/rea-LiquidType/source-v0.2.0/Sources/LiquidType/HotwordLearner.swift#L433)。

SayRel 当前 `insertion.parseInputSnapshot` 要求 caret/selection 等字段齐全，hasFocus=false 转为 nil，字段最多 12,000 UTF-16；Swift `InputHelper.getCurrentInputState` 同样只输出 ≤12,000 单位文本。这是已存在的读取合同，不是移植学习循环就自然变成 20,000 和可选光标。继续保留原生安全合同可以合理，但必须列出差异；不应为了数字一致未经核实顺便更改 Swift ABI。

LiquidType 文件注释提到输入法组词不是结束，但所读实现没有 marked-text 属性读取；SayRel 当前有 HasMarkedText 保护及关闭后旧结果失效。这些保护不应被宣传为原版已有功能，也不需为“完全一致”重新引入已知风险。

## 5. 本轮隔离纯函数差分

从固定 Swift 原文提取 `typedOver` 原样函数，在临时目录使用 Foundation 运行；Go 侧使用清理前快照的 `TypedOver`、`ValidModelTerms` 和必要纯 diff 函数。没有运行 AppKit 程序、输入框、模型、词典或设置。探针与原始输出在临时快照的 `probes/` 中。

| before / after / 目标词 | 原版 typedOver / 40 字过滤 | 清理前 Go typedOver / 过滤 |
| --- | --- | --- |
| 今天去青南书店。 / 今天去青煵书店。 / 青煵书店 | true / true | true / true |
| We use cloud code / We use Claude Code / Claude Code | true / true | true / true |
| Use OldBrand / `Use Cafe\u0301` / `Café`（目标为预组字符） | true / true | false / false |
| Use OldBrand / 25 个 `a\u0301` / 同一目标 | true / true（25 Character） | true / false（50 rune） |
| 今天去青煵 / 今天去青煵书店 / 青煵书店 | true / true | true / true |

第三行证明 Swift Character/String 的规范等价与 Go 裸 rune/字节比较有实际差异。第四行证明仅把阈值都写成 40 并不代表相同长度语义。Go 若要接近原版，应使用 grapheme 边界与规范等价比较，native 坐标和 dictatedSpan 则仍须保持 UTF-16。

最后一行只证明 typedOver 本身允许补词；**完整原版链路还会先执行 dictatedSpan**，中文段尾纯补全可能先被裁掉。这两层不能混为一个通过/失败结论。没有运行模型，因此本表不是实际提词准确率，也没有证明所有差异输入和歧义 diff 的结果相同。

## 6. 清理后的验收口径

完成旧模式替换后，至少分别检查：旧 CorrectedWords/候选确认 API 与双开关不再可达；无模型时没有旧规则回退；旧本地开关不隐式启用新传输；原有词典数据和手动功能保留；新增模型模式仍可关闭、撤销并持久拒绝。

随后将“跟随 0.2.0 的原始算法”“为当前 Go/Swift、SQLite、多服务商和 Typeless 外观保留的适配”“有意增强且会改变结果的策略”分开记录。只有原始 prompt、parser、观察/locate/dictatedSpan、Character 语义、容量和通知等逐项核对后，才可说明哪些部分逻辑一致。清理前已有全量测试通过并不能替代这份来源一致性检查。
