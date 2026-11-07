# F09 四款桌面产品源码对照与落地思路

> 2026-11-07 最新状态：用户决定保存当前版本，后续再完善自动学习；本文的 F09 落地建议只作历史研究。新增的词典自动学习调用链、筛选与撤销证据见[自动学习核查](reference-auto-learning-research.md)，不据本文早期实施顺序新增功能。

日期：2026-11-07。范围：用户提供的 `reference/` 本地快照及当前 Go 项目；只做静态源码核查和方案修订，未实现 F09、未运行参考应用、未调用线上学习接口。分析报告用于定位，具体行为以可读代码为证；编译原生层与云端缺失处单独说明。

后续实施以[实施方案 v1.1](f09-implementation-spec.md)为入口；本文保存源码依据，不作为全部默认参数的来源。

## 四款产品的取舍

| 产品 | 本地可证的能力 | 对本项目的启发 | 不能据此认定的能力 |
| --- | --- | --- | --- |
| Typeless | 编辑观察、修改过滤、云端 traits 上报、个性化开关和统计展示 | 采集生命周期与界面基线 | 云端表达归纳算法、固定分类、自动生效阈值 |
| Wispr Flow | 原生编辑观察协议、本地带作用域偏好、缓存预取与本地回退、云端记忆接口 | 观察结果可归因、口述偏好隔离、过期结果失效 | 邮件偏好接口就是口述编辑学习；原生观察器内部算法可直接复制 |
| 闪电说 | STYLE/DICTIONARY/业务事实分离、用户可维护的资料与助理规则、词典学习反编译材料 | 规则可读可管理，表达和术语分开 | 词典学习即自动风格学习；资料文件存在即证明自动从编辑更新 |
| OpenTypeless | 显式个人风格、场景映射、分层 prompt、显式 correction rules | 场景选用与用户指令优先级 | 手动风格配置就是后台学习；规划文档中的功能已全部实现 |

## Wispr Flow：可借鉴的检索和生命周期

以下行号对应 `reference/wisperflow/pretty/main-index.js`。

- **编辑证据有身份和结束原因**：`:185467` 的 `UpdateEditedText` 消费 `pasteId/pastedText/editedText/contentObservationEndReason`，还包含最后键盘事件时间、编辑距离等。`:180813` 处理器记录结束原因，排除旧剪贴板内容等情况，再更新历史/词典及调用可选 `route.onPostEdits`。观察器核心来自原生消息，JS 协议不能证明其内部如何锁定范围或判断发送成功。[编辑观察协议](../reference/wisperflow/pretty/main-index.js#L185467)、[消费与过滤](../reference/wisperflow/pretty/main-index.js#L180813)。
- **偏好可以独立持久化并按作用域筛选**：`:175817` 的 `UserVoicePreferences` SQLite 模型包含 `preference/filter/needsUploading/createdAt/updatedAt`；`:175885` 的 `getMatching` 过滤已有偏好。这个 `add` 入口本身不证明偏好来自用户编辑。[本地偏好存储](../reference/wisperflow/pretty/main-index.js#L175817)。
- **生成可直接使用本地回退**：`:190892` 的 `retrieveForGeneration/retrieve` 按应用、应用分类、语言和模式构建检索信息，优先读缓存，随后查本地 `getMatching` 并格式化规则，不等待预取网络完成。预取结果通过 epoch 防过期写回。对 F09 的价值是让口述保持现有交付路径，后台学习失败时仍可使用最后有效规则。[生成检索与本地回退](../reference/wisperflow/pretty/main-index.js#L190892)。
- **不同任务的偏好分开**：`:189336` 的记忆查询指定 `mode: dictation`，明确排除只适用于 AI 生成或编辑的偏好，再生成 learned voice transform。Go 首版只将适用规则注入口述，不把聊天助理偏好串入普通转写。[口述专用偏好](../reference/wisperflow/pretty/main-index.js#L189336)。
- **邮件学习入口不能泛化**：`:196950` 附近的 `LearnedPreferenceManager` 只接受 Email 来源，并受实验开关限制；`:153590` 的生成实际调用云端 `/api/v1/learned-preferences/generate`。该 manager 用 `epoch/fetchInFlight` 防旧请求覆盖新状态；这是可借鉴的并发控制，不是可复制的学习算法。[管理器](../reference/wisperflow/pretty/main-index.js#L196939)、[云端生成接口](../reference/wisperflow/pretty/main-index.js#L153590)。

F09 采用模式隔离、本地检索回退和 generation 失效机制；不新增 Wispr 云端、邮件导入、Graphiti 或另一次生成前联网调用。

## 闪电说：风格与词典、事实分离

其官方工作区 prompt 明确把 `library/STYLE.md` 用于表达偏好，`DICTIONARY.md` 用于术语/转写纠错，`常用资料.md` 用于业务事实，`MEMORY.md` 用于经用户确认的长期要点和导航。第 23 行还明确当前请求高于旧偏好，且只在用户要求时保存长期修改。这是助理资料使用契约，不能推导为整个产品所有后台入口的行为。[workspace.zh-CN.md:10](../reference/shandianshuo/shandianshuo/dsh-adapter/prompts/workspace.zh-CN.md#L10)。

附带的 Ghidra 文件确有 `input_correction_learning` 的观察、词典写入、模型结果解析和撤销函数。例如 `effective_system_prompt` 文件仅能看出从配置取有效 prompt 的部分分支，不能从函数名反推出完整风格归纳器。其反编译材料是函数级 C 产物，不是原始 Rust 源码。[反编译函数索引](../reference/shandianshuo/shandianshuo/ghidra_decompile/_index.tsv)、[有效 prompt 函数](../reference/shandianshuo/shandianshuo/ghidra_decompile/0x100dbd60c___ZN24shandianshuo_desktop_lib25input_correction_learning23effective_system_prompt17h1baa90b5a58df6caE.c#L1)。

F09 借鉴其可读规则与资料分工：姓名纠正交给 F08、日期修改留在本次内容、句式/语气候选才进入表达偏好。首版继续用现有 SQLite 保存证据和规则，无需照搬文件资料库或助理工具体系。现有材料不足以证明“用户改一句话就会自动改写 STYLE.md”。

## OpenTypeless：显式风格和场景 prompt 的参考

`llm/prompt.rs:85` 的 `ContextPromptOptions` 分开 `personal_style_prompt/mapped_scene_prompt/active_scene_prompt/polish_custom_prompt`。`:200` 起按不同层拼装；场景已指定输出形态时跳过内置 polish style，选文模式跳过场景模板；`:217` 单独追加显式个人风格。基线声明后续风格层不得覆盖保真、任务、语言和纯输出约束。这是可直接阅读的 prompt 组织机制。[参数及分层实现](../reference/opentypeless/src-tauri/src/llm/prompt.rs#L85)、[场景与个人风格层](../reference/opentypeless/src-tauri/src/llm/prompt.rs#L200)。

2026-11-07 进一步核对实际调用链：`pipeline.rs:2284` 从配置解析映射场景、用户当前激活场景和自定义 prompt，构造 `PolishRequest`；`llm/openai.rs:46` 调用 prompt builder。**此生产调用的 `personal_style_prompt` 在第 51 行明确传空字符串**，不能因 builder 存在这个参数就宣称已经接入个人风格档案。当前可证的实际入口是场景模板和自定义润写指令。[请求组装](../reference/opentypeless/src-tauri/src/pipeline.rs#L2284)、[实际模型调用](../reference/opentypeless/src-tauri/src/llm/openai.rs#L46)。前端内置模板在 [builtinScenes.ts:9](../reference/opentypeless/src/lib/scenes/builtinScenes.ts#L9)，包括轻清理、会议笔记、职业邮件、客服回复、技术解释等；按应用生成通用风格规则的实现位于 [context_policy.rs:20](../reference/opentypeless/src-tauri/src/llm/context_policy.rs#L20)。

对 F09 的进一步启发：将“已有偏好如何应用到润写”与“偏好如何产生”分开。前者可以先以明确配置的规则检验 prompt 注入是否有效，后者再接编辑证据与候选验证；两者共用同一条润写路径。手动规则验证通过不代表自动学习已经完成。

`commands/dictionary.rs:90` 的 correction rules 是显式列表、新增、编辑、启停与删除操作；不能仅凭这些 CRUD 就认定会从所有编辑里自动提取规则。[correction 管理](../reference/opentypeless/src-tauri/src/commands/dictionary.rs#L90)。其自身规格也将个人风格描述为显式 Scenes，并明确不做静默历史风格提取；规格用于辅助界定范围，具体实现仍以上述源码为准。[显式个人风格规格](../reference/opentypeless/docs/2026-07-11-typeless-feature-completion-p0-p1-spec.md#L970)。

F09 借鉴作用域选择和明确的 prompt 层级；保留当前 `WritingStyle/CustomInstructions`，自动学得偏好另设低优先级层。不直接复制 OpenTypeless 的通用 prompt，因为它含“去掉句末句号”等自身产品默认，与当前 Typeless/SayRel 基线不等价。

## Typeless：优先复用的基准

本地样本为 Typeless 2.10.0。以下读的是格式化后的客户端代码；`/user/traits` 的云端归纳与生成端个性化算法没有包含在这批源码中。

| 环节 | 源码证据与实际行为 | 对 F09 的处理 |
| --- | --- | --- |
| 插入后启动 | `BHIm7wKJ.mjs:4785` 的 `ur` 在插入后，对可编辑目标调用 `pr`；`pr:4908` 延迟 200ms 调 `startTrack`。翻译和 Ask anything 原位替换也有入口。 | 复用“先插入、再核实、再观察”；首版只覆盖普通口述是本地范围收敛，不声称原版只学口述。 |
| 开始条件 | `main.index.deobf.js:18731` 的 `startTrack` 先清理旧会话、检查上下文策略，再确认 active application、可编辑输入和插入文本确实存在。 | 沿用安全检查及单会话清理，不仅以键盘事件判断插入成功。 |
| 观察与计时 | `main:18567` 的 tracker 设置 15 秒 timer；`main:18631` 编辑键回调在最近内容已不含原插入文本时重置 timer。`main:12800` 的焦点轮询默认 1 秒，编辑键另经 100ms debounce 触发读取。 | 保留空闲续期语义；F08 的固定 15 秒、1.5 秒稳定判定是 SayRel 路径，不能当成同一个算法。 |
| 结束原因 | `main:18575` 在目标变化时先检查最后快照再停止；`main:18631` 记录单独 Enter 的时间；后续大范围变化可触发 `press_enter`；清空、超时也触发相应检查。 | 记录观察结束原因；Enter 和焦点切换不证明已发送或用户认可。 |
| 修改过滤 | `main:18846` 的 `checkEditedText` 跳过空白、仍包含原插入文本和大范围修改。`main:18949` 比较前 1000 JS 单位，移除换行/部分零宽字符；整字段长度降至原来的 20% 以下、移除量超过比较原文 50%、增删总量超过比较原文 2 倍时判大改。 | 逐条移植前需核对短文本、表情与段落修改。原版归一化会忽略部分格式变化；本地格式学习不能直接沿用这一结果判断“无修改”。 |
| 上报 | `main:18683` 将 `refined_inserted_text`、`original_input_box`、`edited_input_box`、应用、设备环境及模式加密后 POST `/user/traits`。响应可含 `auto_add_dictionary`。 | 可借鉴修改对和上下文协议，不能据此推断云端如何分类、累计或自动生效。F09 仅传有归因的局部编辑属于本地适配。 |
| 开关与统计 | `DOsqn1Op.js:8174` 拉 `/user/personal_stats`；`:8183` 通过 `/user/update_settings` 的 `personal_auto_style_on` 更新开关；失败保留旧数据。 | 开关、统计、学习样本是三个职责。当前 Go 项目没有对应服务，应接本地真实状态，不能伪装原服务成功。 |
| 图表 | `DgIickWL.mjs:158950` 的 `Ax1` 在无数据时造 14 个占位扇区；有数据时读取 `display_name/category_id/icon/learning_ratio`；`:159241` 使用服务端 `total_learning_ratio`。 | 纠正旧提案“固定 14 类”的说法；只复用样式，不自创分类完成百分比。 |

源码入口：

- [编辑追踪与修改分析](../reference/Typeless/analysis/deobfuscated/main.index.deobf.js#L18567)。
- [插入与延迟启动](../reference/Typeless/analysis/beautified/renderer/static/mjs/BHIm7wKJ.mjs#L4785)。
- [个性化设置与统计请求](../reference/Typeless/analysis/beautified/renderer/static/js/DOsqn1Op.js#L8174)。
- [个性化图表数据映射](../reference/Typeless/analysis/beautified/renderer/static/mjs/DgIickWL.mjs#L158950)。

注意：tracker 内可见的禁止采集条件是上下文策略 `ka(userData)`；该类没有直接读取 `personal_auto_style_on`。设置页写“停止学习”不能单独证明关闭后没有任何客户端编辑采集。Go 版关闭时停止采集、后台学习和应用，是需要明确实现并验证的本地语义。

## 当前项目：可直接落地的接入位置

SayRel 可读蓝本 `/Users/yohoia/Desktop/Yohoia/SayRel/src/main/services/dictionaryLearning.ts:22` 只实现短词候选与 `finalEditedText`，`src/shared/settings.ts:68` 只有显式 `writingStyle/polishLevel/customInstructions` 等设置；没有发现可直接移植的表达规则学习器。Go 当前实现与此相符。

| 位置 | 已有能力 | F09 应如何接入 |
| --- | --- | --- |
| [learning.go:134](../internal/learning/learning.go#L134)、[edit_learning.go:31](../internal/learning/edit_learning.go#L31) | 安全快照、UTF-16 局部锚点；词典会话观察 | 抽共享观察模块；同一份快照分给 F08 短词筛选与 F09 句子证据。F08 完成候选后不能提前结束 F09 观察。 |
| [app.go:348](../internal/app/app.go#L348)、[native/keyboard.go:12](../native/keyboard.go#L12) | 原生事件已有 `Combination`；F08 adapter 只保留 `Key/Pressed` | F09 需要透传组合键，才能区分 Enter/Shift+Enter；复用现有 Swift，无需凭空重写原生层。 |
| [flow.go:674](../internal/flow/flow.go#L674) | F08 采集由 `DictionaryLearning` 控制，成功插入后启动 | F09 独立启停；要求普通口述、润写成功、原生插入且验证成功；不把 ASR 回退原文或未知插入作为表达证据。 |
| [session_context.go:64](../internal/flow/session_context.go#L64) | 开录冻结应用上下文，重试保留原目标 | 用于规则作用域；观察前核对插入目标与来源，避免开录在邮件、交付到聊天后把编辑学到邮件。 |
| [refine.go:6](../internal/providers/refine.go#L6)、[refinement_prompt.go:44](../internal/providers/refinement_prompt.go#L44) | 显式风格、用户指令、raw/light/strong 预算及保真约束 | 自动偏好独立输入；仅本地选用，优先级低于明确指令与编辑预算，raw/练习不注入。 |
| [history.go:43](../internal/history/history.go#L43)、[:306](../internal/history/history.go#L306) | 分层历史元数据；删除/清空/保留清理 | 保存规则 ID/版本供解释；删除路径同步清证据，不让旧后台任务重建已删除数据。当前没有 F09 表或删除关联实现。 |
| [info_pages.go:54](../ui/hub/info_pages.go#L54) | Typeless 风格的个性化空状态 | 换成真实模式、规则数、证据和可撤销操作；采用已有 UI token，不照搬其他产品的整套页面。 |

## 应用于 F09 的结论

建议保留现有提案的“局部编辑证据 → 可读候选规则 → 独立证据验证 → 按作用域注入 → 用户管理”主线，缩小首版范围并补齐来源说明：

1. 以 Typeless 的观察生命周期为基线，以 SayRel 的局部锚点和输入校验为可读移植蓝本。
2. 借鉴 Wispr 的模式/场景过滤、本地偏好回退与 epoch 防过期回写；当前口述交付无需等待学习请求。
3. 借鉴闪电说的 STYLE/DICTIONARY/事实分工；F09 学表达，F08 学词，业务事实不自动提升为风格。
4. 借鉴 OpenTypeless 的显式偏好优先级和场景作用域，不把手动 prompt 模板记为已实现自动学习。
5. 学习界面先显示“形成了哪些偏好、来自哪些编辑、何时生效、如何撤销”。保留 Typeless 视觉规范，不制造学习完成百分比。

仍缺的关键依据是完整自动表达归纳算法。四款产品没有提供可直接移植的整个闭环；已有研究笔记中的 Inbox Zero/CIPHER/PROSE 可继续作为机制参考，但本轮没有重新核查其线上版本。旧方案中的 **3 个会话 / 2 个自然日、2 次反证、50 次日限额和保留期**均不是本批产品共同规则。遵循 AGENTS.md 的“不编造”要求，本轮将这些保留为待核定适配参数，不写入应用默认值，不把静态分析记成 F09 验收。

以上为源码调研时的结论。用户随后要求制作 F09，当前实施入口统一为[实施方案 v1.1](f09-implementation-spec.md)及[实施前核对](f09-implementation-readiness.md)，采用先规则应用、再共享采集、后受控自动学习的顺序。规则学习 prompt、阈值和自动目录属于明确标注的本地适配，不将其记成参考产品算法；早期提案的阶段编号不再作为开发依据。
