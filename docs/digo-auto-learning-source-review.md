# Digo 更正学习与替换规则源码核查

核查日期：2026-11-10。范围：用户放入 `reference/Digo/` 的本地资料。本报告用于讨论 SayRel 的词汇学习改进；未修改产品代码，也不把 Digo 作为 Typeless 之外的新产品基准。

## 1. 结论

Digo 可确认的链路是：**用户在历史中选中识别错误的文字，提交正确写法 → 本地计算一次修改及可复用的 `from → to` 规则 → 保存规则并更新历史 → 后续转写结果经本地后处理自动替换**。这是显式纠错后记忆替换，不能表述为已经证明它会在外部应用持续监听用户编辑、自动识别专有名词并加入 ASR 热词库。直接调用可见于 [SaidPage.remember](../reference/Digo/rea-digo/pseudocode/functions/0x1001a4268.c#L154)、[规则保存](../reference/Digo/rea-digo/pseudocode/functions/0x1001a4268.c#L196) 与 [后处理应用](../reference/Digo/rea-digo/pseudocode/functions/0x1001956fc.c#L112)。

对 SayRel 最有价值的是“**一次修改**”与“**以后应用的学习结果**”分开表示，以及对英文完整词、空格和中英文交界的处理。Digo 没有给出可直接解决 SayRel 中文词边界、输入法组词中间态或外部应用编辑归属的完整算法。直接照搬其全局替换，反而可能把普通内容修改固化为永久纠错规则。

## 2. 样本和证据边界

- 版本：Digo **1.1.3，build 29，`com.reyn.digo`，arm64**，见 [Info.plist](../reference/Digo/rea-digo/native/Info.plist#L15)。
- 本轮计算 `reference/Digo/digo.dmg` SHA-256：`86d6c242699b8de29c55414973ab1ed837d9da560f631ec014adaf8ac0754c78`。
- 逆向证据包记录的 Mach-O SHA-256：`a84bf096a8fff1f26185f56ddb302d8e845d467c643aa0c3168e9b61b8fc8af3`，见 [证据包](../reference/Digo/rea-digo/native/rea_evidence_bundle.json#L1)。这是既有逆向工具对其目标的记录，本轮未重新挂载 DMG 验证其中二进制哈希与该目标一致。
- 已先读 `rea.md`，再沿符号索引核对 `pseudocode/functions/`。原始 Swift 源码不可得，重建接口来自 Swift mangling，伪代码来自 Hopper；文件头还明确提示无法提供完整函数体范围。不能把寄存器变量或工具猜测的类型直接当成原版 Swift 局部变量名。见 [资料边界](../reference/Digo/rea-digo/README.md#L39) 与 [函数头](../reference/Digo/rea-digo/pseudocode/functions/0x1000cf55c.c#L1)。
- 本轮只做静态核查，没有启动 Digo，没有录音、读取实际用户历史/凭据、调用服务商或进行实机验收。

下文“确认”表示本地调用/数据操作可见；“推断”表示从可见逻辑推导；“未证实”不代表证明该功能不存在。

## 3. 触发和采集范围

历史 UI 的 `SaidPage.Fix` 带有 `entryID/from/range/rect/to`，符号索引给出对应 getter 和初始化接口；字面量提示用户选择认错的文字。提交入口是 `FixPanel` 的输入框 `onSubmit` / 按钮回调，取出绑定的 `Fix` 并调用传入处理函数。见 [Fix 字段](../reference/Digo/rea-digo/analysis/symbols/function_index.txt#L6590)、[选错字提示](../reference/Digo/rea-digo/analysis/strings/app_cstring.txt#L666)、[提交回调](../reference/Digo/rea-digo/pseudocode/functions/0x1001ae56c.c#L16)。

`SaidPage.remember` 使用该历史条目的文本与选区调用 `Correction.plan`，拿到可选规则后调用 `Correction.remember`、写入 `AppSettings.replacements`；再调用 `Correction.rewrite`、`HistoryStore.update` 更新本条历史。见 [计算与规则判定](../reference/Digo/rea-digo/pseudocode/functions/0x1001a4268.c#L128)、[保存及重写](../reference/Digo/rea-digo/pseudocode/functions/0x1001a4268.c#L176)。

**确认的原文来源是它自己的历史条目和用户指定的选区。** 本轮在符号与调用中没有确认与此对应的外部应用插入后编辑监听链路，因此没有可移植的追踪超时、焦点切换、IME 上屏稳定或跨目标隔离实现可在这里直接归因于 Digo。

## 4. 候选与规则怎样产生

`Correction.plan(from:to:in:at:)` 的返回值本身有两部分：`selection: PostProcessor.Edit?` 和 `rule: Replacement?`。它首先对两边进行空白/换行裁剪及非空检查，然后使用 NSString 的长度、选区和子串操作处理 UTF-16 坐标。对选中原文与 `from` 进行大小写无关比较，并继续处理选区首尾空白。见 [函数接口和裁剪](../reference/Digo/rea-digo/pseudocode/functions/0x1000cf55c.c#L24)、[选区范围检查](../reference/Digo/rea-digo/pseudocode/functions/0x1000cf55c.c#L162)、[原文比较](../reference/Digo/rea-digo/pseudocode/functions/0x1000cf55c.c#L289)、[空白处理](../reference/Digo/rea-digo/pseudocode/functions/0x1000cf55c.c#L356)。

随后能看到向两侧扩展 ASCII 字母/数字、拼接扩展前后片段和更正文本的逻辑，并使用同一套替换正则核对原文匹配的位置与长度；匹配后构造本次 Edit 和可复用 Replacement。见 [字母边界扫描](../reference/Digo/rea-digo/pseudocode/functions/0x1000cf55c.c#L640)、[拼接与精确范围验证](../reference/Digo/rea-digo/pseudocode/functions/0x1000cf55c.c#L695)。

**可借鉴的推断**：英文词只改几个字母时，应优先把错误与正确的完整词建立关联，避免记住任意子串。这里的扫描条件是 ASCII，不能据此声称已经恢复中文分词或中文专名补全。对于“商店 → 青煵书店”这样的修改，Digo 此处没有提供已核实的中文实体提取方案。

还应注意：`plan` 在缺少选区、负坐标或越界等分支可以返回“没有 selection Edit，但存在原始 `from/to` 规则”。这适合其显式手动规则语义，**不能把它当作自动学习的严格证据门禁照搬**。例如缺少选区时的构造见 [可选选区分支](../reference/Digo/rea-digo/pseudocode/functions/0x1000cf55c.c#L81)，越界分支见 [范围检查后的规则构造](../reference/Digo/rea-digo/pseudocode/functions/0x1000cf55c.c#L162)。SayRel 自动采集时仍必须核实“错误来自本次插入，正确文本来自用户对同一段的最终修改”。

## 5. 去重、确认、存储和撤销

`Replacement` 是 `id: UUID/from: String/to: String`，不是只保存正确词的词条，也没有在这个结构中显示置信度、观察次数、来源应用、会话或撤销前值。见 [Replacement 字段](../reference/Digo/rea-digo/api/api_reference.swift#L1933)。

`Correction.remember` 的可见处理为：

1. 裁剪两边空白；任一边为空或两边相同，则返回原列表。
2. 按 `from` 做大小写无关查找；已存在则更新其 `to`，保留这条规则；不存在则生成 UUID、追加规则。

见 [裁剪与不变过滤](../reference/Digo/rea-digo/pseudocode/functions/0x1000d03cc.c#L30)、[查找与覆盖](../reference/Digo/rea-digo/pseudocode/functions/0x1000d03cc.c#L74)、[新增](../reference/Digo/rea-digo/pseudocode/functions/0x1000d03cc.c#L119)。这里是用户明确提交后的确定性记忆；没有在所读函数里看到 LLM 语义审查或多次出现后再提升的机制。

保存由 `AppSettings.replacements.didset` 创建 `JSONEncoder` 编码 `[Replacement]`，随后 `NSUserDefaults.setObject`；初始化从 defaults 的 Data 经 JSONDecoder 解码，无数据或解码失败回到 starterReplacements。见 [写入](../reference/Digo/rea-digo/pseudocode/functions/0x100057d30.c#L20)、[读取及回退](../reference/Digo/rea-digo/pseudocode/functions/0x10005b344.c#L433)。伪代码中的默认键字符串未在这段函数里清晰恢复，本报告不猜键名，也不把编码失败时的行为描述成已确认的事务回滚。

Settings 的 `TextCard.add` 也复用相同 `Correction.remember` 和 settings 持久化，说明手动规则与历史更正共用规则存储。见 [手动加入](../reference/Digo/rea-digo/pseudocode/functions/0x1001d90dc.c#L17)。本轮未恢复完整删除按钮回调或学习事务撤销链路，不能宣称它具备 SayRel 当前“候选确认/忽略/撤销”整套语义；修改已有 `from` 会覆盖 `to`，尤其需要保留旧值才能实现可靠撤销。

## 6. 后续到底怎样生效

`AppSettings.postProcessingOptions` 读取 replacements 对应的 Published keypath（与其 didset 一致），AppController 的后处理调用 `PostProcessor.process`；后者创建 `replacementEdits` 并 `apply`。这证明规则作用于识别后的文字后处理。见 [Options 读取](../reference/Digo/rea-digo/pseudocode/functions/0x100052e9c.c#L45)、[主流程后处理](../reference/Digo/rea-digo/pseudocode/functions/0x100033454.c#L11)、[规则执行](../reference/Digo/rea-digo/pseudocode/functions/0x1001956fc.c#L112)。

`replacementEdits` 对规则两侧都有 `foldedToSimplified` 和正则处理；不是简单对整串做裸 `replaceAll`。正则构造会转义用户字符、处理空格为 `\s*`、在部分中英文交界加入可选空白，并按字符类别添加 ASCII 字母数字边界，使用大小写无关选项。见 [规则转换](../reference/Digo/rea-digo/pseudocode/functions/0x1001943b8.c#L87)、[空白与转义](../reference/Digo/rea-digo/pseudocode/functions/0x100193ddc.c#L217)、[前边界](../reference/Digo/rea-digo/pseudocode/functions/0x100193ddc.c#L272)、[后边界与编译](../reference/Digo/rea-digo/pseudocode/functions/0x100193ddc.c#L304)。

正则缓存带 NSLock，缓存数量达到 `0x7d1`（2001）时清空再存。**这是正则缓存阈值，不能当作用户规则数量上限或学习容量**。见 [缓存](../reference/Digo/rea-digo/pseudocode/functions/0x1001941f0.c#L28)。

多词/短语以 String 保存，正则逐字符转义并容许空白，机制上不局限单个英文单词。候选编辑还带有 `rule` 序号，并有针对 `(edit, rule)` 的排序实现；最终 `apply` 先排序再对 NSMutableString 按范围替换。因此已经有多条规则的编辑排序机制，不能描述为完全无保护的按列表裸替换。本轮没有完整恢复所有重叠匹配、同起点不同长度及同范围规则的优先顺序，不宣称其保证最长词优先或冲突永不误伤。见 [候选排序](../reference/Digo/rea-digo/pseudocode/functions/0x100191668.c#L1)、[排序比较分支](../reference/Digo/rea-digo/pseudocode/functions/0x100192000.c#L25)、[最终应用](../reference/Digo/rea-digo/pseudocode/functions/0x100194bec.c#L27)。这些保护解决匹配与坐标问题，不能判断语义：若永久保存“商店 → 青煵书店”，之后另一句话里的普通“商店”仍可能被错误替换；这是机制推断，不是本轮运行 Digo 得到的实测。

旧报告称有“热词列表注入”和 sherpa 热词支持。其底层 `SherpaOnnxRecognizer.reset(hotwords:)` 确实存在，但本轮没有追通 **AppSettings.replacements → 学习目标词集合 → ASR prompt/hotwords** 的调用，因此只确认底层能力，不能确认学习规则已经喂回 ASR。中文热词模板还可能属于静态链接的 ASR 库；仅有模板或第三方函数不能证明应用级集成。见 [旧报告](../reference/Digo/rea-digo/rea.md#L431)、[热词接口索引](../reference/Digo/rea-digo/analysis/symbols/function_index.txt#L7508)。本轮同样没有确认学习结果作为 LLM 润写约束的独立链路。

## 7. 中文、可靠性与隐私边界

| 项目 | 能确认的事实 | 对 SayRel 的含义 |
| --- | --- | --- |
| 编辑归属 | 从自己的历史条目和明确选区计算 | 来源明确，但不解决外部应用追踪；自动链路仍要绑定插入会话/窗口/元素 |
| 中文词边界 | 有繁简折叠，所读 plan 边界扩展为 ASCII 扫描 | 繁简兼容不等于中文分词；仍要处理共有汉字导致的截词和完整专名 |
| IME | 显式提交历史纠错，未找到对应自动监测证据 | 不能用它替代当前 hasMarkedText、稳定快照、活动续期保护 |
| 误学抑制 | 非空、不同、按 from 去重；用户明确提交 | 如果改成静默自动入库，证据标准需额外提高；内容重写不应自动变成全局替换 |
| 规则应用 | 识别后确定性正则替换，含 ASCII 边界及空白兼容 | 可以稳定修复同样错词，也可能全局误伤；应先确认，保留错误来源和撤销记录 |
| 模型与数据 | 所读纠错计算和规则保存没有模型调用 | 只可称该已核实路径本地；不能据此声称整个 Digo 不向云端发送音频/文本 |
| 撤销 | 本轮未恢复完整学习撤销实现 | SayRel 保留自己的确认/忽略/持久化/撤销闭环，不按 Digo 简化 |

表中事实均来自前述调用；风险和建议是对 SayRel 的本地设计推断，不是 Digo 官方质量承诺或已测行为。

## 8. 建议如何吸收

1. **吸收表示方式**：采集到的本次 Edit、可学习的错误/正确词对、最终确认的正确词，分别记录；一处文本改好了不自动等同于已建立长期规则。
2. **吸收英文边界经验**：在已有候选提取中验证完整英文 token、空格和中英文交界；补充反例，防止 `Go` 之类短串污染更长单词。具体参数属于 SayRel 本地方案。
3. **保留现有候选确认**：Digo 的直接记忆有明确手动提交前提。SayRel 自动监听得到的信号更弱，应继续走候选确认/忽略，而不是借此改成静默全局替换。
4. **区分词典与纠错规则**：正确词可作为 ASR 热词和润写保护词；`from → to` 是另一种有误伤风险的长期行为。当前研究不授权新增规则管理或手动风格功能，不能把这个参考结构直接暴露成新的产品模块。
5. **不要照搬缺证据回退**：Digo 手动入口允许没有可用 selection 时仍生成规则；SayRel 自动入口在无法核实原文与编辑归属时应丢弃或等待更可靠快照。

本报告为研究资料；没有建议替换 Typeless UI、默认值或存储契约，也没有把上述本地建议记为已实现、已批准或实机验收。
