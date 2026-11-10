# 学到的词如何用于识别：LiquidType 与 SayRel 评估

日期：2026-11-10。用户要求第一处输入读取差异对齐，第二处继续保留不限 80 词，第三处先评估。本文只记录第三处结论，不修改服务商识别参数。

## 建议

保留当前“多服务商识别提示 + 润写拼写参考”的路线，再针对各模型增加有效词数/长度预算和必要的优先级。不要把全部词无差别设为最高权重，也不把词库永久保留数量与一次请求携带数量混为一谈。

- 词库可以一直积累；单次请求应按模型支持的数量、长度和格式选择词条。LiquidType 的有限预算值得借鉴，80 词淘汰不是实现预算的必要条件。
- 高权重应只用于支持该功能的模型和较确定、近期相关的词；不能仅凭“最近添加”证明它值得最高权重。当前没有实际使用频率或同一音频 A/B 证据，不能宣称哪种权重效果更好。
- 保留润写拼写参考。部分协议没有传入原生热词，或识别模型仍会误听，润写能提供第二次拼写线索；现有 prompt 只允许在意图明确时纠正，不能强制替换无关名称。这是当前实现价值，不是已测得的准确率提升。

## 源码事实

LiquidType v0.2.0 `Config.swift:202–240`：环境词优先、学习词最新优先；最多 50 个权重 50，其余降为 5。`CartesiaASR.swift:52–61`：前 100 词，1200 Swift Character 总预算。普通 `Polisher.polish` 不注入此词表。

SayRel：

| 入口 | 实际行为 |
| --- | --- |
| `internal/providers/realtime.go` `dashscopeTaskSession.Begin` | Qwen message/streaming 路由的 vocabulary 每词权重 5；fun-asr task 路由当前没有同样注入，不应笼统说全部阿里模型都已带热词 |
| `internal/providers/qwen.go` `funFlash` | batch Fun-ASR Flash vocabulary 每词 5 |
| `internal/providers/realtime.go` `qwenSession.Begin` | Qwen3 realtime 分支不注入 dictionary prompt；OpenAI 分支对支持 prompt 的模型传拼写参考 |
| `internal/providers/realtime_protocols.go` | Soniox context.terms，Volcengine corpus.context.hotwords |
| `internal/providers/audio_protocols.go` | 按各协议走转写 prompt 等既有适配，不能等同通用数值权重 |
| `internal/providers/refinement_prompt.go` | preferred_spellings 用于无歧义拼写纠正，明确禁止无关名称替换 |
| `internal/flow/flow.go` `SnapshotDictionary` | 录音会话冻结词表；词库当前没有各模型统一预算层 |

## 官方文档核对

本轮使用 Firecrawl developer 检索并读取阿里官方 [Improve recognition accuracy](https://help.aliyun.com/en/model-studio/improve-asr-accuracy)。正文证据保存于忽略提交的 `.firecrawl/learning-hotwords-official.md`，检索结果为 `.firecrawl/learning-hotwords-evaluation.json`。

- `Adjust hotword weights`：普通权重 1–5，建议从 4 开始；权重过高可能把相近发音错误替换成热词。
- `Super hotwords`：文档明确列出的 Qwen-Audio-ASR-Message/Streaming/Filetrans/ASR 系列支持 50，最多 50 个。不能将其当作 Fun-ASR、Qwen3 或其他服务商的通用合同。
- `Usage limits`：不同模型词数上限不同；非 ASCII 热词长度也有限制。长期无限词库不适合不经选择地直接发送给每种协议。
- 官方建议用同一音频对照调整权重。LiquidType 注释里的“1–5 没效果，50 有效”是该项目一次实验记录，不能推广为所有模型、中文专名及所有用户都如此。

**结论**：当前路线更适合作为 SayRel 多服务商产品的基础；LiquidType 的“控制一次请求预算、部分词提高优先级”值得作为下一步，按模型分别实现。尚未实施第三处参数调整，也未调用真实模型或使用用户录音。
