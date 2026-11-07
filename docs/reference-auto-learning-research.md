# 当前词典学习策略与参考产品核查

日期：2026-11-07。范围：当前工作区 Go 实现与 `reference/` 本地快照。只做静态源码、解包前端与反编译材料核查，未启动参考 App、未调用学习接口、未做实机验收。本次只新增研究记录，不修改产品行为。既有 F09 文档为研究资料；不据此启用新功能或改变 Typeless 产品基准。

## 1. 当前 SayRel 实际实现

当前只有词汇学习闭环，尚无从编辑自动归纳表达风格的闭环。流程为：普通口述插入 → 本地观察用户编辑 → 差异规则提取建议词 → 用户确认 → SQLite 词典 → 后续口述使用。学习阶段不请求模型，也没有累计多次纠错再升级的计分器。

| 环节 | 实际行为 | 当前源码 |
| --- | --- | --- |
| 开关 | `DictionaryLearning` 控制；新安装默认 false（Go 零值，`Defaults` 不赋 true）。不能据默认值推断当前运行实例的配置。 | [settings.go:101](../internal/settings/settings.go#L101)、[settings.go:124](../internal/settings/settings.go#L124)、[设置 UI:219](../ui/hub/modal.go#L219) |
| 触发范围 | 普通口述、ASR final、具备插入前快照、插入 `outcome.OK` 后启动。翻译、提问、历史重试、仅润写重试和练习不进入这条学习路径。比较对象是实际插入的 `refined`，不是始终使用原始 ASR 文本。 | [flow.go:679](../internal/flow/flow.go#L679) |
| 观察窗口 | 首次默认延迟 250ms，每秒轮询，并在按键时检查。15 秒无活动结束；按键、文字、组词状态、选区变化可续期。需先观察到插入内容，之后才比较编辑。 | [learning.go:115](../internal/learning/learning.go#L115)、[learning.go:164](../internal/learning/learning.go#L164) |
| 生成时机 | 编辑稳定至少 1.5 秒，或按 Enter/Return 后读取当前快照。首次发布后继续观察；继续输入、组词或修改可撤回本次未确认建议，稳定后更新。Enter 不是用户认可词条的证据。 | [learning.go:194](../internal/learning/learning.go#L194) |
| 范围归因 | 必须仍为同一个输入目标；用插入前的前缀、后缀夹住口述区域。安全输入与未提交组词不学习；区域外锚点改变可导致无法提取。 | [edit_learning.go:32](../internal/learning/edit_learning.go#L32) |
| 整段过滤 | 原文、改后文各不超过 1000 UTF-16 单位；改后长度为原文 0.5–2 倍；未改部分占两者较长文本至少 60%。只提取相邻“删除 + 新增”的替换，不把纯新增、纯删除或整句重写直接当词条。 | [edit_learning.go:62](../internal/learning/edit_learning.go#L62) |
| 词形过滤 | 替换词长 2–60 UTF-16 单位、原片段不超过 60；最多 3 个空白分隔词。含汉字的候选最多 8 单位；汉字夹拉丁字母保守跳过。排除数字、换行、`@ : / \\` 等，排除仅大小写变化。中文借本机 ICU 补齐词边界。每次最多 5 个。 | [edit_learning.go:96](../internal/learning/edit_learning.go#L96) |
| 去重和忽略 | 与词典、现有建议按小写去重；忽略项在同次口述不再出现。忽略不是永久黑名单，不代表跨会话降低权重。 | [learning.go:322](../internal/learning/learning.go#L322)、[learning.go:454](../internal/learning/learning.go#L454) |
| 确认、持久化与撤销 | 用户点击添加后才写词典，`source=auto`；新建项可在 5 秒内撤销。已存在词不获得撤销权限；词条被编辑、删除后不会误删或重建。 | [learning.go:399](../internal/learning/learning.go#L399)、[learning.go:470](../internal/learning/learning.go#L470)、[history.go:504](../internal/history/history.go#L504) |
| 临时状态 | 建议最多 50 条、10 分钟过期；建议和撤销权限仅在内存，重启丢弃。关闭学习清掉临时状态，已确认词条保留。 | [learning.go:500](../internal/learning/learning.go#L500) |
| 后续使用 | 开录时冻结词典，会话传给 ASR 与润写服务商；润写作为 `preferred_spellings`。这是词表提示，不是学习模型权重，也没有保存强制的“错词 → 正词”映射。具体服务商是否/如何使用词表取决于协议实现。 | [flow.go:240](../internal/flow/flow.go#L240)、[flow.go:508](../internal/flow/flow.go#L508)、[flow.go:653](../internal/flow/flow.go#L653)、[refinement_prompt.go:110](../internal/providers/refinement_prompt.go#L110) |

由这些规则可直接推出的限制：一次合格修改就能产生建议，不必重复三次；只有一个字的目标词会被挡住；很短的句子换一个长词也可能因 60% 阈值被挡住；改动口述区域外文字可能破坏锚点；中英混合专名需要手动添加。界面“自动添加”是词条来源标记，当前仍需要确认。个性化页仍显示 `--` / 数据不足，页面帮助文案不证明风格学习已经接通，见 [info_pages.go:53](../ui/hub/info_pages.go#L53)。

当前实现的来源与近期中文组词、空闲续期修复另见 [dictionary-learning.md](dictionary-learning.md)。旧 SayRel 只作为这段已有代码的历史来源，不作为本轮产品依据。

## 2. Typeless 2.10.0：编辑采集 + 云端学习

先定位 [AI 管线报告](../reference/Typeless/analysis/07-AI提示词与管线.md)，再复核实际实现：

- [main.index.deobf.js:18567](../reference/Typeless/analysis/deobfuscated/main.index.deobf.js#L18567) 设置 15 秒追踪计时器；[18631](../reference/Typeless/analysis/deobfuscated/main.index.deobf.js#L18631) 编辑键回调在条件满足时重置计时器。目标切换、清空、超时等会触发编辑检查。
- [18683](../reference/Typeless/analysis/deobfuscated/main.index.deobf.js#L18683) 将插入文本、前后输入框、应用、环境、模式加密 POST 到 `/user/traits`；[18706](../reference/Typeless/analysis/deobfuscated/main.index.deobf.js#L18706) 读取响应 `auto_add_dictionary`，拿到 `term` 与服务端 `user_dictionary_id` 后通知前端词条已自动添加。这与 SayRel“先建议、确认后落库”不同。
- 个性化设置与统计来自 `/user/update_settings` 的 `personal_auto_style_on` 和 `/user/personal_stats`，见 [DOsqn1Op.js:8174](../reference/Typeless/analysis/beautified/renderer/static/js/DOsqn1Op.js#L8174)。客户端没有包含风格归纳算法、重复纠错次数或自动入库置信阈值。

证据边界：既有报告中的“反复输入后自动添加”不能作为具体次数门槛的依据；这批源码只证明编辑上报、响应及展示协议，不能证明服务端必须累计几次。Go 的 60%、1.5 秒、候选确认和中文过滤属于本地策略。

## 3. Wispr Flow：可核实的自动词典学习闭环

先定位 [解包报告](../reference/wisperflow/WISPR_FLOW_REVERSE_REPORT.md)，随后复核 `pretty/main-index.js`。本次找到比既有 F09 笔记更具体的词典算法：

1. **编辑反馈有会话身份。** [185467](../reference/wisperflow/pretty/main-index.js#L185467) 接收原生 `UpdateEditedText`，包含 `pasteId/pastedText/editedText`、观察结束原因、编辑距离等；[180813](../reference/wisperflow/pretty/main-index.js#L180813) 排除旧剪贴板插入等情况后调用 `updateHistoryAndDictionary`。原生观察器内部的范围锁定和时间规则不在这段 JS 中。
2. **本地先提候选。** [165061](../reference/wisperflow/pretty/main-index.js#L165061) 起的模块处理词对齐、停用词及已有词去重；[165130](../reference/wisperflow/pretty/main-index.js#L165130) 的学习函数受 `shouldAutoLearnWords` 控制。词组学习由 feature flag 决定：可将相邻增删替换组合成候选，改后最多 4 个对齐词单元；未启用时按特定替换上下文抽单词。此编辑候选路径还跳过“包含 CJK 且无空白”的候选及部分英文缩写/所有格形式，因此不能照搬为中文策略。
3. **云端筛选。** 同一函数按大小写去重、优先含大写的候选，每次送分类器最多 4 个。调用 [151484](../reference/wisperflow/pretty/main-index.js#L151484) 的 `/llm/extract_edited_words`，发送 `potential_words/candidates/source`；仅接受属于原提案集合的返回词，未知或非法格式不会直接入库。可见代码未设“先重复纠正 N 次”的前置计数器；云端筛选内部不可见。
4. **直接入库并通知撤销。** [168163](../reference/wisperflow/pretty/main-index.js#L168163) 在本地数据库事务内去重并创建词条，`manualEntry=false`、`source=USER_EDITS` 等，并保存 `observedSource`。随后 [165213](../reference/wisperflow/pretty/main-index.js#L165213) 发通知；[165022](../reference/wisperflow/pretty/main-index.js#L165022) 保存撤销凭据，[168220](../reference/wisperflow/pretty/main-index.js#L168220) 根据 ID、来源、修改时间及非手动/非星标等条件安全撤销。不是逐条确认后才保存。
5. **还有上下文词学习。** [165295](../reference/wisperflow/pretty/main-index.js#L165295) 同时处理编辑候选和应用上下文候选；[165317](../reference/wisperflow/pretty/main-index.js#L165317) 从历史保存的 `ocr_context` 取词，要求词在改后文本实际出现，并排除已存在词。该分支不经过上面同一个编辑词分类调用，不能把两个分支的限制混为一谈。

**表达偏好要另看：** [175817](../reference/wisperflow/pretty/main-index.js#L175817) 有本地 `UserVoicePreferences` 表及作用域过滤；[189761](../reference/wisperflow/pretty/main-index.js#L189761) 可通过待确认的 `voice_preference` 设置动作写入。[189336](../reference/wisperflow/pretty/main-index.js#L189336) 按 `mode=dictation` 取云端记忆并生成 learned voice prompt。[196939](../reference/wisperflow/pretty/main-index.js#L196939) 的 `LearnedPreferenceManager` 在这个快照中只支持 Email 来源，调用 [153590](../reference/wisperflow/pretty/main-index.js#L153590) 的云端生成接口。因此可以证明“有偏好存储、获取及应用”，不能据此认定“每次口述编辑都自动归纳风格”。

## 4. 闪电说 0.8.1：有专门纠错学习模块，证据部分来自反编译

先读 [函数级分析报告](../reference/shandianshuo/闪电说-0.8.1-Ghidra函数级反编译-词典学习与ASR热词与搜索.md)，再核对以下实际产物：

- 前端 [App-BzoC9Oyy.js:549](../reference/shandianshuo/shandianshuo/frontend/assets/App-BzoC9Oyy.js#L549) 包含配置 `input_correction_learning`、读取状态/预览及 `set_input_correction_learning_enabled`；开启时提交 `consentConfirmed/consentVersion`。这证明存在显式开关和授权状态，不只是文案中的“学习”。文件为压缩长行，可按上述函数名检索。
- 后端反编译函数覆盖 `prepare_injection`、`begin_control`、`finish_control`、`model::parse_result`、`record_learned`、`MemoryDictionaryStore::save`、`undo`，精确文件名与地址见 [函数索引:1](../reference/shandianshuo/shandianshuo/ghidra_decompile/_index.tsv#L1)。`parse_result` 也可直接看出有响应长度上限与 JSON 代码块处理；反编译存在未解析调用、变量类型警告，不能等同可编译的原始 Rust。
- [binary_strings.txt:265757](../reference/shandianshuo/shandianshuo/binary_strings.txt#L265757) 保存学习记录文件名 `dictionary-learning-records.json`，后续连续字符串有 `original/current`、JSON `terms`、`term/from/term_common/from_common` 以及状态 `observing/analyzing/learned`；[267420](../reference/shandianshuo/shandianshuo/binary_strings.txt#L267420) 有模型结果拒绝原因 `response_too_large/invalid_terms_json/not_in_final_text/not_in_original/still_in_final_text/same_as_term`。这些支持“原文与改后文 → 模型候选 → 程序校验”的判断，不能恢复完整 prompt 或所有阈值。
- [notification-DcDodbIW.js:1](../reference/shandianshuo/shandianshuo/frontend/assets/notification-DcDodbIW.js#L1) 监听 `show-dictionary-learning-notification`，处理 `learningId/terms`，点击撤销调用 `undo_input_correction_learning`。配合后端写词典、学习记录和撤销函数，可确认它存在自动词典学习及事后撤销链路；不能将通知接受最多 8 个词误当后端全局学习阈值。
- 自带 [workspace.zh-CN.md:10](../reference/shandianshuo/shandianshuo/dsh-adapter/prompts/workspace.zh-CN.md#L10) 明确 `STYLE.md` 为表达偏好、`DICTIONARY.md` 为专名/转写纠错、其他资料为业务事实；[第 23 行](../reference/shandianshuo/shandianshuo/dsh-adapter/prompts/workspace.zh-CN.md#L23) 要求助理仅在用户要求时保存长期修改。这个 prompt 只约束助理，不能推导为所有后台学习入口的统一规则。

结论：有自动纠错词典学习，采用模型辅助判断；是当前中文词汇学习更值得进一步对照的样本。现有证据不足以声称它会从每次口述修改自动重写 `STYLE.md`，也不足以精确复刻观察时间、重复次数、模型置信门槛及默认开关。

## 5. OpenTypeless：确认手动配置，未找到自动编辑学习闭环

- [commands/dictionary.rs:90](../reference/opentypeless/src-tauri/src/commands/dictionary.rs#L90) 暴露纠错规则列表、添加、编辑、启停和删除；生产 `add_correction` 接入来自显式命令，存储模块内其他匹配多为测试。
- [llm/openai.rs:46](../reference/opentypeless/src-tauri/src/llm/openai.rs#L46) 实际生成请求传入词典、纠错规则、映射场景、激活场景和自定义润写 prompt；`personal_style_prompt` 明确传空字符串。
- [llm/prompt.rs:85](../reference/opentypeless/src-tauri/src/llm/prompt.rs#L85) 的 builder 支持个人风格参数，不代表生产已经从用户编辑生成并使用风格档案。

在当前 `src-tauri/src` 和前端源码检索学习、编辑回调及规则写入路径后，未找到“插入后追踪修改 → 自动产出长期词条/风格”的生产链路。结论限于本地快照，不扩展为该产品所有版本均无此能力。

## 6. 对当前策略的判断

当前方案可解释、学习阶段不联网，但对短句、单字、混合专名和大幅编辑容易漏学；规则只能识别“改了哪里”，不能可靠判断“这是转写错误、临时换内容还是长期术语”。后续词典提示也不保证强制替换。

可以研究的两个改进方向是：Wispr Flow 的本地候选筛选与安全撤销机制，以及闪电说的“修改对 + 模型候选 + 原文/终稿证据校验”。若引入现有服务商模型辅助学习，需要明确这是本项目的新本地适配（模型请求可能访问远程服务），不是 Typeless 云端算法。是否自动入库及如何处理单字/中文混合词也需要单独设计；本次没有修改这些行为，没有按 F09 旧提案新增手动风格、润写等级、自定义 prompt 或规则管理。
