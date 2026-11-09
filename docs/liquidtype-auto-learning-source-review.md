# LiquidType：编辑学习、中文词边界与 Jev 的源码核查

日期：2026-11-08。状态：研究与讨论稿，不是实施规格。本轮只增加研究文档；未修改 SayRel 产品代码、原生接口、配置或词典，未安装/启动 LiquidType，未调用其云端模型或 Jev。另在临时目录运行了提取出的纯函数，范围及结果单列。

项目：[LuliYanng/LiquidType](https://github.com/LuliYanng/LiquidType)。固定 main 提交：**`f74e168dd05d411ccf09d9f8b1314e85c9135fb5`**。查询时最新 release 为 `v0.2.0`，发布于 2026-09-29；本文分析固定源码，不宣称核验了发布二进制。仓库 MIT 许可，若后续实质复制源码需保留许可声明。

关联：[Talk 源码报告](talk-auto-learning-source-review.md)、[当前 SayRel 中文设计](chinese-dictionary-project-design.md)、[同类产品研究](auto-added-products-implementation-research.md)、[Jev 专项核查](liquidtype-jev-source-review.md)。产品基准仍是 Typeless 2.10.0，外部项目只用于工程取舍讨论。

## 1. 结论

**LiquidType 比 Talk 更值得参考的部分，是“有归因地追踪一段口述的最终修改 → 模型提目标词 → 字符差异核验 → 保存目标词 → 撤销并抑制再次学习”。** 其中，候选与实际修改的关联检查、目标词而非强制替换对、光标/焦点结束信号，都能为当前方案提供具体参考。

它仍未完整解决中文场景：main 没有读取输入法 marked text；段尾纯中文补全可能被裁掉；模型返回单字没有自动补完整词；异步响应缺少开关及版本复核。它把同音/近音拼写纠正作为学习对象，**不天然覆盖“商店 → 青煵书店”这种新增具体名称**。

你提到的 **Jev 是另一条“判断识别原文能否直接输出”的云端快速决策路线**，不参与本项目的热词提取。它与润写并行竞速，主要降低等待时间，当前实现不会因此节省已经发起的润写请求。两项能力不能混成“Jev 自动学词”。

## 2. 自动学习实际链路

生产入口是 `AppDelegate.finishSession`：最终文字写入流程结束后，调用 `HotwordLearner.track(inserted:in:)`。开始下一次口述时，先 `stop(reason: "next dictation")`，结束上一段观察并评估最后捕获的内容。[L1][L2]

```text
最终文本写入目标应用
  → 0.35s 后启动，最多 5 次尝试读取输入框及定位原插入文本
  → 保存 AX 元素、插入文本、前后各约 24 UTF-16 单位锚点和位置
  → 每 0.5s 追踪锚点之间的文本、光标/选区、应用及焦点
  → 结束观察，取最后一次 core（口述对应部分）
  → 一个独立词汇提取 prompt，复用当前润写模型的请求传输
  → 解析目标词数组，检查词是否与实际编辑有关
  → 去重、检查拒绝记录，直接保存目标词
  → 通知可撤销；撤销加入拒绝表
  → 后续新录音将词表传给 ASR
```

学习默认关闭，除非用户开关开启，或未保存开关且环境变量 `VT_LEARN_HOTWORDS=1`。README 明确说明会读回输入框，并把编辑前后片段交给润写所用 LLM。这是远程分析能力，不是离线规则学习。[L3][L4]

注意：比较基准是最终插入文本，可能经过润写或由 Jev 选择原文直接输出；不是音频正确答案。用户修改也可能是内容变化，不能因有 diff 就断言 ASR 识别错了。

## 3. 捕获有哪些可借鉴的改进

### 3.1 真正接入前后锚点，并尝试核实插入

启动时读取目标应用的焦点元素，排除 secure text field，限制控件至 20,000 UTF-16 单位。先检查光标前是否正好是插入文本，否则找光标附近/全文中倒序的精确匹配；找不到会重试，最终放弃。找到后才保存前后锚点。锚点切口会按组合字符边界调整，避免切断 emoji。[L2：L98–162]

这比 Talk 的“控件够短就取全文”有更具体的插入证据。局限是它在插入后才定位，用户在首个成功快照前已经改了字就可能匹配失败；多处相同文字也不能保证定位唯一。

`locate` 按前后锚点重新找区域，在重复锚点中选择离上次位置最近的匹配。这比固定取首个锚点更有参考价值，但“最近”仍是启发式，不等于无歧义。首部/尾部锚点为空时区域可能包含新续写；后续 `dictatedSpan` 再尝试排除。[L2：L281–317]

### 3.2 不把第一次短暂停顿当作完成

每次轮询更新最后文本、口述 core、光标/选区；在文本与前次相同时，再检查：切换前台应用、切换输入框、光标确实离开口述范围。首次无法证明光标曾在口述内部时，不信任它的离开判断。控件清空、段落消失、新口述也会结束。[L2：L165–229]

兜底参数为：曾看到光标在口述内部，最后编辑后 15 秒；否则 6 秒；单次观察总计最多 45 秒。**这些只是项目参数，不是中文输入法可靠提交的证明**。文件开头注释称组词不算完成，但实际代码并未读取 marked text，也没有独立组词判断；不要用注释替代实现证据。

因此它比 Talk 的首次 1.5 秒稳定就终止更接近“等用户修改完成”，但不能承诺用户长时间停在半成品拼音时绝不提取。结束发生在超时、失焦、读取失败等路径时，会评估最后缓存的 core，未标注那份快照是否可能处于组词中。

### 3.3 区分口述修改与后来续写

`dictatedSpan` 按 UTF-16 差异寻找原口述保留的首尾，再包含两端有删除对应的替换段。拉丁字母/数字连续补全允许延伸，例如 `Com → ComfyUI`；纯中文段尾追加不直接延伸，作者解释是无法靠空格区分“词内补全”和“用户下一句”。[L2：L231–266]

这个取舍能排除“改完一段再正常续写”的无关内容，但也会漏掉“原文已是青煵，用户只补书店”。这是中文词边界和编辑归因问题；延长观察时间、换更强模型均不能恢复已经被送模前裁掉的文本。

## 4. 模型做什么，程序验证什么

### 4.1 提取任务与普通润写分开

`evaluate` 使用独立 `HotwordLearner.prompt`，仅复用 `Polisher.request` 的网络传输；没有把普通润写规则套到学习任务上。输入 `<before>` / `<after>`，超时 15 秒。请求走当前选择的 OpenRouter 或 DashScope 模型，一次请求只带当前 system/user 消息，没有历史聊天。[L2：L330–350][L5：L185–258]

prompt 虽为英文，但有明确中文样例：`派普凯特 → Pipecat` 是术语纠正；`三点 → 四点`、`做的 → 做得` 返回空。只要与读音相同/近似、属于专名/品牌/技术词，才提取改后目标拼写；新增内容、普通词修正、语法和事实变化排除。[L2：L399–416]

这比 Talk 的示例更直接涉及中文负例，但仍不足以证明模型能判断“同音人名是修正还是换了个人”，也没有要求不确定时返回独立类别。

### 4.2 `typedOver` 是本轮最值得参考的程序方法

模型输出字符串数组后，程序要求：长度不超过 40 个 Swift Character；原文没有同一目标字符串；`typedOver` 成立。

`typedOver` 用 Character 差异映射新增位置及删除在新文中的落点，再在改后文本中查找词条的精确连续出现。主要接受：[L2：L353–389]

- 目标词内有部分保留、部分新增，例如姓名修改一个字。
- 目标词全为新增，但所在新增连续段边缘/内部有删除证据，例如整词替换。
- 目标词没有新增，但内部删了字符，例如 `Hugging Face → HuggingFace`。

这样模型凭空造词、只提未改上下文里的词、许多单纯续写词，都能被挡住。它比 Talk 仅验证 JSON 长度多了真实来源约束；也能处理当前 SayRel “必须紧邻删除+新增”之外的一些纯删除和词内补全。

但它证明的是“词与某个差异有关”，不是“值得长期保存”：`三点 → 四点`、`商店 → 青煵书店` 和 `青南书店 → 青nan书店` 的相关目标均可能通过字符检查。是否同一实体、是否半成品、是否拼写修复，仍不能交给这个函数证明。重复词的位置也没有返回给上层，可能和另一处同名改动发生关联。

另一个保守限制是 `!a.contains(term)`：若同一目标词在原文另一处已出现，这次修正即使真实也被排除。解析器从首 `[` 到末 `]` 取数组，非字符串项会丢弃，没有严格 schema、最大返回条数或 edit_id 契约。[L2：L339–341、L392–396]

### 4.3 后台生命周期仍缺一段

关闭学习会取消观察和待启动的观察任务，但发出的 URLSession 学习请求没有暴露取消句柄。模型响应回调未再次检查 `learnHotwords`、观察 revision、配置代次；所以请求在途时关开关，旧结果仍可能被添加。这是回调代码缺少检查导致的静态结论，不是已跑出的用户故障。[L2：L79–85、L330–350][L5]

每段结束才发一次请求可以减少逐字分析，但多个段落可有多个在途请求。没有统一队列、重试、持久 pending 或结果状态区分：网络失败直接结束。复用传输合理，仍需在 SayRel Manager 中实现任务状态和晚到结果作废。

## 5. 保存、撤销及再次使用

它保存的是目标词字符串，不保存 Talk 式“原错误词 → 强制替换目标”。这更贴近 SayRel 的目标词典，也适合避免把普通“商店”永久替成某一家店名。

- 词表放在 UserDefaults 的 `learnedHotwords`，手动与自动共用，容量 80，超出淘汰最早词；环境变量词表独立保留。没有单词手动/自动来源字段。[L3：L166–219]
- 先直接入库，再弹通知，没有候选确认。通知约 4–6 秒，鼠标悬停暂停消失，提供可点击撤销。[L6]
- 通知撤销会删除词，并将词放入持久拒绝列表，最多保留最近 200 项；自动添加跳过它，手动添加会清除对应拒绝状态。**普通面板删除只移除词，不加拒绝记录**；不能宣称所有删除都会阻止再次学习。[L3：L182–219][L1：L23–31]
- 当前新录音创建 ASR 引擎时读取词表：Qwen 走 `parameters.vocabulary`，Cartesia 走 `keyterm`。这是真实生产接入，不只是词典 UI。[L7][L8]
- Qwen 最多 50 个词用权重 50，其余降至 5；环境词优先、学习词新近优先。权重选择来源于作者记录的小实验，不能当成所有 Qwen 型号或 SayRel provider 的通用默认值。Cartesia 截到前 100 词，并有 1200 Character 预算。[L3：L222–254][L8]

普通 `Polisher.polish` 未加入该词库作为纠正提示。因此 LiquidType 的路线主要把目标词反馈 ASR，而 Talk 当前 Qwen 路线主要依赖润写；二者不能混称同一种热词应用机制。源码接入只能证明请求带词，不能证明任何词下次“一定识别对”。

日志会记录最终 core、模型响应和学习词到 `~/Library/Logs/LiquidType.log`。研究参考时应区分“词库持久化”与“原编辑片段日志落盘”，不要自动复制原文日志。[L2：L73、L348][L9]

## 6. 中文补词 PR：相关，但尚未合并

发现开放的 [PR #1：Learn: grow a one-character Chinese fix to the whole word](https://github.com/LuliYanng/LiquidType/pull/1)。查询时 `state=open`、`merged=false`；main 树没有 `CJKWord.swift`。**下面是贡献者分支提案，不是当前主线功能。**

固定 PR head：`fcfc17a13c8dd6d89ed8c7d1b0c771ac087aa5f8`，仓库 `Anson-gzy/LiquidType`。[CJKWord.swift 固定源码](https://github.com/Anson-gzy/LiquidType/blob/fcfc17a13c8dd6d89ed8c7d1b0c771ac087aa5f8/Sources/LiquidType/CJKWord.swift)。

提案位于模型返回之后、`typedOver` 之前：先将短中文结果扩词。它用 `NLTagger.nameType + joinNames` 找人名；若没找到，用 CFStringTokenizer 的相邻单字词扩边，再去掉两侧常见助词/动词，最终只接受最多四个汉字。已有四字以上、混合文字/英文结果不扩。

贡献者正文明确尚未真实口述验收。它承认模型可能只回“辰”，需要恢复“陈辰”；这直接说明“LLM 提词”不自然等于“完整中文词”。但四字上限、人名偏向、首次同词出现位置及分词启发式仍限制它，不适合作为 SayRel 唯一边界裁决。

## 7. 本轮实际运行的纯函数验证

环境：本机 macOS 27.2（26B123）、Apple Swift 6.4.2。执行方式：从固定 main 原样抽出 `dictatedSpan`、`typedOver` 及其必要的 Foundation 依赖，在 `/private/tmp` 中运行；PR 的 `CJKWord` 也作为独立程序运行。未执行完整远端应用或访问用户输入框、模型、UserDefaults。系统 NLP 结果可能随 OS/语言资源变化。

### main 的编辑证据函数

“可通过”仅指给定候选能通过字符差异函数，**没有运行 LLM，不代表实际一定学习**。

| 原文 → 改后文 | `dictatedSpan` 得到的 core | 结果 |
| --- | --- | --- |
| 今天去青南书店。→ 今天去青煵书店。 | 今天去青煵书店。 | 青煵书店可通过 typedOver |
| 今天去青南 → 今天去青煵书店 | 今天去青煵书店 | 青煵书店可通过，因有替换证据 |
| 今天去青煵 → 今天去青煵书店 | **今天去青煵** | 书店被裁掉，完整目标在送模前丢失 |
| 今天去商店 → 今天去青煵书店 | 今天去青煵书店 | 字符检查通过，是否允许应由产品分类决定 |
| 今天去青南书店。→ 今天去青nan书店。 | 今天去青nan书店。 | 半成品候选也可通过字符检查 |
| 改好青煵书店后，再续写“然后回家” | 今天去青煵书店。 | 尾部续写被排除 |
| Hugging Face → HuggingFace | 保留完整改后句 | 纯删除纠正可通过 |
| 我们用 Com → 我们用 ComfyUI | 我们用 ComfyUI | 拉丁词尾补全可通过 |
| 今天下午三点开会。→ 今天下午四点开会。 | 保留完整改后句 | 四点也可通过，仍需语义排除 |

### PR 的词边界函数

| 模型候选 / 改后上下文 | 本机扩词结果 |
| --- | --- |
| 辰 / 给陈辰发消息 | 陈辰 |
| 晓 / 明天找王晓明吃饭 | 王晓明 |
| 玮 / 请把文件发给章玮。 | 章玮 |
| 问 / 这个模型叫通义千问 | 通义千问 |
| 飞书 / 我们用飞书开会 | 飞书 |
| Pipecat / 我们用 Pipecat 吧 | Pipecat |
| 煵 / 今天去青煵书店买书 | **青煵**，未补出书店 |
| 青煵 / 今天去青煵书店买书 | **青煵** |
| 辰 / 早上辰时，下午给陈辰发消息 | **辰**，先匹配到前一处 |

这些结果只验证了确定性函数及本机系统 NLP 的表现。仓库 `Package.swift` 没有 test target，`SelfTest` 是音频识别/润写诊断入口，不是词汇学习回归套件；本轮没有构建或跑其完整程序。脚本及原始输出仅暂存于被忽略的 `.firecrawl/`，结果在此文保留。

## 8. Jev 与词典学习的关系

`JevGate.check` 将 ASR 文本发送到 `https://api.typesafe.ai/v1/systemone`，模型 `jev-latest`，询问“能否无需修改直接发送”，读取 `answers.ready.noul` 分数。默认比较阈值 0.6，HTTP 超时 5 秒；邮件/终端场景禁止快速通道。[L10]

`StreamSession.finishInput` 同时发 Jev 和普通润写：若 Jev 高分先返回，就输出原文；否则普通润写返回后正常输出。用局部 `settled` 避免两次插入；Jev 失败不阻断润写，润写先完成也不等它。**输掉竞速的润写继续运行，只丢弃结果**，所以它是省等待时间的策略，通常增加一个分类请求，不是省掉生成调用。[L11]

实现并未按字数做“短句”硬限制；是否启动依据开关、key、润写是否开启及场景。未保存开关时，默认值跟随是否有 TypeSafe key，不能简单写成永远默认关闭。[L3：L126–143]

Jev 请求只含文本，没有音频、词库或实际正确拼写。它不能证明某个通顺姓名识别正确，更无法通过“干净句子”分数决定该词值得长期保存。源码没有在 `HotwordLearner` 内调用 Jev；这里若将来要减少分析请求，可以研究独立门控任务，但不能直接复用本项目的 raw-ready 判定题目/阈值。

约 0.3 秒是作者的连接预热场景说明，本轮没有实测；分数也未经本项目中文数据集校准，不能解读为“60% 的句子正确率”。更完整的官方资料及边界见 [Jev 专项核查](liquidtype-jev-source-review.md)。

## 9. 对当前 SayRel 方案的修正与取舍

| 问题 | 此项目给出的新依据 | 对 SayRel 的建议 |
| --- | --- | --- |
| 何时结束编辑 | 光标离开、焦点切换、清空、新录音及计时兜底组合 | 可作结束信号实验；不直接照搬 6/15/45 秒，仍保留候选修订和组词保护 |
| 候选是否来自编辑 | typedOver 能验证真实出现及差异关联，覆盖纯删除/词内补全 | 借鉴证据映射思路，进一步返回跨度/edit_id；不用它证明语义 |
| 完整中文词 | 主线仍可能单字；PR 增加系统 NLP，但本机样例仍漏店名后缀 | 模型提完整词 + 程序核实边界；ICU/NLTagger 作线索，不唯一裁决 |
| 追加与词内补全 | CJK 纯尾部补全会丢失 | 不能简单抄 dictatedSpan；需保留这部分编辑作为待分类证据 |
| 保存形式 | 存目标词，不存强制纠正映射 | 与当前目标词方案一致，保持 SayRel 用户确认 |
| 不再学习 | 通知撤销持久抑制；普通删除不抑制 | 统一确认/删除/撤销语义后决定拒绝状态，不只改通知按钮 |
| 热词应用 | ASR 请求真正带目标词；容量/权重按协议处理 | 验证现有 provider 请求及实际效果，不照搬权重 50 |
| Jev | 文本可直出的独立分类，生成并行竞速 | 与词典工作分开，先解决中文学习质量，再考虑速度实验 |

本次证据不推翻此前项目职责判断：Swift 提供可信目标/选区/组词状态，Go Manager 处理生命周期、局部编辑证据、异步分析和验证，providers 复用传输，UI 负责确认/忽略/撤销，SQLite 保存目标词。

**最值得进入下一步离线比较的是 LiquidType 的“目标词提取 + typedOver 类证据校验”，再补中文名称类别、完整边界和版本保证。** Jev 可作为独立的润写延迟研究；目前没有理由让它成为自动学习的依赖。所有这些均是讨论建议，未实施。

## 10. 固定源码索引

以下链接固定于 main 提交 `f74e168dd05d411ccf09d9f8b1314e85c9135fb5`。

- [L1：AppDelegate](https://github.com/LuliYanng/LiquidType/blob/f74e168dd05d411ccf09d9f8b1314e85c9135fb5/Sources/LiquidType/AppDelegate.swift#L23-L31)：通知/撤销；L134–137 新录音；L271–277 学习接入。
- [L2：HotwordLearner](https://github.com/LuliYanng/LiquidType/blob/f74e168dd05d411ccf09d9f8b1314e85c9135fb5/Sources/LiquidType/HotwordLearner.swift)：L47–85 参数/停止；L98–229 观察；L236–317 区域；L330–416 模型及差异校验；L433–453 焦点/选区。
- [L3：Config](https://github.com/LuliYanng/LiquidType/blob/f74e168dd05d411ccf09d9f8b1314e85c9135fb5/Sources/LiquidType/Config.swift#L126-L254)：Jev、学习、目标词/拒绝状态和协议词表。
- [L4：README.zh](https://github.com/LuliYanng/LiquidType/blob/f74e168dd05d411ccf09d9f8b1314e85c9135fb5/README.zh.md)：学习开关与数据用途、Jev beta 说明。
- [L5：Polisher.request](https://github.com/LuliYanng/LiquidType/blob/f74e168dd05d411ccf09d9f8b1314e85c9135fb5/Sources/LiquidType/Polisher.swift#L185-L258)。
- [L6：HUD 通知交互](https://github.com/LuliYanng/LiquidType/blob/f74e168dd05d411ccf09d9f8b1314e85c9135fb5/Sources/LiquidType/HUD.swift#L235-L265)。
- [L7：ASR 引擎创建与词表快照](https://github.com/LuliYanng/LiquidType/blob/f74e168dd05d411ccf09d9f8b1314e85c9135fb5/Sources/LiquidType/ASREngine.swift#L39-L46)。
- [L8：Qwen 请求参数](https://github.com/LuliYanng/LiquidType/blob/f74e168dd05d411ccf09d9f8b1314e85c9135fb5/Sources/LiquidType/QwenASR.swift#L65-L80)、[Cartesia keyterms](https://github.com/LuliYanng/LiquidType/blob/f74e168dd05d411ccf09d9f8b1314e85c9135fb5/Sources/LiquidType/CartesiaASR.swift#L47-L61)。
- [L9：Log](https://github.com/LuliYanng/LiquidType/blob/f74e168dd05d411ccf09d9f8b1314e85c9135fb5/Sources/LiquidType/Log.swift)。
- [L10：JevGate](https://github.com/LuliYanng/LiquidType/blob/f74e168dd05d411ccf09d9f8b1314e85c9135fb5/Sources/LiquidType/JevGate.swift#L7-L52)。
- [L11：竞速与插入](https://github.com/LuliYanng/LiquidType/blob/f74e168dd05d411ccf09d9f8b1314e85c9135fb5/Sources/LiquidType/StreamSession.swift#L39-L70)、[场景限制](https://github.com/LuliYanng/LiquidType/blob/f74e168dd05d411ccf09d9f8b1314e85c9135fb5/Sources/LiquidType/AppStyle.swift#L9-L22)。
- [AssistiveMode](https://github.com/LuliYanng/LiquidType/blob/f74e168dd05d411ccf09d9f8b1314e85c9135fb5/Sources/LiquidType/AssistiveMode.swift)：L21–44 启用 Chromium/Electron 辅助树，L51–60 退出恢复。可作捕获兼容性参考，不等于所有输入框可读，涉及原生契约需另验。
