# 同类产品自动词典学习：技术文档与公开实现调研

日期：2026-11-07。范围：macOS 产品的 auto-added、auto-learn、learn from corrections，以及相邻但机制不同的词汇积累。**只提供外部实现证据和可讨论机制，不是 SayRel 修改方案，不授权修改产品。** Typeless 2.10.0 仍是本项目产品基准；其他产品只作为技术参考。

关联：[持续讨论与历史方案](auto-dictionary-solution-research.md)、[本地参考包核查](reference-auto-learning-research.md)。本轮独立搜索互联网资料、读取官方文档和固定提交源码，没有使用本地逆向材料替代公开技术文档，也没有运行这些产品。

用户后续指定的 Talk 已另做[专项源码深读](talk-auto-learning-source-review.md)，避免把其中文 LLM 提取与本表中的英文规则/替换词条机制混为一谈。固定提交、维护者已关闭问题及当前 ASR 热词禁用情况均在专项报告列出。

2026-11-08 补充 [LiquidType 专项](liquidtype-auto-learning-source-review.md)：有目标词提取、字符级来源校验及撤销抑制；另核查未合并的中文词边界 PR 并运行纯函数。Jev 是原文直出的决策通道，不是自动词汇提取器，见 [Jev 专项](liquidtype-jev-source-review.md)。

## 1. 最值得阅读的资料

| 产品 | 本轮核实的资料 | 学习对象 | 最值得参考的部分 | 主要边界 |
| --- | --- | --- | --- | --- |
| VoiceInk | 官方功能文档、公开 Swift 实现 | 用户编辑产生的 Word Replacements；官方明确不是 Vocabulary 自动添加 | 最终快照、局部候选、规则/AI 审查、ID 校验、待审队列、持久拒绝 | AI prompt 明确面向英文，不能直接套中文 |
| TypeWhisper | 官方 macOS 文档、公开 Swift 源码及测试 | 单个明确词语替换，自动保存 Dictionary Correction | 提交信号、取消、同目标归因、重复证据、失败诊断及测试 | 高置信度提取按空白分词；未证明中文未知专名可正确拆分 |
| SaidDone | README、公开 Swift 源码及测试 | 英文/拉丁专名等替换 | 小型会话追踪器，代码短且便于理解 | 首次读取要求插入文字位于输入框末尾；自动提取使用拉丁正则 |
| Wispr Flow | 官方词典文档 | 自动学习目标词；另有用户显式创建的纠错条目 | 自动学习开关、删除后不再自动加入、词汇与替换的区别 | 未找到公开的完整捕获与分类技术实现 |
| Seam | 厂商自己的功能说明 | 一对一词语替换 | 单字段、本机比较、立即否决及拒绝记录 | 属官方行为自述，没有公开源码证明全部实现细节 |
| Veery | README、Python learner 及测试 | 重新口述提供的纠正短语 | 证据计数、pending/active、写入失败保留证据 | 检查的 learner 入口是 re-dictation，不是完整 AX 编辑追踪；空白分词与英语拼音骨架不能直接用于中文 |
| Megaphone | README、Swift DictionaryStore 与生产调用 | 从成功口述的识别文本提术语并累计 | 每次调用去重、建议/启用/拒绝状态及容量管理 | 不是从“用户修改前后”纠错学习；会重复观察同一错误转写 |
| Willow Voice | 官方文章 | 声称从用户纠正学习名称、术语 | 产品行为补充 | 本轮仅找到产品描述，没有足够技术细节 |

研究优先顺序可按问题选择：**学习判定读 VoiceInk；捕获、提交与回归测试读 TypeWhisper；理解小型追踪器读 SaidDone；反学习行为读 Wispr Flow / Seam。** 这是资料阅读顺序，不是指定采用哪套实现。

## 2. VoiceInk：规则提案与受约束的 AI 审查

### 文档入口

[Dictionary Auto Learn 官方文档](https://tryvoiceink.com/docs/auto-learn-dictionary)。此前抓取已经发现该资料，本轮补查其捕获、生命周期、队列与拒绝实现。

官方说明：

- Local Auto-Learn 在 Mac 本机用规则判断，无 AI 请求，默认一次纠正可以建议，可选择两次或三次。
- AI review 通过所选 provider/model 检查可复用性。Automatic 在后台审查并显示待确认建议；Manual 在用户点击 Review 后直接保存 AI 通过的替换。因此“自动审查”和“自动落库”不是同一个概念。
- 离开字段、新录音、60 秒观察结束时检查编辑。审查失败保留待审纠正，修复后重试，不自动切换成本地规则。
- Add Correction / Dismiss；忽略或 10 秒未响应会拒绝对应纠正，不再建议。
- 学到的是 Word Replacements，不是 Vocabulary。不能把其数据关系原样等同于 Typeless 的目标词条。

### 固定提交与源码

读取提交：`4bc74caddfad6fdfab71e5957451b83b33c1a2c5`。

- [AutoLearnService.swift](https://github.com/Beingpax/VoiceInk/blob/4bc74caddfad6fdfab71e5957451b83b33c1a2c5/VoiceInk/Features/Dictionary/AutoLearn/AutoLearnService.swift)：`pasteDidFinish` 在粘贴后异步开始，`lifecycleGeneration`、`snapshotCancellationGeneration`、token 防止旧任务回写；新录音结束旧观察，关闭/退出清理；最终快照进入后续处理。
- [AutoLearnFocusObserver.swift](https://github.com/Beingpax/VoiceInk/blob/4bc74caddfad6fdfab71e5957451b83b33c1a2c5/VoiceInk/Features/Dictionary/AutoLearn/AutoLearnFocusObserver.swift)：AXObserver 订阅的是焦点元素、窗口及应用失活通知。**不能因为存在 AXObserver 就说它依靠每个文本变化通知持续学习。**
- [AutoLearnAXRuntime.swift](https://github.com/Beingpax/VoiceInk/blob/4bc74caddfad6fdfab71e5957451b83b33c1a2c5/VoiceInk/Features/Dictionary/AutoLearn/AutoLearnAXRuntime.swift)：捕获粘贴目标、核验范围、最终读取旧目标并生成快照。范围处理使用 UTF-16/NSRange。
- [CorrectionDiffEngine.swift](https://github.com/Beingpax/VoiceInk/blob/4bc74caddfad6fdfab71e5957451b83b33c1a2c5/VoiceInk/Features/Dictionary/AutoLearn/CorrectionDiffEngine.swift)：把替换编辑块提成候选，构造局部片段，限制大小并去重。不能简单把整句交模型自由生成词条。
- [AutoLearnAIReviewer.swift](https://github.com/Beingpax/VoiceInk/blob/4bc74caddfad6fdfab71e5957451b83b33c1a2c5/VoiceInk/Features/Dictionary/AutoLearn/AutoLearnAIReviewer.swift)：固定候选 ID、source、target；模型返回 `reusable / specific / uncertain`。返回条数、ID 集合必须与输入对应；未知/重复 ID 等被拒绝；只有 reusable 变成决策，目标文字从原候选取。
- [AutoLearnLocalReviewer.swift](https://github.com/Beingpax/VoiceInk/blob/4bc74caddfad6fdfab71e5957451b83b33c1a2c5/VoiceInk/Features/Dictionary/AutoLearn/AutoLearnLocalReviewer.swift)：规则限制词数、字符并过滤功能词、屈折变化等。
- [AutoLearnPendingQueue.swift](https://github.com/Beingpax/VoiceInk/blob/4bc74caddfad6fdfab71e5957451b83b33c1a2c5/VoiceInk/Features/Dictionary/AutoLearn/AutoLearnPendingQueue.swift)：独立待审队列。
- [AutoLearnReviewProposalStore.swift](https://github.com/Beingpax/VoiceInk/blob/4bc74caddfad6fdfab71e5957451b83b33c1a2c5/VoiceInk/Features/Dictionary/AutoLearn/AutoLearnReviewProposalStore.swift)：累计提案与被忽略的纠正对，拒绝集合保存在 `auto-learn-dismissed-corrections.json`；保存异常有状态恢复逻辑。
- [AutoLearnTypes.swift](https://github.com/Beingpax/VoiceInk/blob/4bc74caddfad6fdfab71e5957451b83b33c1a2c5/VoiceInk/Features/Dictionary/AutoLearn/AutoLearnTypes.swift)：可见该提交的 60 秒观察、120ms 粘贴核验延迟、250ms 焦点宽限、每次最多 3 个建议等参数。

这些参数只是该提交选择，不能迁移为 SayRel 默认值。

最关键的语义约束来自 prompt：同一人物、地点、组织、产品或专业术语的识别/拼写修复可以复用；不同实体、事实变化、语法变化、同义替换应拒绝；无法确定身份返回 uncertain。**prompt 明确写的是 English。** 这套判定也不会自然覆盖“普通地点描述 → 新店名”这种新增词汇任务。

## 3. TypeWhisper：把“完成编辑”作为独立工程问题

### 官方行为

[macOS Features / Learn from Corrections](https://www.typewhisper.com/en/docs/mac/features/#automatic-correction-learning)：插入第三方应用后，通过 Accessibility 短暂观察；只对一个高置信度词语替换保存 Dictionary Correction；跳过句子重写、删除和歧义修改；提供已保存提示及 Undo。没有提示可能是未发现可学习修改，也可能是目标应用无法可靠暴露文本。

文档区分：Custom Terms 在引擎支持时进入识别提示；Dictionary Corrections 在转写后应用。该区别对理解 auto-added 很重要。

### 固定提交和可验证逻辑

读取提交：`c8fe66dee3eb29af7899b54151d9ba17656bcc24`。

[TargetAppCorrectionLearningService.swift](https://github.com/TypeWhisper/typewhisper-mac/blob/c8fe66dee3eb29af7899b54151d9ba17656bcc24/TypeWhisper/Services/TargetAppCorrectionLearningService.swift)：

- 基于插入基线进行追踪，默认轮询计划为第 1–30 秒。
- Return、Keypad Enter、Tab、焦点变化和应用变化作为 commit signal。**若只有超时没有提交信号，返回 `noCommitBeforeTimeout`，不学习。**
- 使用 attempt ID 记录当前尝试，检查任务取消并区分不同失败结果；读不到快照时区分焦点相同、不同和未知。attempt ID 本身不能当作“已完整防止并发旧结果回写”的证据，调用方取消仍需单独核对。
- 候选随着最新文本刷新；恢复原文会清空旧候选。提交时才走学习判断。
- 前后公共部分定位修改范围，再判断变化是否位于本次插入内容内并扩张到 token 边界。
- 重复门槛可选 1、2、3、5；pending 使用词对 SHA-256 摘要作为键，计数有 30 天生命周期和 500 项限制；成功被词典接受后才清计数。摘要键不是对低熵词汇的强保密保证。
- 结果包括 `unsupportedTextObservation / noEdit / ambiguousEdit / noCommitBeforeTimeout / duplicateCorrection / awaitingRepeat / cancelled / failed / learned`，比笼统“没建议”更可诊断。

[TextDiffService.swift](https://github.com/TypeWhisper/typewhisper-mac/blob/c8fe66dee3eb29af7899b54151d9ba17656bcc24/TypeWhisper/Services/TextDiffService.swift)：高置信度入口要求前后 token 数相同、只改变一个 token；排除纯标点、仅大小写及数字对数字变化。这里的 token 按空白分隔，**不是中文分词器**。无空白中文句子可能整体成为一个 token，不能据“单 token”宣称已经提取到单个中文词。它的通用 word diff 还提供计算量上限及取消检查，可作为性能机制参考。

[TextInsertionService.swift](https://github.com/TypeWhisper/typewhisper-mac/blob/c8fe66dee3eb29af7899b54151d9ba17656bcc24/TypeWhisper/Services/TextInsertionService.swift)与相关测试还处理 Chromium/Electron 的 AX 暴露能力，如 `AXManualAccessibility / AXEnhancedUserInterface`。这是特定应用适配，修改其他应用的 AX 开关需要单独核实契约、生命周期和恢复；不是默认适用于所有应用的建议。

### 测试资料的价值

[TargetAppCorrectionLearningServiceTests.swift](https://github.com/TypeWhisper/typewhisper-mac/blob/c8fe66dee3eb29af7899b54151d9ba17656bcc24/TypeWhisperTests/TargetAppCorrectionLearningServiceTests.swift)有以下具体场景：

- 有提交信号才学习、超时不学习；
- 短暂读取失败、焦点比较不可用、候选后失去可读性；
- 提交前撤回修改，旧建议清除；
- 任务取消后不继续学习；
- 重复门槛及写入失败后保留观察；
- 只保存无正文的诊断快照；
- Electron/Chromium AX 开关的归属和恢复。

[TextDiffServiceTests.swift](https://github.com/TypeWhisper/typewhisper-mac/blob/c8fe66dee3eb29af7899b54151d9ba17656bcc24/TypeWhisperTests/TextDiffServiceTests.swift)覆盖数字修改、歧义修改、计算预算与取消。

这批资料的主要价值是工程状态与反例，不是已验证的中文模型方案。本轮没有运行这些测试，也没有验证真实中文输入法 Enter 提交与消息发送的区分。

## 4. SaidDone：短小的本机追踪实现，以及明确的语言限制

提交：`825db3c4a42025e1235f1d237624a9a9440cefc8`。

[README](https://github.com/Chaoqi31/saiddone/blob/825db3c4a42025e1235f1d237624a9a9440cefc8/README.md)声称修正插入文本后会学习，且只在刚输入的字段观察 20 秒。

[CorrectionWatcher.swift](https://github.com/Chaoqi31/saiddone/blob/825db3c4a42025e1235f1d237624a9a9440cefc8/Sources/SaidDoneApp/Output/CorrectionWatcher.swift)实现非常短：

1. 粘贴后保存目标 AXUIElement、插入文本和时间。
2. 每 1.5 秒轮询，整个窗口 20 秒；编辑稳定约 2 秒则结束并分析。
3. 首次读取要求字段以插入文本结尾，捕获其前缀；前缀不再匹配则不能提取。
4. 切换字段时根据上次读到的旧字段内容收尾，然后停止。
5. 输出 `Lexicon.corrections` 的词对，只保留词对而不是字段全文。

[Lexicon.swift](https://github.com/Chaoqi31/saiddone/blob/825db3c4a42025e1235f1d237624a9a9440cefc8/Sources/SaidDoneCore/Lexicon.swift)自动提取入口 `corrections` 使用 `[A-Za-z][A-Za-z0-9.+#-]*` 提取拉丁词，比较移除/新增集合；等量且最多五个时配对，偏向包含大写或数字的目标词，并另处理大小写纠正。

局限明确：中途插入的 suffix、重复词、词序改变、无空白中文专名和输入法中间状态都不能从这段代码得到充分保障。手动词典或提示有中文支持，不等于自动提取支持中文。这是阅读成本很低的概念参考，不是本项目应直接采用的算法。

## 5. Wispr Flow：官方详细行为，算法仍不可见

[Teach Flow your words with the dictionary](https://docs.wisprflow.ai/articles/4052411709-teach-flow-your-words-with-the-dictionary)为本轮最有价值的闭源产品文档。

明确描述：

- Mac/Windows 开启 auto-learn words 并修改口述文字时，才会自动学词；不是所有纠正都会成为词条，通知可批量显示。
- 自动学到的词条可以编辑、删除。**桌面删除词条后，自动学习不会重新加入，需要时手动添加。**
- 词典目标词与显式“Correct a misspelling”是不同能力。普通词条可以升级携带纠错形式；这不能反推所有自动学词都会创建字面替换。
- 显式 correction 的后续应用是整词、大小写无关、长短语优先，替换结果保留保存的拼写；文档特别说 literal、not language-aware。

适合参考的是关闭、删除及重新学习的产品语义。这里没有公开如何锁定编辑区域、怎样识别专名或服务端如何筛选；因此不能把某个次数阈值或分类算法归到 Flow 名下。本项目本地解包所得的云筛选协议仍是另一类证据，见旧核查文档。

## 6. Seam：厂商明确给出捕获与拒绝边界

[厂商文章 / The Dictionary That Writes Itself](https://getseam.app/blog/best-mac-transcription-app)：

- 比较刚口述输入的字段与插入文字，只在本机进行；自述保留词对，丢弃其余字段内容。
- 只学习 one-for-one swaps，跳过插入、删除和重写。
- 新词对有 3 秒否决入口，点击 X 删除并 blocklist，避免重复学习。

这是比单纯“越用越懂你”更具体的产品说明，但没有源码或技术设计文档支持其所有内部实现。本轮未查得编辑完成时机、中文分词、IME 状态、置信判定及词典注入协议。其文章对其他产品的比较也不能代替各产品官方资料，例如其对 VoiceInk 的概括未反映本轮可见 Auto Learn 文档。

## 7. 相邻机制：Veery 和 Megaphone 不应混作同一闭环

### Veery：重新口述与重复证据

提交：`0d6b900b1e09d62e34d44cebf33acf4a447fcfb4`。

[README](https://github.com/andyhcwang/veery/blob/0d6b900b1e09d62e34d44cebf33acf4a447fcfb4/README.md)、[learner.py](https://github.com/andyhcwang/veery/blob/0d6b900b1e09d62e34d44cebf33acf4a447fcfb4/src/veery/learner.py)、[tests](https://github.com/andyhcwang/veery/blob/0d6b900b1e09d62e34d44cebf33acf4a447fcfb4/tests/test_learner.py)。

所读 learner 的任务是 re-dictation：接收之前完整转写与用户重新口述的纠正短语，在原文按空白词滑窗，用 RapidFuzz 找最相似旧片段，再累计 `(variant, canonical)`；达到配置门槛后从 pending 升级到 `learned.yaml` 的 terms。README 示例门槛为 3。

有价值的是失败处理：文件无法读取不覆盖旧词库；升级写入失败不宣称已学习，保留 pending 供重试。这个模块不是“任意外部应用手动编辑追踪”的完整实现，README 的更宽描述不能替代调用链核查。项目的 phonetic matching 使用辅音骨架示例，不是汉语拼音算法；其 <1ms 等自报性能未在本轮复测。

### Megaphone：反复观察术语，不是观察用户纠错

提交：`5a9136b3ac8c766e24a5d79ac056df4d427968f1`。

[DictionaryStore.swift](https://github.com/Kuberwastaken/megaphone/blob/5a9136b3ac8c766e24a5d79ac056df4d427968f1/Sources/DictionaryStore.swift)定义 `suggested / active / rejected`，一个候选每次 observe 调用只计一次，达到 3 次后启用，拒绝项不继续激活；有词条和建议容量限制。

[AppState.swift](https://github.com/Kuberwastaken/megaphone/blob/5a9136b3ac8c766e24a5d79ac056df4d427968f1/Sources/AppState.swift)调用点直接使用 `DictionaryTermLearner.candidates(from: trimmedFinalTranscript)`。提取偏向缩写、内部大写、数字、技术分隔符和句中大写名字。

因此这里的“3 次”指重复观察转写候选，**不是用户独立纠正三次**；不能把它用来证明三次纠错阈值更好。中文没有大小写，该启发式也不天然覆盖中文名词。适合作为状态管理参考，不作为纠错证据模型。

## 8. 其他来源与未找到的内容

- [Willow 官方文章](https://willowvoice.com/blog/ai-voice-dictation-wordpress)明确说 Auto-Dictionary 从口述后修正学习产品名称与术语，未来使用偏好拼写。但本轮没有找到公开的 AX 捕获、候选算法、模型 prompt、拒绝表或测试实现。文章的性能数字未作为技术证据使用。
- [闪电说官方发布仓库](https://github.com/shandianshuo/shandianshuo-releases)介绍本地知识库与词典，但本轮搜索未找到足够公开技术文档恢复纠错学习具体算法。现有本地逆向材料保留为单独证据，不包装成官方工程说明。
- 本轮对 Superwhisper 的搜索不足以确认公开的“从用户手动编辑自动学习”闭环；手动 vocabulary/replacements 不能自动算作 auto-added。
- 搜索结果中 xhisper 有类似描述，但未取得足够一致的仓库接口资料，本轮不据摘要推断其实现。

“本轮未找到”仅说明这次检索覆盖，不代表这些产品一定没有该能力或资料。

## 9. 对后续讨论真正有帮助的技术问题

以下是由外部证据整理的问题，不是项目实施决定：

1. **学习对象是什么？** 目标词、可复用替换对、还是转写中的高频术语，应分别建模和评估。
2. **什么时候有足够证据？** 稳定等待、提交信号、离开字段和最后快照各有漏学/误学边界。中文 IME 提交不等于用户接受或发送消息。
3. **中文完整词边界如何核实？** 上述开源候选实现多数依赖英文或空白分词；目前仍缺少可直接证明中文未知专名提取可靠的完整样本。
4. **如何避免旧任务污染？** VoiceInk 的 generation/token、TypeWhisper 的 attempt/cancellation 与最新候选刷新，提供了可讨论的机制证据。
5. **如何记住不该再学的词？** 临时忽略、持久拒绝词对、删除词条禁止重加，不是同一种操作。
6. **如何知道没有建议的原因？** 应区分捕获不支持、未修改、不确定、等待重复、无完成信号、任务取消、模型/写入失败。TypeWhisper 的枚举与测试给了具体样本。
7. **后续识别如何使用？** 目标词提示与字面替换的副作用不同，不能把一个产品的 replacement 策略直接用于本项目个人词表。

下一轮若进入项目取舍，应逐项映射到当前 Go/Swift 接口、持久化、服务商能力和中文输入法问题，再判断是否需要改动。旧方案和本轮参考均不直接转化为代码任务。

## 10. 采集与验证记录

- 普通网络搜索及官方页面读取使用 Firecrawl；公开源码通过 GitHub API 定位树与提交，再从固定 commit 的 raw 地址读取，避免只看搜索摘要。
- 搜索覆盖自动词典学习、macOS 纠错追踪、VoiceInk、TypeWhisper、SaidDone、Wispr Flow、Seam、Veery、Megaphone、Willow、Superwhisper 和闪电说等。
- 原始页面、查询结果及固定源码快照在忽略提交的 `.firecrawl/auto-added-*`；VoiceInk 固定提交的此前源码还在 `.firecrawl/auto-dict-voiceink-*`。
- 本轮只读源码/测试和文档；没有启动第三方 App、运行其测试或模型，没有实机验证准确率、延迟或中文输入法兼容性。
- 仓库 API 识别 TypeWhisper 为 GPL-3.0、SaidDone/Veery/Megaphone 为 MIT。这里只研究机制；实际复制源码前需核对文件与完整许可。其他项目许可本轮没有逐一完成审查。
- 本轮只更新研究 Markdown 与目录入口；没有修改 Go、Swift、UI、设置、模型或词典数据。
