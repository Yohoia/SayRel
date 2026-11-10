# Talk 自动热词学习源码深读与 SayRel 中文适配

日期：2026-11-07。状态：研究完成，方案待讨论；本轮未修改产品代码、原生接口、配置或词典，未下载模型、运行 Talk、执行模型测试或进行实机验收。产品基准仍是 Typeless 2.10.0，Talk 仅是工程参考。

仓库：[platx-ai/Talk](https://github.com/platx-ai/Talk)。本报告固定到 main 提交 **`57b86ab8ef941661f597992a84982daea4aa9ed0`**，避免后续源码变化影响结论。读取了生产调用、编辑观察、模型提取、保存、后续应用、通知、设置及相关测试，也核查了维护者 issue 讨论。不是仅依据 README 推断功能。

关联：[当前项目中文设计](chinese-dictionary-project-design.md)、[同类产品研究](auto-added-products-implementation-research.md)、[历史讨论及 Typeless 证据](auto-dictionary-solution-research.md)。独立交叉核对的关键结论（结果来源校验、初始频次、强制纠正语义、测试跳过与断言边界）已包含在本文第 6–9 节，重复的补充文档已清理。这些文档均不构成实施授权。

## 1. 核心结论

**有可借鉴的方法：把中文“修改前后文本”交给独立 LLM 任务，提取可复用的词汇纠正。Talk 已经把这条路径接进生产代码；但它没有提供可以直接移植的可靠中文自动学习闭环。**

它最有价值的部分，是不用先按空格切词，也不用强制依赖拼音库，让模型结合句子判断词汇、专名、同音修正与普通措辞变化。其每次独立会话、正负例和结构化结果适合作为 SayRel 分析器的实验基线。

局限集中在另几个环节：捕获采用粗略定位；没有组词状态判断；第一次稳定便结束观察；模型结果缺少来源校验；自动直接保存；后续把错词与目标词作为强制替换提示。已有测试主要是中文句子里的英文技术词，不能证明“青煵书店”等纯中文未知名称、输入法中间态与持续编辑可靠。

对 SayRel 的建议因此更加明确：**保留现有 Go 学习 Manager、原生捕获和候选确认；借鉴 Talk 的独立中文语义提取任务，补齐程序证据校验与异步版本控制；正式词典继续保存目标拼写。** 不需要因为参考项目采用 Swift/MLX 就更换技术栈或引入新本机运行时。

## 2. 源码与文档版本边界

- GitHub API 查询时，最新 release 为 `v0.5.6`，发布时间为 2026-04-23。本报告分析固定 main 提交，不宣称已验证该发行版二进制与此源码完全一致。
- README_zh 仍标示较早版本，模型描述也较旧；当前 `AppSettings.llmModelId` 默认值是 `mlx-community/Qwen3.5-4B-MLX-4bit`，加载时还会按保存设置和本地缓存选择。不能只据 README 称当前只使用 Qwen3-4B。[T8]
- 自动热词学习默认开启，后台提取依赖 `LLMService` 已有模型加载完成；未加载时队列暂不消费。它不是一个完全独立、随时可用的轻量学习引擎。[T2][T3][T8]
- 仓库为 MIT 许可，若后续复制代码或实质性 prompt 内容，需要保留对应版权及许可声明；本轮只分析，没有复制为产品实现。[T11]
- issue #3 提到的 `docs/DESIGN-auto-hotword-learning.md` 不在本次 main 树中，按该路径查提交历史也未取得文档。不能把 issue 提及的设计文件写成已阅读的技术依据。可读依据是实际代码及 issue 正文/后续评论。

## 3. 实际端到端链路

```text
口述结果 → 润写/最终输出 → 自动粘贴到目标应用
    ↓ 启用自动学习时
EditObserver.startObserving(最终插入文本, 目标应用, prefixContext: nil)
    ↓ 600ms 后读取控件作为 baseline
每 500ms 读取 AXValue；首次变化稳定 1.5s 后结束观察
    ↓ 粗略截取注入区域
内存 EditDiff(original, edited, app, timestamp)，队列最多 10 条
    ↓ 每 5s 检查：有任务、学习开启、LLM 已加载、当前未润写
新 ChatSession + 中文提取 prompt → JSON 纠正数组
    ↓ 非空、不同、长度校验
VocabularyManager.addCorrection → vocabulary.json
    ↓ 保存调用后通知
“已收录”胶囊，5s 后淡出
    ↓ 以后
普通 LLM 润写：最多 30 对强制替换提示
Gemma 一遍式路线：纠正对加入音频任务 prompt
```

入口有两个，对应批处理和流式最终输出，都是粘贴调用成功后启动。仅复制剪贴板不启动观察。**两处实际调用均传 `prefixContext: nil`**；不能因接口支持锚点，就认为生产中已有可靠的锚点归因。[T1]

这里的 `original` 是用户收到的最终输出，可能已被润写，**不是原始 ASR 转写，更不是音频正确答案**。prompt 将纠正解释为“ASR 听错”，这只是任务设定；实际错误也可能由润写产生，或用户在修改内容。SayRel 设计时应保留这个证据边界。[T1][T3]

## 4. 真正值得参考的中文方法

### 4.1 独立提取任务，而非普通润写

`LLMService.extractHotwords(original:edited:)` 单独定义中文 prompt，要求：

- 提取同音/近音错误、专有名词和术语修正。
- 不提取标点、删口语词、语序、措辞或排版变化。
- 返回 `original / corrected / type` 数组，无结果返回 `[]`。
- 用 `skill → SQL`、`Cloud Code → Claude Code` 和删除口语词作为正负样例。

每次新建 `ChatSession`，不复用先前润写上下文；输出预算 512 token，传 `enable_thinking: false`。这说明“分析用户纠正”应是有边界的独立任务，不应在普通润写 prompt 后面临时追加一句“顺便学习词语”。[T3]

它没有通过 jieba、拼音服务或按空格分词来生成自动观察链路的模型输入，而是直接提供两段文本。这对中文有实际参考价值：遇到未知店名、人名，模型有机会根据上下文提出完整词，不必完全受既有分词词库限制。**这只证明实现路径存在，不证明该模型已经正确处理未知中文专名。**

### 4.2 不能混淆另一条历史编辑链路

`VocabularyManager.learnCorrection` 还提供按空白/标点分词、LCS 配对的纠正学习。它和自动观察调用的 `extractHotwords → addCorrection` 是两条路径。前者不会自然把连续中文分成词，不能把它当作 Talk 已解决中文边界的算法。[T4]

### 4.3 对本项目原设计的补充

Talk 支持一个值得实验的方向：**一次模型调用同时提取完整目标词与语义类别**，无需先把错误的单字 diff 强行扩成唯一候选，再让模型只回答接受/拒绝。这尤其适合“南 → 煵，但完整名称是青煵书店”的情形。

不过应把已定位的局部编辑及必要句子上下文作为输入，要求模型提供原文证据和改后文证据，并由程序核实。既不要把整篇控件内容交给模型自由挖词，也不要让旧的“混合文字禁止、最多 8 个汉字”等规则先挡掉所有合法中文专名。

## 5. 捕获与输入法：不适合照搬的部分

### 5.1 注入归因不足

观察启动 600ms 后才读取 baseline，没有核实该 baseline 已包含预期的插入文本。极快修改可能被吸收到 baseline。此后只检查前台 PID，持续读取最初拿到的 AX 元素，没有重新检查同应用内焦点是否已切换。[T2]

`locateInjectedRegion` 在无锚点时先判断：控件总长度不超过“插入文本长度 × 2 + 20”，就把整个控件当改后文本。这是长度启发式，**没有计算注释所说的相似度**。更长文本则尝试原文是否仍在、或前 20 个字符前缀匹配，再截取固定上限；没有后缀归因，也没有处理重复前缀歧义。短控件可能把原有内容混入，长文首部被修改则可能直接丢失。[T2]

这与 SayRel 当前保存插入前快照、核对目标、按前后缀提取区域是不同策略。SayRel 现有策略也会在用户修改区域外内容时保守放弃，但这一约束有助于避免学习无关文本；不宜换成 Talk 的长度判断。[S1][S2]

### 5.2 1.5 秒稳定不代表输入法提交

`EditObserver` 只读 AXValue，没有读取 marked text、组合输入状态或安全输入属性。首次变化稳定 1.5 秒后立即收集并结束，不继续观察最终词形，也不撤回已排队的旧修改。[T2]

因此它无法在代码层证明 `青nan` 是半成品还是正式目标。即使模型有时能拒绝半成品，也不能替代输入法状态。对“青煵”停顿后继续补“书店”，也不能证明已学到完整名称。

SayRel 已有 marked text 阻止、继续编辑撤回候选与活动续期，应该保留。其原生层仍把“marked 属性不可读”与“明确未组词”合并为 false，需要按实际应用/输入法核实；不能因当前已有保护便宣称问题完全解决。[S1][S3]

### 5.3 观察与异步任务生命周期不完整

Talk 无编辑时没有明确的观察总时长或空闲截止；一旦收集便结束。新录音调用 `stopObserving`，但该方法没有清空 pending 或取消已经开始的模型分析。模型返回后也没有再核对开关、会话版本或最新文本，就开始保存。[T1][T2]

后台入口只在调用前检查 `!isPolishing`；它不是一个统一的录音/润写/学习优先级调度器。不能把注释“空闲处理”进一步解释成已证明不会抢占其他推理；本轮未检查底层 MLX 对任务的全部串行化行为。

SayRel 需要明确的 `session/request + revision + analyzer configuration generation`，文本继续变化、组词恢复、禁用或配置改变时，旧结果即使已完成也不能发布。为网络或本机推理加入这个约束，属于新增工程工作，不能仅把现有 `complete` 放进 goroutine。

## 6. 模型输出与词库：最主要的误学习风险

### 6.1 JSON 解析很宽松

`parseHotwordJSON` 从第一个 `[` 截到最后一个 `]`，JSON 解码后只检查：两侧非空、不同、各不超过 30 个 Swift Character。`type` 实际为任意 String。它没有拿原始/改后输入来验证出处，也没有验证修改重叠、类别枚举、重复或结果数量。[T3]

因此“模型返回了正确 JSON”与“这是可靠纠正”不是一回事。模型若返回未在用户修改中出现的词，当前校验没有来源信息可以挡住。prompt 的“1–4 个字/词”也不是程序强制边界；它对较长中文机构名是否过严尚未验证。

SayRel 应把这几个约束放到程序：词条必须是改后相关片段的真实连续子串；和对应修改区间关联；歧义位置不能强行绑定；允许类别、条数、重复、当前版本和已拒绝状态可验证。至于“是否同一人物”“值得长期记忆吗”，仍属于模型判断加用户确认，不能被子串匹配证明。

### 6.2 实际没有“三次纠正再学”的保护

虽然 `minFrequencyThreshold = 3`，新纠正的初始 `frequency = threshold + 1 = 4`，而后续筛选只要求 `>= 3`。所以第一次自动提取入库就有使用资格；不是三次修正或三次确认。[T4]

自动链路直接 `addCorrection`，随后发“已收录”通知，没有待确认步骤。胶囊窗口 `ignoresMouseEvents = true`，视图只有图标和文字，5 秒淡出；没有该通知上的确认、忽略或撤销按钮。词库页面删除是另一项操作，不等于自动学习通知提供撤销。[T2][T6]

### 6.3 保存与后续应用是“纠正对”

`VocabularyItem.word` 存原词，`correctedForm` 存改后词；没有手动/自动来源、pending/rejected 状态或对应观察版本。JSON 位于 `Application Support/Talk/vocabulary.json`。删除直接移除，未见持久拒绝抑制；保存异常仅记日志，调用者不获知成功状态，仍可能显示已收录。[T4][T7]

普通润写将最多 30 对高频纠正拼接为“强制替换规则”，要求出现左侧时换成右侧，还声称是“用户反复确认的纠正”。结合初始频次与直接保存，不能把这句 prompt 当成人工多次确认的事实。它仍是模型提示，亦不等于确定性字符串替换必然执行。[T3]

对 SayRel，“商店 → 青煵书店”可以触发记住店名的建议；若存成长效强制映射，以后普通的“商店”也可能被过度改写。正式词典应继续存“青煵书店”这个目标拼写，原文只用于候选证据，不自动升级为替换规则。

### 6.4 本地推理不代表不落编辑日志

Talk 在观察、后台处理及保存后记录文本前缀/纠正内容；`AppLogger` 的 info 等级默认可写入 `talk.log`。这是当前实现的可核查行为。SayRel 的研究实验不应顺带复制这种默认原文日志策略；诊断可记录阶段、错误、耗时与版本，不必保存用户聊天片段。[T2][T10]

## 7. “学到后识别更准”的证据要分路线

Talk 曾尝试 Qwen3-ASR 的热词 prefix。当前 `ASRService.buildHotwordPrompt` 直接返回 nil，带 `initialPrompt` 的转写入口也不向模型传该参数；源码注释把原因归为流式 decode 后批量生成的异常。[T5]

维护者在 [issue #3 的更新](https://github.com/platx-ai/Talk/issues/3#issuecomment-4190401963)明确报告此路径已禁用，保留 LLM 润写纠正。issue 初始正文里“Baseline 8/9、Hotword 9/9”是较早的小实验，不能覆盖后续生产反馈，更不能当作当前版本端到端正确率。

但不能因此说 Talk 所有识别路线均不注入词汇：Gemma 一遍式路线 `buildPrompt` 仍会把纠正对加入音频任务 prompt。Apple Speech 的 contextualStrings 则是固定的 Talk/MLX/ASR/LLM 等词，并非自动学习词库。路线之间不能互相代替结论。[T5][T9]

对 SayRel，这一经历支持按实际 provider 和模式验证热词通道，包括实时→final 顺序；不支持“一律不用 ASR 热词”的结论。应分别报告：候选正确、保存成功、请求带词、下一次中文识别改善，以及普通句误改率。

## 8. 已有问题与测试，能证明到哪里

[issue #8](https://github.com/platx-ai/Talk/issues/8)曾报告 LLM 提取不准确。它在 2026-04-11 **已关闭**，维护者[注明通过 `2678bad` 修正](https://github.com/platx-ai/Talk/issues/8#issuecomment-4229329500)：明确原/目标方向、加入三个 few-shot、粒度限制及七组测试。当前源码可核实这些改进。不能把旧问题直接说成当前仍未修复，也不能因关闭就宣称任意中文场景已可靠。

现有 `HotwordExtractionTests` 的边界：[T12]

1. 七组输入包括 skill/SQL、Cloud/Claude Code、OOS/OAuth、多纠正，及标点/口语词/语序负例；不是纯中文稀有店名或人名测试集。
2. 模型未加载会直接 return；CI 结束不等于实际跑过推理质量检查。
3. 正例只检查预期词是否被返回项以子串包含，不拒绝额外误提取，也不严格验证完整边界。负例要求整个结果为空。
4. 汇总写了 70% 阈值，但每项失败还会 `Issue.record`；不能误读为整体测试允许 30% 失败。
5. 当前测试树未找到针对 EditObserver 的完整观察/组词/生命周期回归，不能用提取 prompt 测试替代它。

本轮未运行这些测试，未复现模型故障。上述缺口是基于实际检查条件的静态判断。

## 9. 放进 SayRel 应如何取舍

| 环节 | Talk 提供的参考 | SayRel 当前基础 | 建议 |
| --- | --- | --- | --- |
| 插入后观察 | AX 轮询、稳定去抖 | 插入前快照、核验、同目标、区域前后缀 | 保留 SayRel，不移植 Talk 粗略定位 |
| 中文输入法 | 未检查组词 | marked text、候选撤回；未知状态尚需核实 | 先补可靠观察，1.5 秒仅去抖 |
| 完整词提取 | 独立中文 LLM + 句子上下文 | 短 diff + ICU + 形状规则 | 借鉴任务拆分，模型同时提出目标词与类别 |
| 结果可信度 | JSON 基础长度过滤 | 当前未接语义模型 | 增加来源/范围/版本校验及严格解析 |
| 后台执行 | 内存 FIFO、5 秒检查 | 当前 complete 同步生成建议 | Manager 内异步分析、版本作废、失败状态区分 |
| 词库保存 | 原词→目标词直接 JSON 保存 | 用户确认、SQLite、auto 来源、5 秒撤销 | 保留 SayRel 目标词和确认链路 |
| 下一次生效 | 强制纠正提示；路线不同 | 开录冻结词表，ASR/润写多协议 | 保留既有通道，逐路线端到端验证 |

代码落点已能明确到当前项目，而不是泛泛提出另一个服务：[S1]–[S6]

- `internal/flow/flow.go`：继续由普通口述插入成功入口启动学习。可补充原始 ASR 为辅助证据，比较基准仍是实际插入文本；不把 ASR 与插入文本的差异算成用户纠正。
- `internal/learning/edit_learning.go`：保留区域归因与局部 diff；重新划分硬性安全边界和语义过滤，避免旧中文形状条件挡在模型之前。纯续写不默认触发，词内补全可以作为编辑证据。
- `internal/learning/learning.go`：管理观察版本、异步任务、模型返回校验与建议生命周期。每次文本变化撤回旧未确认建议；晚到结果不得发布。
- `internal/providers`：复用 `CompleteChat` 传输能力，定义独立分析 prompt/解析，不调用普通 `Refine`。现有跨协议接口不统一提供 JSON Schema，因此需程序严格验证，不假设 provider 都支持同样参数。
- `internal/history` 与词典 UI：继续保存用户确认的完整目标词。模型无直接写入权限；保留忽略、撤销和保存失败反馈。

一次模型任务建议输出“目标词、类别、修改前后证据及 edit_id”。类别至少分为名称拼写纠正、新增具体名称、普通表达/事实变化、不确定；目标词必须来自改后相关片段。不要要求模型一定输出词条，也不要用模型自报高置信度代替验证。这个契约是 SayRel 建议，Talk 尚未实现。

## 10. 用实际中文案例判断方案差异

下表是对**应有行为**和源码覆盖的判断，不是已经运行 Talk 得出的结果。

| 用户修改 | SayRel 建议行为 | Talk 当前证据边界 |
| --- | --- | --- |
| 青南书店 → 青煵书店 | 提完整“青煵书店”，确认后保存 | 模型路线可能提取；没有纯中文完整名称测试 |
| 商店 → 青煵书店 | 作为新增具体名称审查，只保存店名 | prompt 只要求 ASR 误听纠正，可能拒绝；不能建立强制映射 |
| 青nan → 青煵 → 青煵书店 | 未提交时等待；继续编辑撤回旧结果 | 无组词检查，第一次稳定后结束，无法保证最终名称 |
| 张宇琪 → 张雨祺 | 可能纠正也可能换人，不确定则暂缓 | 同音类别不证明同一实体 |
| 很好 → 不错、商店 → 超市 | 不学 | prompt 排除措辞，但非充分实测证据 |
| 三点 → 四点、周三 → 周四 | 不学时间/事实变化 | 没有对应回归用例 |
| GPT4o → GPT-4o、飞书ai → 飞书AI | 允许审查完整专名 | 没有一律禁混合字母/数字的规则，但质量尚未验证 |
| 中间插入、重复句首、短句换长名称 | 正确归因，否则放弃 | 定位启发式或粒度提示存在漏取/多取风险 |

## 11. 下一步建议与验证边界

这次研究不足以直接选定某款模型，但足够确定优先实验：用用户实际中文编辑样本，对比“当前规则”“Talk 风格语义提取”“带 edit_id/证据校验的中文提取”。先保存输入/人工标注与匿名合成案例，固定模型版本和 prompt，再比较完整词边界、错误建议与漏学；prompt 样例和验收样例分开。

首批至少覆盖上表与当前设计的 IME/持续编辑/晚到结果案例。模型离线评测和真实 AX 捕获测试分别进行，最后再验收“口述→修改→建议→确认→下一次口述”的完整路径。无需在研究阶段安装 Talk 或修改当前产品来得到这些源码结论。

如果后续实施，推荐先做可替换分析器的离线实验，再决定是否接进 Manager。完全离线可评估已配置的本地模型；远程可复用现有服务商，但编辑片段的发送用途需要明确启用。**本报告没有默认决定上传编辑内容、下载 Qwen，或改变当前候选确认方式。**

## 12. 证据索引

以下源码链接均固定于本报告提交；本地 SayRel 链接指当前工作区，后续修改可能使行号移动。

- [T1：TalkApp 生产接入](https://github.com/platx-ai/Talk/blob/57b86ab8ef941661f597992a84982daea4aa9ed0/Talk/TalkApp.swift#L841-L861)，另见同文件 L91、L425、L1019–1036。
- [T2：EditObserver 全链路](https://github.com/platx-ai/Talk/blob/57b86ab8ef941661f597992a84982daea4aa9ed0/Talk/Data/EditObserver.swift#L60-L351)：启动/停止 L60–103；观察 L116–189；区域定位 L194–265；排队、分析和直接保存 L303–351。
- [T3：LLMService](https://github.com/platx-ai/Talk/blob/57b86ab8ef941661f597992a84982daea4aa9ed0/Talk/LLM/LLMService.swift#L311-L415)：中文任务、会话和解析；强制纠正提示见同文件 L202–207、L234–237。
- [T4：VocabularyManager](https://github.com/platx-ai/Talk/blob/57b86ab8ef941661f597992a84982daea4aa9ed0/Talk/Data/VocabularyManager.swift#L17-L54)：路径/保存；历史 LCS 路径 L94–149；高频筛选 L137–143；直接添加 L229–240；删除 L251–254。
- [T5：ASRService 禁用热词 prompt](https://github.com/platx-ai/Talk/blob/57b86ab8ef941661f597992a84982daea4aa9ed0/Talk/ASR/ASRService.swift#L302-L328)。
- [T6：胶囊通知](https://github.com/platx-ai/Talk/blob/57b86ab8ef941661f597992a84982daea4aa9ed0/Talk/UI/LocalTypeMenuBar.swift#L154-L256)。
- [T7：VocabularyItem 数据关系](https://github.com/platx-ai/Talk/blob/57b86ab8ef941661f597992a84982daea4aa9ed0/Talk/Models/VocabularyItem.swift#L10-L37)。
- [T8：AppSettings 默认值](https://github.com/platx-ai/Talk/blob/57b86ab8ef941661f597992a84982daea4aa9ed0/Talk/Models/AppSettings.swift#L290)，自动学习见 L340、L549，模型选择见 L389–408、L514–517。
- [T9：Gemma 一遍式词库 prompt](https://github.com/platx-ai/Talk/blob/57b86ab8ef941661f597992a84982daea4aa9ed0/Talk/ASR/Gemma4ASREngine.swift#L40-L72)；[Apple Speech contextualStrings](https://github.com/platx-ai/Talk/blob/57b86ab8ef941661f597992a84982daea4aa9ed0/Talk/ASR/AppleSpeechService.swift)。
- [T10：日志写盘](https://github.com/platx-ai/Talk/blob/57b86ab8ef941661f597992a84982daea4aa9ed0/Talk/Utils/Logger.swift#L78-L99)。
- [T11：MIT License](https://github.com/platx-ai/Talk/blob/57b86ab8ef941661f597992a84982daea4aa9ed0/LICENSE)。
- [T12：HotwordExtractionTests](https://github.com/platx-ai/Talk/blob/57b86ab8ef941661f597992a84982daea4aa9ed0/TalkTests/HotwordExtractionTests.swift#L25-L131)。
- S1：[SayRel 学习 Manager](../internal/learning/learning.go)，L148 起输入、L167 起追踪、L322 起候选、L434 保存及撤销。
- S2：[SayRel 编辑区域与词形规则](../internal/learning/edit_learning.go)，L32 起区域、L62 起词汇提取。
- S3：[SayRel 原生 marked text 读取](../native/swift/InputHelper.swift)，L185–193。
- S4：[SayRel flow](../internal/flow/flow.go)，L242 起冻结词表、L687–710 插入后接入。
- S5：[SayRel 模型协议入口](../internal/providers/chat.go)，L49 起 `CompleteChat`。
- S6：[SayRel 中文输入与继续编辑测试](../internal/learning/composition_test.go)。
