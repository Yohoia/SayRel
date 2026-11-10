# Offhand 本地自动学词源码核查

2026-11-10。研究对象为 `reference/offhand/` 新加入的 Offhand 0.5.5 资料。仅用于讨论 SayRel 已保留的本地词典学习扩展，不替代 Typeless 2.10.0 产品基准，不构成修改学习策略或新增风格管理的实施决定。

## 1. 结论与证据范围

Offhand 最值得参考的是：**将“正确词条”和“误听证据”分开保存；在改后文本上找中文词边界；自动学习保持可撤销且记住用户拒绝。** 它不是依靠一个 LLM 从整段改写中直接抽词。可见编辑学习主体是本地字符差异、系统分词、拼音相似度和规则过滤；最终确认计数、误听提示选择位于 Cython 编译模块。

对罕见中文新词仍有实际限制：本轮真实系统分词检查中，`青南书店 → 青煵书店` 在空词典时只得到 `青南 → 青煵`；词典已有完整的“青煵书店”时才得到完整词。它可以帮助提高候选精度，但不能直接当作中文专名完整提取的现成答案。详见第 7 节。

先读了资料包总报告，再核查实际代码。证据分层如下：

| 证据 | 本轮可确认的范围 |
| --- | --- |
| `module-context/learner.py`、`dictionary.py`、`hanwords.py`、`module-core/app.py` | 实际明文 Python，调用及函数体可直接核查；不是仅供参考的伪实现 |
| `module-polish/mishears.cpython-312-darwin.so` | 编译模块；有已有内省清单、常量和函数签名，当前没有该模块完整 Python 函数体 |
| `analysis/cython_api_digest.txt` / `cython_function_inventory.md` | 资料包先前内省结果，属于已有分析证据；不能冒充本轮执行结果 |
| 本轮纯函数检查 | 执行实际 `learner.py`、`hanwords.py`、pypinyin 与系统 CoreFoundation 中文分词，未执行 AX 读屏、录音、模型调用或正式应用 |
| `rea.md` | 用于定位；“设置页候选挖掘”“两段确认”等结论仍按可见调用及本轮验证限制分别标注 |

固定对象：安装包 `Offhand-0.5.5-macOS-arm64.dmg` SHA-256 为 `a114f39d663f48a5d96fff48c78a6eb301b55d84951524347c6a2bb00f4bcce7`，本轮重新计算一致。学习文件 `learner.py` 为 `a5bd1c910c7118503bba25e16cfe47c628443d1052a30aaa853f562bead0af25`；`dictionary.py` 为 `4b796501a408e2e59fb06cd1bd8763fec25588204c97717425768351c335422b`；编译 `mishears` 为 `9c5fe814f7dae86efee3c51698fba34d01f072022a2cffe3721edd46ff64cdf1`。版本和资料分层说明见 [rea.md:1](../reference/offhand/rea-offhand/rea.md#L1)、[rea.md:178](../reference/offhand/rea-offhand/rea.md#L178)。

## 2. 触发与观察：只追踪本次成功粘贴后的目标输入框

生产条件为：粘贴结果是 `pasted`、模式为 `dictate`、`auto_learn` 开启、录音屏幕上下文 URL 不属于私密页面，然后调用 `EditWatcher.watch(final_text, session_id=...)`。翻译模式和仅复制剪贴板不会进入这条学词调用。默认 `auto_learn=True`；改后原文留存 `keep_edited_text=False`。来源：[app.py:1505](../reference/offhand/rea-offhand/module-core/app.py#L1505)、[config.py:97](../reference/offhand/rea-offhand/module-core/config.py#L97)。

`watch()` 获取**出字后**当前焦点元素，并按该元素 PID 检查可否学习，避免录音过程中切换应用后用旧应用身份判断。随后固定观察这个元素的 `AXValue`，最多 15 秒，轮询间隔 0.8 秒；AX 调用超时 0.3 秒。没有读取每次按键，也没有逐个 IME 事件追踪。来源：[learner.py:22](../reference/offhand/rea-offhand/module-context/learner.py#L22)、[learner.py:419](../reference/offhand/rea-offhand/module-context/learner.py#L419)、[learner.py:496](../reference/offhand/rea-offhand/module-context/learner.py#L496)。

观察期间输入框失效或清空时，使用此前最后一次读到的内容；新口述替换旧观察时，旧条整次不算。`generation` 避免旧观察回调污染新会话。回调显式携带观察时的 `session_id`，而非只取当前全局会话。来源：[learner.py:444](../reference/offhand/rea-offhand/module-context/learner.py#L444)、[learner.py:468](../reference/offhand/rea-offhand/module-context/learner.py#L468)、[learner.py:480](../reference/offhand/rea-offhand/module-context/learner.py#L480)。

应用排除复用读屏规则：终端、密码管理器、用户排除应用、自身窗口和未知 PID 不观察。来源：[context.py:258](../reference/offhand/rea-offhand/module-context/context.py#L258)、[app.py:1537](../reference/offhand/rea-offhand/module-core/app.py#L1537)。边界是：`learner._ax_value` 自身只是读 `AXValue`，没有独立角色/安全输入判断；私密网页判断取自录音上下文，不能据此认定它已覆盖同一浏览器中途跳转所有敏感页面的情况。

## 3. 从差异得到候选：先可靠定位，再处理中文边界

`_locate()` 先找完整原文；找不到时，以最长公共片段作锚点，至少匹配 `max(2, len(pasted)//3)` 字，再截取可能的修改区域。比较的是输入框值中的对应区域，而非无条件把整个窗口内容当作用户修改。来源：[learner.py:120](../reference/offhand/rea-offhand/module-context/learner.py#L120)。这仍是文本启发式：重复内容、多段相同文字或极短原文不能保证位置唯一，也没有原生插入 range 锚点。

`find_corrections()` 用 `difflib.SequenceMatcher(autojunk=False)` 获得字符差异；中文只接受 `replace`，中文纯插入/删除跳过；候选最多 3 个，超过则整次丢弃。撤回原有词典/提示替换另走 `reversible_pairs`，不经过普通新词过滤，也不反向学习。来源：[learner.py:136](../reference/offhand/rea-offhand/module-context/learner.py#L136)。

词边界处理分三步：

1. 在改后文本中优先寻找已知词典词/行业词库完整词。包含关系选唯一最长词，互不包含的重叠歧义直接放弃；再用 diff 将完整词边界映回改前文本，映射不唯一时放弃。[learner.py:241](../reference/offhand/rea-offhand/module-context/learner.py#L241)、[learner.py:267](../reference/offhand/rea-offhand/module-context/learner.py#L267)。
2. 未命中已知词时，等长中文替换在**改后的正确文本**上调用系统分词，按其词范围扩展并映回改前。避免听错字把分词边界本身切坏。单字可与相邻单字组成双字词，但不吞旁边已有的完整词。[learner.py:288](../reference/offhand/rea-offhand/module-context/learner.py#L288)、[learner.py:315](../reference/offhand/rea-offhand/module-context/learner.py#L315)。
3. 分词不可用等情况回退为启发式：短中文连续片段最长 4 字可当整词；长串只改一字时尝试和邻字组成词，跳过一组常见虚词。[learner.py:203](../reference/offhand/rea-offhand/module-context/learner.py#L203)。

系统分词使用 `CFStringTokenizer`，明确将 UTF-16 索引转换为 Python 字符索引，处理 emoji 占两个 UTF-16 单元的问题。来源：[hanwords.py:30](../reference/offhand/rea-offhand/module-context/hanwords.py#L30)。

## 4. 过滤与确认：拼音相近是约束，不是语义判定

可见过滤包括：词字符合法、正确词最多 8 字、一般长度差最多 2 字、短英文缩写最多差 3 字、大小写修改不算、数字/时间相关汉字排除、中文两侧均至少 2 字、日常功能字短语排除、英文普通词需拼写相近、中文拼音相似度至少 0.6，并要求两侧脚本集合一致。来源：[learner.py:24](../reference/offhand/rea-offhand/module-context/learner.py#L24)、[learner.py:65](../reference/offhand/rea-offhand/module-context/learner.py#L65)、[hanwords.py:15](../reference/offhand/rea-offhand/module-context/hanwords.py#L15)。

拼音方法是 `pypinyin.lazy_pinyin` 不带声调结果拼接后，再算 `SequenceMatcher.ratio()`；不是向量模型、词性识别或 LLM 语义审查。两侧脚本集合相同不等于拒绝所有中英混合串，但当前扩词边界仍可能截断混合专名。来源：[learner.py:58](../reference/offhand/rea-offhand/module-context/learner.py#L58)、[learner.py:95](../reference/offhand/rea-offhand/module-context/learner.py#L95)。

通过抽取后，生产 `_learn()` 先处理反向纠正、已拒绝词、现有长词片段和手动别名，然后调用 `mishears.confirm_edit(wrong,right,session_id)`；只有返回确认且正确词尚不存在才新增 `source="auto"` 的词条，**不把错误写法加为这个自动词条的 alias**。来源：[app.py:246](../reference/offhand/rea-offhand/module-core/app.py#L246)。

此处的“确认”是多次证据累计，并非逐词确认弹窗。源码注释称“两段确认”，既有内省常量是 `MIN_SEEN=2`、`MIN_SEEN_COMMON=3`；但编译模块内部如何区分普通词、是否按 session 去重、计数持久化和过期的全部分支，本轮未重新执行验证，不能仅根据参数名推导完整语义。来源：[app.py:2002](../reference/offhand/rea-offhand/module-core/app.py#L2002)、[cython_api_digest.txt:969](../reference/offhand/rea-offhand/analysis/cython_api_digest.txt#L969)。

## 5. 保存、反悔和后续使用

词典 `dictionary.json` 格式版本 1，包含 `term/aliases/category/source/added_at/pronoun`，大小写和连续空白归一去重；读取损坏文件会报错并保留原文件，而非按空词典覆盖。保存先写同目录临时文件、flush/fsync，再原子替换。写入成功后才更新内存并重建引擎；统一锁避免设置页与学习线程互相覆盖。来源：[dictionary.py:22](../reference/offhand/rea-offhand/module-context/dictionary.py#L22)、[dictionary.py:55](../reference/offhand/rea-offhand/module-context/dictionary.py#L55)、[config.py:210](../reference/offhand/rea-offhand/module-core/config.py#L210)、[app.py:595](../reference/offhand/rea-offhand/module-core/app.py#L595)。

新增词后显示“记住了”并提供撤销；正在录音或整理时延后显示。撤销会 `forget()` 正确词并 `reject_term()` 自动提示，而非仅删除界面行；`forgotten` 保存规范词 SHA-256 摘要，阻止再次自动学回。手动重新添加会移出 forgotten。来源：[app.py:2024](../reference/offhand/rea-offhand/module-core/app.py#L2024)、[app.py:2116](../reference/offhand/rea-offhand/module-core/app.py#L2116)、[dictionary.py:88](../reference/offhand/rea-offhand/module-context/dictionary.py#L88)、[dictionary.py:126](../reference/offhand/rea-offhand/module-context/dictionary.py#L126)、[dictionary.py:204](../reference/offhand/rea-offhand/module-context/dictionary.py#L204)。该摘要是拒绝比对用，不应解释为对短词字典攻击的保密保证。

后续应用实际分开：

| 数据 | 使用位置 |
| --- | --- |
| 正确词条 | `dictionary.hotwords()` 只返回正确写法；与行业词库去重，个人词优先，最多 5000 条，传豆包流式/整段识别。[dictionary.py:146](../reference/offhand/rea-offhand/module-context/dictionary.py#L146)、[app.py:570](../reference/offhand/rea-offhand/module-core/app.py#L570)、[app.py:652](../reference/offhand/rea-offhand/module-core/app.py#L652)、[doubao_file.py:204](../reference/offhand/rea-offhand/module-voice/asr/doubao_file.py#L204) |
| 本地 Whisper 词提示 | 从已确认词中按最近成功口述中的出现次数、新增时间排序，在 120 字预算内挑完整词。[whisper_local.py:60](../reference/offhand/rea-offhand/module-voice/asr/whisper_local.py#L60) |
| 词典术语表 | `glossary()` 进入润色请求；自动来源历史 alias 在迁移未完成时也被屏蔽。[app.py:1547](../reference/offhand/rea-offhand/module-core/app.py#L1547)、[pipeline.py:481](../reference/offhand/rea-offhand/module-core/pipeline.py#L481) |
| 自动误听对 | 独立 `mishears.json`，经 `hints(raw,known_terms)` / `rejected_pairs()` 进入模型提示；自动词不附 alias，避免直接全局替换。[app.py:494](../reference/offhand/rea-offhand/module-core/app.py#L494)、[app.py:556](../reference/offhand/rea-offhand/module-core/app.py#L556)、[app.py:240](../reference/offhand/rea-offhand/module-core/app.py#L240) |

还有一条独立链路：保存成功听写时，用 `raw_text→final_text` 给**已有词典词**积累误听提示；首次后台从自身历史回填。它与用户实际编辑形成的新词证据不同，不能把模型润色结果当成用户确认。来源：[app.py:1583](../reference/offhand/rea-offhand/module-core/app.py#L1583)。

词典和 mishears 是两个存储，`update_dictionary()` 的锁及原子写不等于两个文件的跨文件事务；不能据此宣称任何中断情形下都整体回滚。

## 6. 历史挖词模块：算法可读，但当前入口证据不足

`term_mining.py` 含完整纯函数：英文 1–4 gram、跨句计数、词组凝聚度；中文 2–6 字 n-gram、凝固度、左右邻字熵、常用词与时间词排除；至少两句话出现。中文 `HAN_CONFIDENT=0`，算法将中文候选标为不默认选中。来源：[term_mining.py:25](../reference/offhand/rea-offhand/module-context/term_mining.py#L25)、[term_mining.py:70](../reference/offhand/rea-offhand/module-context/term_mining.py#L70)、[term_mining.py:170](../reference/offhand/rea-offhand/module-context/term_mining.py#L170)。

但本轮搜索资料包 `.py` 的 `term_mining` 和 `mine(`，只找到函数定义，没找到当前 `app.py/settings_api.py` 的生产调用；UI 词典脚本也未找到挖词操作。`settings_api.IMPORT_SOURCES` 当前仅剩普通 `import`，注释说明已删除读取另一产品本地历史的旧入口。来源：[settings_api.py:95](../reference/offhand/rea-offhand/module-system/settings_api.py#L95)。因此总报告称“设置页候选挖掘”的部分，本轮只能确认模块算法及原意，**不能认定 0.5.5 已有可达、完整的历史候选确认流程**。

## 7. 本轮纯函数验证

环境为 macOS，Python 3.12.10；隔离安装 `pypinyin==0.55.0`、`pyobjc-framework-Cocoa==12.2.2` 到 `/private/tmp/sayrel-offhand-research-deps`。只创建一个命名空间包，让实际 `learner.py` 导入实际 `hanwords.py/system_errors.py`；未导入整个 `app.py`，未调用 `EditWatcher.watch()`，未读真实用户数据。下表是真实 CoreFoundation 分词路径，无分词 stub。它们只验证候选提取，**不等于已达到编译确认阈值并落盘**。

| 输入修改 | 空词典的提取结果 | 已知词的影响 |
| --- | --- | --- |
| `商店 → 青煵书店` | 无候选 | 即使已知完整词也无候选；最长公共片段不满足定位门槛 |
| `青南书店 → 青煵书店` | `青南 → 青煵` | 已知 `青煵书店` 时才得到完整词对 |
| `去青南 → 去青煵` | `青南 → 青煵` | 已知短词或空词典均可；未吞入“去” |
| `我在青南书店等你。 → 我在青煵书店等你。` | `青南 → 青煵` | 已知完整词时得到 `青南书店 → 青煵书店` |
| `今天很好。 → 今天不错。` | 无候选 | 内容改写被拒绝 |
| `很好 → 不错` | 无候选 | 极短内容本身不能可靠定位，且拼音不近 |
| `请把文件发我。 → 请把合同发我。` | 无候选 | 内容替换被拒绝 |
| `我想去商店。 → 我想去青煵书店。` | 无候选 | 不能补齐新增长专名的完整学习 |

系统实际将 `青煵书店` 分为 `青 / 煵 / 书店`，因此只学到前半个新名字。pypinyin 把“青煵”“青南”都转为 `qing nan`，拼音相似度为 1。这里不依赖词典才能发现新词，但**完整未知专名的边界仍受系统词库影响**。

另跑了源码原有的无 CoreFoundation 回退路径（当时临时依赖尚未安装，没有伪造分词结果）：`去青南 → 去青煵` 会得到整段 `去青南 → 去青煵`；`今天很好。 → 今天不错。` 会得到整段 `今天很好 → 今天不错`，拼音比例约 0.667，超过 0.6 门槛。补齐真实系统分词后，上述分别变为正确短词和拒绝。这说明分词能力失败时，回退策略可能扩大误学，而非仅降低召回率。

本轮尝试加载原编译 `mishears` 做临时文件计数探针，macOS 返回 `library load disallowed by system policy`；未修改签名、扩展属性或系统策略，未执行到计数调用。因此两段确认、同 session 去重、普通词特殊阈值和提示过期仍以可见调用/已有内省为证据，未记为本轮运行通过。

## 8. 对 SayRel 的启发与不宜直接照搬的部分

建议优先讨论以下机制，尚未实施：

1. **先保证编辑归属。** 保留当前 SayRel 的插入目标和会话追踪，参考 Offhand 的观察 generation、成功插入门控与显式 session 回调。不要仅将一次文本 diff 当成“用户纠正了本次口述”。
2. **在改后文本提取中文候选，保护完整边界。** 已知词优先、边界歧义放弃、UTF-16 转换均有价值；未知罕见专名需要额外的完整词判断，不能只采用系统分词的短词输出。
3. **将拼音近似作为辅助证据。** 不带声调拼音及序列相似度可移植为 Go 数据/算法实现，不需要让产品运行 Python；但要明确多音字、罕见字、连写比较与阈值误判。不能据此承诺和 pypinyin 相同覆盖，也不能把共同上下文字拼音稀释语义改写差异。
4. **正确词、误听对、用户拒绝分开建模。** 只有确认后的正确词进入 ASR 热词；误听只在相关上下文作为润色提示，自动证据不立刻变为全局替换规则。人工确认、忽略、撤销沿用当前用户保留的产品流程。
5. **区分用户编辑与模型自我修正。** 两者可提供不同强度证据，不能用 raw→polished 的差异冒充用户确认。重复出现可提升建议优先级，是否自动入库及阈值需要单独决定。
6. **失败与反悔也持久化。** 保存成功后再显示学会；撤销/删除自动词后避免立刻学回来；观察和抽取只记计数/原因，默认不保存整段改后原文。

不建议直接照搬：15 秒/8 字/0.6 等固定门槛、缺分词时整段回退、短上下文中单纯按最长公共片段定位、所有中文增删全部拒绝、按含数字汉字一律排除，以及将后台 LLM 已整理文字挖出的频繁词自动入库。上述门槛属于 Offhand 的具体策略，不是 Typeless 的可见原版算法或 SayRel 已批准默认值。

本轮无产品代码、Swift、正式用户词典或凭据修改；没有录音、跨应用实机输入、ASR/润色模型请求，也没有把静态核查或纯函数结果记为实机验收。
