# LiquidType 0.3.5 本地资料：自动词典学习复核

日期：2026-11-10。状态：研究与讨论稿。仅核对 `reference/LiquidType/` 新增资料，不修改 SayRel 产品实现、原生契约、设置或词典，不运行 LiquidType、不访问真实用户输入框、不请求模型。

产品基准仍为 Typeless 2.10.0；本报告是用户要求的外部机制研究，不构成照搬 LiquidType 产品行为、默认值或云端算法的依据。

## 1. 这次资料与之前研究不同在哪里

本地包含两种不同证据，必须分开：

| 材料 | 固定对象 | 能证明什么 |
| --- | --- | --- |
| `native/LiquidType.bin`、`pseudocode/`、`api/` | **0.3.5，build 8**，`app.liquidtype.mac`；Info.plist 的 `LTBuild` 为 `claude/liquidtype-crash-investigation-5c77b8 @ d098021` | 发布客户端的元数据、可见控制流与协议；不是完整 Swift 源码 |
| `source-v0.2.0/` | Git HEAD **`f74e168dd05d411ccf09d9f8b1314e85c9135fb5`** | 真实公开源码；与[已有研究](liquidtype-auto-learning-source-review.md)固定的提交相同，不是新分支 |

本轮实际对 `native/LiquidType.bin` 计算 SHA-256，得到 **`e1ca545f5fe5e91ce60d273ae174d8c7e966c3e760cab8e61e26b4210a832108`**，与资料清单一致。版本来自 [Info.plist L19–41](../reference/LiquidType/rea-LiquidType/native/Info.plist#L19)，材料分类见 [README L13–15](../reference/LiquidType/rea-LiquidType/README.md#L13)，证据限制见 [L49–54](../reference/LiquidType/rea-LiquidType/README.md#L49)。以上不声称是线上最新版本，也未验证 DMG 与该已提取二进制之间的完整来源链。

`api/swift/*.swift` 是空方法体声明骨架，不能拿它证明方法行为。下面以对应 `pseudocode/functions/<address>.c` 的实际调用和分支为依据；它们是 Hopper 寄存器级输出，文件头明确标注 `provider-specific; not original source`，且函数体范围受工具接口限制。复杂内联、常量和参数还原仍有误差，应按证据强度使用。

**新增关键事实：0.3.5 保留本地编辑归因与入库校验，但候选提取改为自建 `/learn` 服务。旧版可读 prompt 不能当作新版服务端 prompt。**

## 2. 已核实的实际链路

```text
最终文字插入结束
  → HotwordLearner.track(inserted:in:)
  → 仅开启学习且有目标应用时开始延迟观察
  → AX 读取目标输入框，定位原插入文本，保存前后锚点
  → 轮询该段文本、选区、焦点及前台进程
  → 停止观察，使用最后一次口述区域 core
  → /learn 请求发送 before / after
  → 从响应 text 中解析目标词数组
  → 词长、原文已有词、typedOver 编辑关联检查
  → 去重和撤销拒绝过滤，直接保存目标词
  → 标记新词并显示可撤销学习通知
  → 下一次录音把词表交给 ASR
```

- **生产接入存在**：`AppDelegate.finishSession(written:)` 调用 `HotwordLearner.track`，见 [0x1000184b0.c L69–83](../reference/LiquidType/rea-LiquidType/pseudocode/functions/0x1000184b0.c#L69)。不是只有设置页面与词典 UI。
- **开关生效于启动/发起分析前**：`track` 先停止旧观察，再检查 `Config.learnHotwords`、目标应用、非空文本，见 [0x100057bfc.c L35–68](../reference/LiquidType/rea-LiquidType/pseudocode/functions/0x100057bfc.c#L35)；`evaluate` 再检查开关，见 [0x100059a84.c L35–57](../reference/LiquidType/rea-LiquidType/pseudocode/functions/0x100059a84.c#L35)。开关优先读 UserDefaults，未保存时读取 `VT_LEARN_HOTWORDS == "1"`，缺省不启用，见 [0x10002bdc8.c L21–66](../reference/LiquidType/rea-LiquidType/pseudocode/functions/0x10002bdc8.c#L21)。
- **比较基准是实际插入文本**，不是原始音频真值。若用户改了事实、想法、语法，也会形成 diff；客户端不能仅凭 diff 断言识别错误。

## 3. 编辑捕获：值得保留的工程机制

观察对象不是任意输入框全文：先找 AX 焦点元素，拒绝安全输入框，限制字段大小，再定位原插入文本。证据见 [0x1000583d0.c L95](../reference/LiquidType/rea-LiquidType/pseudocode/functions/0x1000583d0.c#L95)、[安全字段 L187–216](../reference/LiquidType/rea-LiquidType/pseudocode/functions/0x1000583d0.c#L187)、[20,000 长度上限 L332](../reference/LiquidType/rea-LiquidType/pseudocode/functions/0x1000583d0.c#L332)。其定位/锚点操作仍使用 NSString/UTF-16，并通过组合字符范围调整切口，见 [L603–607](../reference/LiquidType/rea-LiquidType/pseudocode/functions/0x1000583d0.c#L603)；不是按 Go 字节截取。

`Watch` 保存 17 个字段，包括原插入文本、前后锚点、位置、最新文本、core、修改次数、时间和光标/选区状态，见 [声明骨架 L30–51](../reference/LiquidType/rea-LiquidType/api/swift/HotwordLearner.swift#L30)。这证明 0.3.5 仍保留锚点跟踪架构，但具体锚点歧义及边界算法仍需结合伪代码核验，不能仅根据字段名保证定位正确。

结束观察采用多个信号：前台进程/焦点变化、光标离开口述范围、无修改/修改后空闲时间、总观察时限。`poll` 明确检查总时间 45 秒，见 [0x10005a218.c L79–80](../reference/LiquidType/rea-LiquidType/pseudocode/functions/0x10005a218.c#L79)；检查进程、焦点、离开及空闲的分支见 [L520–595](../reference/LiquidType/rea-LiquidType/pseudocode/functions/0x10005a218.c#L520)，可见 15 秒/6 秒兜底常量。**不能把本地总报告的“盯框约 15 秒”当作唯一固定观察窗口。**

`stop` 最终用缓存的 `core` 调用 `evaluate(inserted:final:)`，见 [0x100057668.c L138–145](../reference/LiquidType/rea-LiquidType/pseudocode/functions/0x100057668.c#L138)。失焦/超时意味着结束采集，不自动意味着那份文本已完成输入法提交。

在本轮所查 API 骨架、学习伪代码及旧源码中，未搜到 `AXMarked*`、`markedText` 等读取组词状态的实现证据，也未找到中文扩词 PR 的 `CJKWord`、`NLTagger` 或 `CFStringTokenizer`。这是**当前材料范围内未发现**，不能提升为对所有二进制路径的形式化不存在证明。

## 4. 模型提取已经移到云端，但程序仍核对真实编辑

### 4.1 可恢复的是请求协议

0.3.5 的 `evaluate` 将 trim 后 before/after 交给 `Polisher.learn`，并排除文本相同、改后文本异常增大的情况，见 [0x100059a84.c L35–110](../reference/LiquidType/rea-LiquidType/pseudocode/functions/0x100059a84.c#L35)。

`Polisher.learn` 构造 `before`、`after` 两个 JSON 字符串字段，路径为 `learn`，见 [0x1000a89e8.c L68–123](../reference/LiquidType/rea-LiquidType/pseudocode/functions/0x1000a89e8.c#L68)。本地协议报告将其整理为 `POST https://api.liquidtype.app:8443/learn`，认证跟随网关请求；见 [POLISHER-PROTOCOL.md L5–10、L29–39](../reference/LiquidType/rea-LiquidType/analysis/reconstruction/POLISHER-PROTOCOL.md#L5)。这证明编辑片段会被交给服务端；不是全链路离线学习。

**对已有本地分析报告的一处勘误：回调 `(String, Bool)` 中的 Bool 不是已证实的服务端“是否学到”。** 实际响应处理是在 JSON 中取 `text`，能转 String 就回调 `true`，缺失/失败回调空字符串与 `false`。见 [0x1000aad14.c L27–47](../reference/LiquidType/rea-LiquidType/pseudocode/functions/0x1000aad14.c#L27)、[L49–87](../reference/LiquidType/rea-LiquidType/pseudocode/functions/0x1000aad14.c#L49)。`text` 还需进入客户端 JSON 数组解析与过滤；一个成功返回的 `[]` 也不是新词学习成功。

新版服务端选用哪个模型、实际 prompt、同音判断、中文分词、重试策略和精度不在客户端材料中。旧版英文 prompt 含 `派普凯特 → Pipecat` 正例、`三点 → 四点` 与 `做的 → 做得` 负例，可作**旧版公开策略参考**，见 [v0.2.0 HotwordLearner.swift L399–415](../reference/LiquidType/rea-LiquidType/source-v0.2.0/Sources/LiquidType/HotwordLearner.swift#L399)。不将其称为 0.3.5 的已恢复云端 prompt。

### 4.2 客户端保留关键的来源核验

响应 `text` 先 `parse`，再逐词过滤：不超过 40 个 Swift Character、原文不包含同一目标词、必须通过 `typedOver`。见 [0x10005b160.c L32–85](../reference/LiquidType/rea-LiquidType/pseudocode/functions/0x10005b160.c#L32)。因此其学习结果是**目标词**，不是“把任意错误字符串永久替换为目标”的规则。

`typedOver` 的新版函数仍独立存在，见 [0x10005e544.c](../reference/LiquidType/rea-LiquidType/pseudocode/functions/0x10005e544.c#L1)。可读的同名旧实现根据实际字符增删及其落点，接受词内替换、邻接删除的整段替换、词内纯删除，拒绝许多纯追加；见 [v0.2.0 HotwordLearner.swift L353–389](../reference/LiquidType/rea-LiquidType/source-v0.2.0/Sources/LiquidType/HotwordLearner.swift#L353)。本轮确认新版仍调用该方法及保留差异处理，未声称两个版本逐指令/所有输入结果完全等价。

这能挡住“模型提了未编辑上下文中的某个词”，但不能证明“用户改的是同一个人名”“该名称不是一次性内容”“已完成中文组词”。`四点` 与半成品 `青nan书店` 都可能具备字符编辑证据，仍需要语义和输入状态保护。

## 5. 保存、撤销、UI 和后续应用

- **先保存，再通知**：响应过滤后调用 `Config.addLearnedHotwords(..., byHand: false)`，随后写入新词状态，最后才调用 `onLearned`；见 [0x10005b160.c L408–455](../reference/LiquidType/rea-LiquidType/pseudocode/functions/0x10005b160.c#L408)。未见这一条链路在保存前等待用户确认。因此 SayRel 现有“候选确认/忽略”应保留，不能照搬直接入库。
- **本地持久化有上限**：`addLearnedHotwords` 使用大小写归一后的集合去重，追加并存 UserDefaults，超 80 个时截最近 80 个，见 [0x10002c4b4.c L419–494](../reference/LiquidType/rea-LiquidType/pseudocode/functions/0x10002c4b4.c#L419)。这不是本地模型参数训练。
- **撤销是持久负反馈**：通知撤销闭包调用 `rejectLearnedHotwords`，日志明确写“won't learn them again”，见 [0x100013810.c L22–31](../reference/LiquidType/rea-LiquidType/pseudocode/functions/0x100013810.c#L22)。后者先删词，再处理 `rejectedHotwords`，拒绝表保留最近 200 项，见 [0x10002a44c.c L30–79](../reference/LiquidType/rea-LiquidType/pseudocode/functions/0x10002a44c.c#L30)、[L231–238](../reference/LiquidType/rea-LiquidType/pseudocode/functions/0x10002a44c.c#L231)。
- **普通删除与撤销不同**：词典页面的 `DictionaryModel.remove` 调用 `removeLearnedHotword`，不调用 `rejectLearnedHotwords`，见 [0x100032380.c L24–33](../reference/LiquidType/rea-LiquidType/pseudocode/functions/0x100032380.c#L24)。不能宣称所有删除都会永久阻止再学。
- **UI 与词典模型分离**：0.3.5 新增独立 `DictionaryModel`，维护词表、环境词、新词状态和学习开关；见 [DictionaryModel.swift L6–21](../reference/LiquidType/rea-LiquidType/api/swift/DictionaryModel.swift#L6)。适合参考共享数据模型及新词可见性，但不意味着 SayRel 需要更换词典 UI。
- **后续 ASR 确实读取词表**：开始录音时先取 `Config.vocabulary`，再构建 `QwenASR`，见 [0x100013e44.c L215–221](../reference/LiquidType/rea-LiquidType/pseudocode/functions/0x100013e44.c#L215)。任务消息构造从 `QwenASR.vocabulary` 取数据，见 [0x1000add90.c L253](../reference/LiquidType/rea-LiquidType/pseudocode/functions/0x1000add90.c#L253)，整理协议见 [ASR-PROTOCOL.md L14–43](../reference/LiquidType/rea-LiquidType/analysis/reconstruction/ASR-PROTOCOL.md#L14)。这证明客户端发送热词，不能证明网关内部如何执行或下次必然识别正确。

0.3.5 仍有“在请求发出前检查开关，但旧结果晚到时是否失效”的隐患：所查回调直接过滤并入库，未见再次检查开关、会话 revision 或配置代次，且对 `self` 的弱引用只用于后面的通知。证据在 [0x10005b160.c L32–85、L408–455](../reference/LiquidType/rea-LiquidType/pseudocode/functions/0x10005b160.c#L32)。这是静态路径风险，未做运行时复现，也不推断服务端具备或缺少其他防护。

## 6. 对 SayRel 可借鉴的范围

| 机制 | 对 SayRel 的具体意义 | 必须补的边界 |
| --- | --- | --- |
| 先证明某段是本次插入，再追踪修改 | 用插入结果、目标标识、前后锚点约束采集范围 | 重复文本、多处相同锚点时宁可放弃；保存 UTF-16/组合字符契约 |
| 多种结束信号 | 不因第一次短暂停顿立即提词 | 中文组词状态、失焦时缓存是否可信；不要把 6/15/45 秒照搬为规格 |
| 独立提取任务 + 程序核对编辑证据 | 用现有润写服务商执行学习任务，程序验证真实出现、跨度和增删关联 | 不复用普通润写 prompt；不要求新增 Jev 依赖 |
| 保存目标词 | 避免把常见词永久强替成一次性专名 | 中文完整词边界、是否同一实体、事实改动和新增名称需要分类 |
| 撤销拒绝列表 | 用户否定应在下次分析时生效 | 明确忽略、删除、撤销各自语义；并发结果和手动重加需一致 |
| ASR 真正带词 | 入库后必须落实到当前 provider 的支持协议 | 请求测试与真实语音效果分别验证，不能复制 Qwen 权重到所有服务商 |

旧版纯函数实验已记录中文段尾补词被裁掉、中文扩词 PR 漏店名后缀等问题，见[已有研究第 6–7 节](liquidtype-auto-learning-source-review.md#6-中文补词-pr相关但尚未合并)。这些是旧提交实验，不是 0.3.5 的实测。本轮 `dictatedSpan` 伪代码仍显示 UTF-16 差异及 ASCII 延伸分支，见 [0x10005d4ac.c L17–99](../reference/LiquidType/rea-LiquidType/pseudocode/functions/0x10005d4ac.c#L17)、[L1438](../reference/LiquidType/rea-LiquidType/pseudocode/functions/0x10005d4ac.c#L1438)，但没有用它重建可执行函数，所以不声称新版本已复现同一中文失败。

最有用的组合是：**可信的编辑归因 → 独立语义提取 → 精确来源/差异校验 → SayRel 用户确认 → 持久词典 → provider 适配 → 可撤销且晚到结果失效**。LiquidType 提供其中若干具体实现；新版云端看不到的部分仍需作为 SayRel 本地适配设计与离线评估。

## 7. 本轮验证范围

实际执行：核对附带公开仓库 HEAD、计算二进制 SHA-256、读取 Info.plist、交叉读取总报告/声明骨架/函数索引/目标伪代码、检查学习相关 marked-text 与中文扩词符号。没有构建、安装或启动 LiquidType，没有运行模型，没有读取用户设置或日志，没有对 0.3.5 做纯函数或实机验收。

保留已有两份 LiquidType 研究不覆盖。新增材料的价值是确认 **0.3.5 的学习分析服务化，但本地证据校验仍在**，并修正“响应 Bool 等于服务端学到”这处容易误读的分析结论。
