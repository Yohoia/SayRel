# Talk 自动热词学习：关键结论交叉核对

日期：2026-11-07。范围：只读本地下载的 Talk 源码，固定提交 `57b86ab8ef941661f597992a84982daea4aa9ed0`。未执行 Talk、模型推理或测试，未修改 SayRel 产品代码。本文为独立静态核对补充，实施判断以主报告及后续讨论为准。

## 1. 可借鉴的是独立语义提取任务

Talk 的 `extractHotwords(original:edited:)` 将口述输出和修改后文本交给一个单独的中文任务；每次新建 `ChatSession`，最多生成 512 token，关闭 thinking，不依赖之前的聊天上下文。模型没有加载时直接返回空数组，不会为了这项分析主动加载模型。异常同样返回空数组，所以调用者不能区分“没有可学内容”和“分析失败”。[源码：LLMService.swift L355–387](https://github.com/platx-ai/Talk/blob/57b86ab8ef941661f597992a84982daea4aa9ed0/Talk/LLM/LLMService.swift#L355-L387)

中文 prompt 明确区分同音/近音、专名、技术术语与标点、删口语、语序、措辞变化，输出 `original / corrected / type`。它提供了中文句子中 `skill→SQL`、`Cloud Code→Claude Code` 的正例与删除口语词的负例。它证明了一种可落地的任务拆分方式；源码本身不能证明模型对未知纯中文店名、人名的精确率。[源码：LLMService.swift L314–352](https://github.com/platx-ai/Talk/blob/57b86ab8ef941661f597992a84982daea4aa9ed0/Talk/LLM/LLMService.swift#L314-L352)

## 2. JSON 可解析不代表证据可靠

`parseHotwordJSON` 截取第一个 `[` 至最后一个 `]` 后解码，仅检查两侧非空、不同、各自不超过 30 个 Swift Character。`type` 是普通字符串，源码没有按枚举校验。[源码：LLMService.swift L314–318、L391–415](https://github.com/platx-ai/Talk/blob/57b86ab8ef941661f597992a84982daea4aa9ed0/Talk/LLM/LLMService.swift#L391-L415)

由函数签名和过滤条件可确定：这一层没有拿到原始输入来核实两侧确实出现，也没有核实对应的修改区间、重复结果、允许类型及结果数量。prompt 中“只提取 1–4 个字/词”与程序的 30 Character 上限也不是同一个约束。若模型误提取，当前解析器仍可能接受；这属于静态风险判断，并非已复现的模型错误。

对 SayRel，应让语义提取器输出候选和证据，再用程序验证原文/改后文中的真实子串、修改重叠与当前文本版本。模型可以判断“值得询问是否记住”，不能代替插入归因、IME 状态判断或用户确认。

## 3. “频次阈值 3”没有提供三次确认保护

`minFrequencyThreshold` 为 3，但 `addCorrection` 对新纠正直接设置 `frequency = minFrequencyThreshold + 1`，即 4；相同纠正再次出现才加 1。`getHighFrequencyItems` 筛选 `frequency >= 3` 的纠正，因此第一次加入就具备后续使用资格。[源码：VocabularyManager.swift L17、L137–143、L229–240](https://github.com/platx-ai/Talk/blob/57b86ab8ef941661f597992a84982daea4aa9ed0/Talk/Data/VocabularyManager.swift#L229-L240)

自动观察调用链直接遍历模型结果执行 `addCorrection`，随后发送“已收录”的 UI 通知。此处没有候选确认步骤。[源码：EditObserver.swift L323–350](https://github.com/platx-ai/Talk/blob/57b86ab8ef941661f597992a84982daea4aa9ed0/Talk/Data/EditObserver.swift#L323-L350)

后续润写读取最多 30 条纠正，拼接成“强制替换规则”，并称之为“用户反复确认的纠正”。结合上述初始频次，不能把这句 prompt 文案当成确实经过多次用户确认的证据。它是给模型的指令，亦不等同于程序一定执行了字面替换。[源码：LLMService.swift L202–207](https://github.com/platx-ai/Talk/blob/57b86ab8ef941661f597992a84982daea4aa9ed0/Talk/LLM/LLMService.swift#L202-L207)

SayRel 不宜照搬这一保存和应用策略。尤其“商店→青煵书店”可以成为记住目标店名的建议，不应仅凭一次编辑建立长期强制映射。

## 4. 质量测试的有效范围

现有文件共有 7 组样例：中英技术词纠正、多个纠正，以及标点、口语词删除、语序变化负例。测试入口在模型未加载时直接 `return`，并不主动加载模型。因此仅凭测试套件运行结束，不能证明推理质量检查实际执行。[源码：HotwordExtractionTests.swift L25–89](https://github.com/platx-ai/Talk/blob/57b86ab8ef941661f597992a84982daea4aa9ed0/TalkTests/HotwordExtractionTests.swift#L25-L89)

正例使用不区分大小写的子串匹配，检查期望纠正是否存在，不检查结果集合完全一致，也不拒绝额外误提取。例如带较长上下文的结果仍可能命中子串检查。负例则要求整个结果为空。[源码：HotwordExtractionTests.swift L91–123](https://github.com/platx-ai/Talk/blob/57b86ab8ef941661f597992a84982daea4aa9ed0/TalkTests/HotwordExtractionTests.swift#L91-L123)

需要避免一个误读：末尾虽然有通过率至少 70% 的汇总断言，但各项不符合预期时已调用 `Issue.record`。因此不能仅依据汇总阈值，宣称“允许 30% 失败而整个测试仍通过”。[源码：HotwordExtractionTests.swift L96、L115、L118、L125–130](https://github.com/platx-ai/Talk/blob/57b86ab8ef941661f597992a84982daea4aa9ed0/TalkTests/HotwordExtractionTests.swift#L91-L130)

该样例集没有覆盖 SayRel 当前关心的纯中文罕见名称边界、短句换成长名称、输入法半成品拼音、时间数量变化、同音但实际换人、旧候选随继续编辑失效等场景。它可作为最初的任务样例，不能充当这些场景的验收证据。

## 5. 对 SayRel 的适配边界

建议借鉴 Talk 的“独立中文分析任务 + 正负样例 + 结构化结果 + 每次独立上下文”，保留 SayRel 自己的观察、归因、候选确认和 SQLite 目标词保存。应增加确定性的来源校验、过期任务丢弃，并为“专名拼写纠正”“新增具体名称”“内容变化/无法判断”设不同判定结果。

这一建议是对两种机制的设计综合，不是 Talk 已经实现的能力。它也没有决定 SayRel 必须换为 Swift、MLX 或下载某款本地模型；推理传输仍可在现有 Go 服务商能力之上单独评估。
