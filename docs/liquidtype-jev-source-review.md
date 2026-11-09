# LiquidType 的 Jev 集成：源码与 SayRel 适配判断

日期：2026-11-08。状态：研究资料，不是实施规格。本轮只做静态源码和公开文档阅读，未运行 LiquidType、调用带凭据的 API、下载模型或修改 SayRel 产品代码。

源码快照：`LuliYanng/LiquidType`，提交 `f74e168dd05d411ccf09d9f8b1314e85c9135fb5`。以下 GitHub 链接均固定到该提交。TypeSafe 官方在线文档按本次访问内容记录，未来可能变化。

## 1. 结论

**Jev 在 LiquidType 中解决的是“何时可以跳过等待润写”的延迟问题，没有参与自动词汇提取。** 它是 TypeSafe 提供的远程结构化决策模型。LiquidType 将 ASR 原文交给它判断“这段文本是否可以直接使用”，同时发起普通润写；Jev 提前给出足够高的肯定分数，才抢先插入原文。自动词汇学习另走 `HotwordLearner → Polisher.request`。

因此，它对 SayRel 当前“中文修改后应学哪个完整词、如何避免学错”的问题没有直接现成答案。可借鉴的是让模型承担范围明确的语义判断、让程序控制行动与回退。若将 Jev 用于候选审查，则是新增设计，不能描述成 LiquidType 已经实现的功能。

## 2. Jev 是什么，Noul 是什么

TypeSafe 官方将 Jev 定义为 System One 模型：接收 `state` 和有类型的 `questions`，直接返回程序可以使用的结构化判断。`Noul` 是一个是非问题，返回 `noul` 数值，含义是“答案为是的概率”，范围 0–1；它不是中文分词、拼音相似度，也不是 ASR 声学置信度。Noul 没有独立的 `confidence` 字段。[官方 Introduction](https://docs.typesafe.ai/introduction)；[官方 Noul](https://docs.typesafe.ai/primitives/noul)

这类概率是模型对给定问题的判断，不能解释为“本次识别一定正确”或“中文个人词典准确率已验证”。官方也建议用自己的数据调整阈值，并说明 Jev 不适合生成任意文本；抽取任务可由程序或生成模型提供候选，再让 Jev 选择或判断。[官方 Noul](https://docs.typesafe.ai/primitives/noul)；[官方已知限制，Generation](https://docs.typesafe.ai/model-jaggedness#generation)

## 3. LiquidType 实际发送的请求

`JevGate` 使用 `POST https://api.typesafe.ai/v1/systemone`，请求超时配置为 5 秒，以 Bearer key 认证。请求体如下列结构，不包含音频：

```json
{
  "state": "<整段 ASR 原文>",
  "model": "jev-latest",
  "questions": {
    "ready": {
      "type": "noul",
      "instructions": "<是否已经干净正确、可以不编辑而直接发送>",
      "criteria": {
        "true": "<自然、标点合适，无填充词、重复、口头更正或明显误识别>",
        "false": "<存在上述需要整理的问题>"
      }
    }
  }
}
```

问题写成英文，但负例包含中文与英文填充词、更正语，如“嗯/呃/啊”与“um/uh”、“不对/我是说”与“actually/wait”。它判断的是整段可直接输入性，不输出改后的句子或词条。[JevGate.swift L9–45](https://github.com/LuliYanng/LiquidType/blob/f74e168dd05d411ccf09d9f8b1314e85c9135fb5/Sources/LiquidType/JevGate.swift#L9-L45)

响应只读取 `answers.ready.noul`。请求失败、响应无法按预期解析时回调 `nil`，记录日志；没有在这一层重试。代码没有额外检查 HTTP 2xx、数值是否落在 0–1，或记录实际响应的模型版本。`jev-latest` 是会随官方发布移动的别名；官方建议已按特定版本校准的阈值绑定版本号，以便控制升级。[JevGate.swift L38–52](https://github.com/LuliYanng/LiquidType/blob/f74e168dd05d411ccf09d9f8b1314e85c9135fb5/Sources/LiquidType/JevGate.swift#L38-L52)；[官方 Models，Aliases](https://docs.typesafe.ai/models#aliases)

## 4. 真正的控制流：并行竞速

`StreamSession.finishInput()` 在整段 ASR 完成后执行：

1. 原文为空则结束。
2. 关闭润写时直接插入原文，不调用 Jev。
3. 开启润写时，若 Jev 已启用且当前场景允许 fast path，发出 Jev 判断。
4. 同时照常发出 `Polisher.polish` 请求。
5. Jev 返回分数达到阈值且尚未有结果落定，插入原文。
6. Jev 分数不足、失败或晚于润写，不抢先插入；润写回调完成时插入其结果。
7. 用局部 `settled` 标记防止两条分支重复插入；会话已取消时不执行插入。

[StreamSession.swift L38–73](https://github.com/LuliYanng/LiquidType/blob/f74e168dd05d411ccf09d9f8b1314e85c9135fb5/Sources/LiquidType/StreamSession.swift#L38-L73)

Jev 抢先成功后，已经发出的润写请求仍会继续执行，回调里记录被丢弃的结果。因此本实现主要可能减少等待时间，**不能据此声称节省润写请求或润写 token 成本**；开启 Jev 还增加了一次外部判断请求。源码没有先问 Jev、低分再开始润写，也没有取消输掉的网络任务。[StreamSession.swift L44–67](https://github.com/LuliYanng/LiquidType/blob/f74e168dd05d411ccf09d9f8b1314e85c9135fb5/Sources/LiquidType/StreamSession.swift#L44-L67)

README 所称约 0.3 秒是作者描述；注释提到热连接约 300ms、冷 TLS 可能需要数秒，以及 2026-09-25 的离线阈值校准。当前读取范围没有对应校准数据集、逐项结果或中文误放行率，不能视为我们复现的性能结论。[README.zh.md L119–126](https://github.com/LuliYanng/LiquidType/blob/f74e168dd05d411ccf09d9f8b1314e85c9135fb5/README.zh.md#L119-L126)；[JevGate.swift L3–25](https://github.com/LuliYanng/LiquidType/blob/f74e168dd05d411ccf09d9f8b1314e85c9135fb5/Sources/LiquidType/JevGate.swift#L3-L25)

## 5. 默认值、适用场景与回退

| 项目 | 固定源码中的行为 | 来源 |
| --- | --- | --- |
| 默认启用 | 未显式保存 `jevEnabled` 时，是否有 Jev key 决定默认开关；并非填 key 后还必须另行打开 | [Config.swift L126–140](https://github.com/LuliYanng/LiquidType/blob/f74e168dd05d411ccf09d9f8b1314e85c9135fb5/Sources/LiquidType/Config.swift#L126-L140) |
| key 来源 | 面板写入的 UserDefaults 优先，其次 `TYPESAFE_API_KEY`；环境文件优先于进程环境的通用规则 | [Config.swift L26–55、L133–140](https://github.com/LuliYanng/LiquidType/blob/f74e168dd05d411ccf09d9f8b1314e85c9135fb5/Sources/LiquidType/Config.swift#L26-L55) |
| 判断阈值 | `VT_JEV_THRESHOLD` 转 Double，失败或缺省为 `0.6`；源码没有限制配置范围 | [Config.swift L142–143](https://github.com/LuliYanng/LiquidType/blob/f74e168dd05d411ccf09d9f8b1314e85c9135fb5/Sources/LiquidType/Config.swift#L142-L143) |
| 短句 | 文案强调适合短句，但 `finishInput` 没有短句字数门槛；满足场景条件的整段原文均可送判断 | [StreamSession.swift L39–62](https://github.com/LuliYanng/LiquidType/blob/f74e168dd05d411ccf09d9f8b1314e85c9135fb5/Sources/LiquidType/StreamSession.swift#L39-L62) |
| 邮件、终端 | 原生应用对应样式 `fastPath: false`；Gmail/Outlook 网页邮件样式也禁用 | [AppStyle.swift L9–22](https://github.com/LuliYanng/LiquidType/blob/f74e168dd05d411ccf09d9f8b1314e85c9135fb5/Sources/LiquidType/AppStyle.swift#L9-L22)；[WebContext.swift L23–31](https://github.com/LuliYanng/LiquidType/blob/f74e168dd05d411ccf09d9f8b1314e85c9135fb5/Sources/LiquidType/WebContext.swift#L23-L31) |
| Jev 失败 | 不改变已并行运行的润写路径 | [StreamSession.swift L51–66](https://github.com/LuliYanng/LiquidType/blob/f74e168dd05d411ccf09d9f8b1314e85c9135fb5/Sources/LiquidType/StreamSession.swift#L51-L66) |
| 润写失败 | 无 key、无有效内容等回退原文；默认网络超时 12 秒，输出被本地拒绝时也回退原文 | [Polisher.swift L145–166、L185–207、L249–256](https://github.com/LuliYanng/LiquidType/blob/f74e168dd05d411ccf09d9f8b1314e85c9135fb5/Sources/LiquidType/Polisher.swift#L145-L166) |

“Jev 不足够肯定就使用润写”不等于保证最终一定是成功润写后的内容，因为润写自身也可能回退 raw。README 同时承认 beta 可能放过小的识别错误，如漏词。[README.zh.md L126](https://github.com/LuliYanng/LiquidType/blob/f74e168dd05d411ccf09d9f8b1314e85c9135fb5/README.zh.md#L126)

## 6. 与 Polisher、自动学习的关系

常规润写使用独立长 prompt，任务是删除填充、处理口头自我更正、补标点与排版，并保持中英混说。请求走所选 OpenRouter 或 DashScope 模型，而不是 Jev。[Polisher.swift L6–101、L185–228](https://github.com/LuliYanng/LiquidType/blob/f74e168dd05d411ccf09d9f8b1314e85c9135fb5/Sources/LiquidType/Polisher.swift#L185-L228)

`Polisher.rejectReason` 是输出后的本地防护：比较原文与输出的字符/词集合，拒绝大量新增或内容丢失；其 `tokens()` 对基本汉字逐字处理、ASCII 字母按词处理，不是中文词汇分词，数字也没有进入这个 token 列表。它用于检测明显偏离原文，不是自动词汇提取器，亦不能验证每个同音字是否正确。[Polisher.swift L155–183](https://github.com/LuliYanng/LiquidType/blob/f74e168dd05d411ccf09d9f8b1314e85c9135fb5/Sources/LiquidType/Polisher.swift#L155-L183)

自动学习在插入完成后由 `HotwordLearner.track` 开始；`evaluate` 把 before/after 传给 `Polisher.request`，用所选润写模型执行**另一套学习 prompt**，返回目标词 JSON 数组，再做 `typedOver` 等检查。这里没有调用 `JevGate`。[AppDelegate.swift L271–274](https://github.com/LuliYanng/LiquidType/blob/f74e168dd05d411ccf09d9f8b1314e85c9135fb5/Sources/LiquidType/AppDelegate.swift#L271-L274)；[HotwordLearner.swift L330–350、L399–416](https://github.com/LuliYanng/LiquidType/blob/f74e168dd05d411ccf09d9f8b1314e85c9135fb5/Sources/LiquidType/HotwordLearner.swift#L330-L350)

两者只存在间接联系：Jev 决定是否插入原始 ASR；实际插入的文本才成为后续学习比较的 before。因此不能把 Jev 得分视为“学习候选可信度”。

## 7. 网络与本地数据用途

- Jev：完整 raw 文本和固定判断问题发送至 TypeSafe；不发送音频、不发送用户之后的编辑文本。启动、开关/key 修改及按键预热调用 `/v1/models`；启用时定时每 60 秒预热，该请求没有口述正文。[JevGate.swift L28–76](https://github.com/LuliYanng/LiquidType/blob/f74e168dd05d411ccf09d9f8b1314e85c9135fb5/Sources/LiquidType/JevGate.swift#L28-L76)；[AppDelegate.swift L68–69、L109–111、L146](https://github.com/LuliYanng/LiquidType/blob/f74e168dd05d411ccf09d9f8b1314e85c9135fb5/Sources/LiquidType/AppDelegate.swift#L68-L69)
- 润写：raw 与场景/app 名称进入所选外部模型请求；即使 Jev 先返回，润写请求也已经发出。[Polisher.swift L145–148](https://github.com/LuliYanng/LiquidType/blob/f74e168dd05d411ccf09d9f8b1314e85c9135fb5/Sources/LiquidType/Polisher.swift#L145-L148)；[StreamSession.swift L49–67](https://github.com/LuliYanng/LiquidType/blob/f74e168dd05d411ccf09d9f8b1314e85c9135fb5/Sources/LiquidType/StreamSession.swift#L49-L67)
- 学习：打开独立的学习开关后，before/after 发送给所选润写服务商，非 TypeSafe。[Config.swift L159–163](https://github.com/LuliYanng/LiquidType/blob/f74e168dd05d411ccf09d9f8b1314e85c9135fb5/Sources/LiquidType/Config.swift#L159-L163)；[HotwordLearner.swift L336–348](https://github.com/LuliYanng/LiquidType/blob/f74e168dd05d411ccf09d9f8b1314e85c9135fb5/Sources/LiquidType/HotwordLearner.swift#L336-L348)
- 本地日志：应用记录 ASR 原文、实际插入文本、被丢弃的润写结果等，写到 stderr 和 `~/Library/Logs/LiquidType.log`；“Jev 仅返回一个分数”不意味着这条业务链没有本地文本日志。[AppDelegate.swift L254、L272](https://github.com/LuliYanng/LiquidType/blob/f74e168dd05d411ccf09d9f8b1314e85c9135fb5/Sources/LiquidType/AppDelegate.swift#L249-L273)；[StreamSession.swift L63](https://github.com/LuliYanng/LiquidType/blob/f74e168dd05d411ccf09d9f8b1314e85c9135fb5/Sources/LiquidType/StreamSession.swift#L63)；[Log.swift L3–29](https://github.com/LuliYanng/LiquidType/blob/f74e168dd05d411ccf09d9f8b1314e85c9135fb5/Sources/LiquidType/Log.swift#L3-L29)

TypeSafe 官方 Models 文档声明不使用客户请求和响应训练模型，并把企业 ZDR 作为单独事项指向法律文件。不能由“不训练”推导所有账号“零留存”，也不能把这项远程判断称作本地算法。[官方 Models，Training data](https://docs.typesafe.ai/models)

## 8. 对 SayRel 的实际价值与限制

**针对当前自动词典学习：不需要为了复用 LiquidType 的学习方案而接入 Jev。** 其词汇学习本来就使用已有润写服务商执行独立任务。SayRel 可优先研究学习 prompt、真实修改证据校验和撤销抑制等环节，结合自己的 Go Manager、Swift AX 捕获和用户确认链路。

若未来考虑用 Jev 审查候选，可让现有分析器先给出完整目标词及 before/after 证据，再请其判定“是否专名纠正”“是否只是内容变化”。这是新增的模型审查层，需要额外网络数据用途、中文样本评估和失败策略；它不能直接生成未知词名，也不能补救错误的编辑归因、IME 半成品或过期文本版本。官方建议窄问题与程序组合逻辑，也明确说明生成能力的边界。[官方 Introduction](https://docs.typesafe.ai/introduction)；[官方 Model jaggedness](https://docs.typesafe.ai/model-jaggedness)

若未来优化普通口述延迟，可以研究这种并行竞速，但它属于另一项产品决策：衡量节省多少等待、额外成本，以及错误原文抢先插入的比例。中文人名、店名、同音字、漏词和指令型口述都应进入验证集；需要听音频才能知道的错误，仅凭文本无法得到声学核实。当前 Typeless 2.10.0 对齐与用户保留功能的范围，不因外部源码存在此能力而自动扩大。

本文依据静态代码可判断分支、数据流和缺失的校验，不能据此给出 Jev 在 SayRel 中文数据上的精度、真实延迟或长期学习收益。
