# Ask anything 选文处理对齐

2026-11-05：按用户明确批准的“原版协议本地适配”，接入 `reply`／`replace` 分流与原生选区替换。真实录音在不同外部应用中的完整验收仍需继续。下文保留该阶段来源和验证；联网配置后续已改为 Firecrawl / Tavily，当前行为见[网页功能记录](web-actions.md)与[逐模块复核](typeless-parity-review.md)。

## 原版可核对的行为

`Typeless/analysis/beautified/renderer/static/mjs/BHIm7wKJ.mjs`：

- `zo`（4744 起）按云端结果 `delivery` 分流：`external`、`reply`、`replace`。
- `Zo`：非空回答显示结果卡，带提问、选文及网页元数据。
- `Qo`：`replace` 的非空结果交给插入层；重新读取前台输入能力，可编辑时插入，不可编辑时按原版可访问性配置决定是否显示结果卡。
- `sa`：映射 `refined_text`、`delivery`、`user_prompt`、`web_metadata`、`external_action`。
- 会话开始时保存选文及上下文；后续上下文刷新保留最初选文。

主进程 `Typeless/analysis/deobfuscated/main.index.deobf.js` 的 `/ai/voice_flow` 只转发云端返回值，未包含判断用户意图的服务端实现。

## 原有差距

原 Go 版和 SayRel 的 `src/main/services/voiceActions.ts` 均只返回字符串，普通 Ask anything 均显示答案卡；只有功能练习拥有显式的 `rewrite`／`question` 目标。

因此不能通过“有选文”或“输入框可编辑”直接判定用户想要替换：询问选文含义也可能发生在可编辑输入框中。M6 练习通过不等于外部应用原位改写通过。

## 已实现的本地适配

使用现有润写模型和各服务商请求传输，模型按 `{"delivery":"reply|replace","refine_text":"…"}` 返回结果。路由 prompt 是经用户授权补写的本地适配，版本为 `ask-anything-2026-11-05.1`，不宣称来自 Typeless 云端源码。无效 JSON、缺字段或未知 delivery 报错，不把原始结构化响应插入用户文档。

模型按实际意图分流：编辑、翻译或起草到可编辑输入框可返回 `replace`；提问、解释及只读选文返回 `reply`。即使选区在可编辑框中，问其含义仍使用答案卡。保留翻译模式和 M6 练习原有 prompt。

普通录音开始时异步采集上下文和原生输入快照，处理和重试保留最初选文。练习不采集外部上下文；历史重试只使用保存的上下文，不自动插入。

输入能力对照 Typeless 的 `input_capabilities.is_editable`，在现有 Swift InputHelper 的 JSON 中补充 AX 实际可写能力，未凭角色名称推断。替换前核对目标 ID、原文、光标与选区；只读、密码、输入法组词、目标变化或快照不可读时不粘贴，由答案卡呈现。替换不加尾部空格，不触发口述词典学习；沿用原生插入校验和剪贴板恢复。Swift 改动记入 `native/swift/CHANGES.md`。

历史 `aiResult.delivery` 记录模型的 `reply`／`replace`，实际插入校验记录在 `insertion`；用户界面继续使用实际投递结果决定是否显示答案卡。

## 验证

- `go test ./...` 与相关包 `go test -race` 通过。覆盖可编辑选文改写、无选文起草、可编辑选文提问、只读文本、目标和选区变化、历史重试、非法结果、上下文取消、练习隔离，以及 Unicode 选区边界。
- `bash native/build.sh InputHelper` 编译 universal dylib；`go tool mygo build` 打包通过。
- `python3 scripts/check_native_flow.py` 在独立临时原生窗口内替换中文与表情选区，AX 校验 `verified`，前后文本逐字一致，剪贴板恢复通过。仅操作生成的测试文本，不改用户文档。
- 使用当前已配置润写模型，针对生成的非敏感例句检查“改写→replace”“询问含义→reply”“只读翻译→reply”，三项均通过。配置和凭据使用私有临时副本，不写正式历史、不录音、不保存输出文本。该检查与原生插入检查分开运行，不计作完整真实语音验收。

后续已接入 `external` 网页跳转及四个站点的搜索结果页，见[网页功能记录](web-actions.md)，当前模型路由版本为 `ask-anything-2026-11-06.1`。答案卡联网检索和 `web_metadata` 来源引用已接入；当前由独立配置的 Firecrawl / Tavily 检索，再由当前润写模型回答，旧 DeepSeek Search 已移除。这些检索适配不是 Typeless 云端实现的直接复用。这些功能不等同于 SayRel 的系统应用启动命令。
