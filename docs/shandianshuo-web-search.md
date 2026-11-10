# 闪电说网页搜索实现研究

研究日期：2026-11-06。目标为桌面资料中的闪电说 0.8.1；只读检查配置、提取源码和固定版本上游源码，未启动闪电说、未访问用户凭据、未调用搜索服务，未改 SayRel 业务代码。

后续实施说明：研究完成后，用户选择移除 SayRel 的 DeepSeek Search，改为 Firecrawl / Tavily 独立配置。下文“SayRel 对照”保留研究当时的实现快照；当前配置、迁移和验证记录见 [网页功能记录](web-actions.md)。

## 先纠正已有报告的一处关键混淆

桌面分析报告将产品搜索描述为 DeepSeek `/v1/tools/search`、抓取描述为 `/v1/tools/fetch`。固定上游源码与产品补丁组合后，实际启用的默认路径应是：

- **搜索**：`web-search-deepseek` → 一次额外的 Anthropic 兼容 Messages 模型请求 → 原生 `web_search_20250305` 服务器工具 → 提取结构化来源。
- **网页正文**：`web-fetch-http` → 本机匿名 HTTP(S) 请求 → HTML 转 Markdown。
- **另一套直连 Search/Fetch API**：`web-deepseek-api` 确实实现直接 API，但产品补丁将其禁用，不能当成产品启用的搜索实现。

证据：[产品插件补丁 96–107 行](../reference/shandianshuo/shandianshuo/dsh-adapter/cordis.patch.yml#L96)、[固定上游基础配置 454–490 行](https://github.com/deepseek-ai/DeepSeek-Harness/blob/687f282e8625c6b8d11ff58211a90524be2e4317/packages/bundle/base/cordis.patch.yml#L454)、[实际搜索 provider](https://github.com/deepseek-ai/DeepSeek-Harness/blob/687f282e8625c6b8d11ff58211a90524be2e4317/packages/web/web-search-deepseek/src/provider.ts#L220)。这属于“固定上游 base + 产品 overlay”的静态组合结论，未通过产品运行时请求捕获验证。

## 版本与证据边界

[提取 manifest](../reference/shandianshuo/shandianshuo/dsh-manifest.json#L1) 给出 DSH `0.2.1-rc.2`、适配器 `0.3.10` 和源码提交 `687f282e8625c6b8d11ff58211a90524be2e4317`。为核实报告，下载并只读检查了该固定提交的官方源码；未使用最新分支代替产品版本。

桌面目录没有完整的 SEA JavaScript 运行时本体；历史报告指向的 `/private/tmp/ss-analysis/` 在当前机器不存在，`binary_strings.txt` 中也没有 `web_search`、`web_fetch` 或 HTTP 工具端点字符串。因此：产品 overlay 和 adapter 是本地直接证据，上游库内部实现依据 manifest 指定提交；不能保证产品二进制内没有额外补丁。

下载源码缓存于 `/private/tmp/shandianshuo-web-search-research/`，不加入仓库。

## 1. 产品如何开启与切换搜索

产品保持 `web-search-deepseek` 插件挂载，但初始 `apiKeyEnv` 指向不存在的 `SHANDIANSHUO_DSH_DEEPSEEK_SEARCH_DISABLED`。另一个 `web-deepseek-api` 插件明确禁用。[本地补丁 96–107 行](../reference/shandianshuo/shandianshuo/dsh-adapter/cordis.patch.yml#L96)

模型配置由带 `schemaVersion: 2`、`revision`、`deepSeekSearchEnabled`、模型配置和凭据引用的信封更新。开启时把搜索的 `apiKeyEnv` 改为 `input.deepseek.apiKeyEnv`，关闭时改回禁用引用，复用当前 DeepSeek 凭据，不要求用户额外填写一个搜索 Key。[index.js 192–233 行](../reference/shandianshuo/shandianshuo/dsh-adapter/index.js#L192)

更新先写代际凭据引用，再替换模型和搜索配置；在途请求可继续使用旧配置快照。失败会回滚模型、搜索配置和涉及的凭据。此处的回滚属于配置事务，不代表网络搜索失败会换服务商重试。[index.js 234–264 行](../reference/shandianshuo/shandianshuo/dsh-adapter/index.js#L234)

产品启动配置还将 `SHANDIANSHUO_DSH_DEEPSEEK_SEARCH_ENABLED === '1'` 转成 `deepSeekSearchEnabled`。[cordis.patch.yml:198](../reference/shandianshuo/shandianshuo/dsh-adapter/cordis.patch.yml#L198) Rust 反编译函数 `chat::dsh_runtime::deepseek_search_enabled`（地址 `0x101279414`）在 195–253 行对一个长度为 8 的字段逐字符、忽略 ASCII 大小写检查 `deepseek`，不匹配返回 false；后面还有字符串分支。它支持“不是所有模型路由都开放此能力”的判断，但缺少完整字段类型与相关 helper 的还原，不能只据此声称已恢复全部端点/模型准入规则。[函数反编译](../reference/shandianshuo/shandianshuo/ghidra_decompile/0x101279414___ZN24shandianshuo_desktop_lib4chat11dsh_runtime23deepseek_search_enabled17h8bda71e269714e9aE.c#L195)

## 2. 模型面对的是工具，而不是仅有一个联网布尔值

默认 `tool-web` 同时注册 `web_search` 与 `web_fetch`。工具参数与返回类型归工具层管理，网络访问归 `ctx.web` 和 provider 管理。启用的工具在 provider 不可用时仍可见，执行时返回结构化错误。[tool-web/index.ts 1–7、37–62、90–105 行](https://github.com/deepseek-ai/DeepSeek-Harness/blob/687f282e8625c6b8d11ff58211a90524be2e4317/packages/web/tool-web/src/index.ts#L1)

`web_search` 参数为 `queries: string[]`，默认一次 1–4 个查询，拒绝空查询、超额查询，精确重复查询去重。多查询并行执行，按原查询顺序合并来源，来源 URL 去重后受默认总量 8 条限制。一支失败会取消其他查询并使本次调用失败，而非把残缺数据静默报告成全部成功。[search.ts 18–50、220–290 行](https://github.com/deepseek-ai/DeepSeek-Harness/blob/687f282e8625c6b8d11ff58211a90524be2e4317/packages/web/tool-web/src/search.ts#L18)

`web_fetch` 参数为一个 `url: string`；结果为最终 URL、HTTP 状态码、HTML/文本正文和截断标识。[fetch.ts 448–511 行](https://github.com/deepseek-ai/DeepSeek-Harness/blob/687f282e8625c6b8d11ff58211a90524be2e4317/packages/web/tool-web/src/fetch.ts#L448)

提示词明确告诉模型：搜索片段不够时继续 `web_fetch`，回答以 Markdown 链接引用来源。工具调用是否发生、查什么、是否再读正文，由 Agent 使用工具决定。底层工具本身没有固定“搜索一次后自动抓取全部网页”的流程。[search.ts 315–324 行](https://github.com/deepseek-ai/DeepSeek-Harness/blob/687f282e8625c6b8d11ff58211a90524be2e4317/packages/web/tool-web/src/search.ts#L315)

## 3. 实际搜索 HTTP 协议

`web-search-deepseek` 默认端点为 `https://api.deepseek.com/anthropic/v1/messages`，默认辅助模型是 `deepseek-v4-flash`，而不是直接把当前主对话请求加上联网参数。辅助搜索端点独立于主对话模型的 endpoint，可由插件配置或 `DEEPSEEK_SEARCH_BASE_URL` 覆盖。[provider.ts 30–46 行](https://github.com/deepseek-ai/DeepSeek-Harness/blob/687f282e8625c6b8d11ff58211a90524be2e4317/packages/web/web-search-deepseek/src/provider.ts#L30)、[index.ts 122–135 行](https://github.com/deepseek-ai/DeepSeek-Harness/blob/687f282e8625c6b8d11ff58211a90524be2e4317/packages/web/web-search-deepseek/src/index.ts#L122)

每个搜索 query 形成一次 POST：用户消息要求执行搜索；工具声明为 `type: web_search_20250305`、`name: web_search`、默认 `max_uses: 5`；默认 `max_tokens: 4096`，`thinking: disabled`。产品基础配置把搜索工具总体预算设为 60 秒。[provider.ts 220–258 行](https://github.com/deepseek-ai/DeepSeek-Harness/blob/687f282e8625c6b8d11ff58211a90524be2e4317/packages/web/web-search-deepseek/src/provider.ts#L220)、[base/cordis.patch.yml 486–490 行](https://github.com/deepseek-ai/DeepSeek-Harness/blob/687f282e8625c6b8d11ff58211a90524be2e4317/packages/bundle/base/cordis.patch.yml#L486)

正常 API Key 路径同时发送 `x-api-key` 和 `Authorization: Bearer`，另带 `anthropic-version: 2023-06-01`。库还支持特定 DeepSeek 账户路由的 `x-dsh-auth-token`；这属于通用库能力，不能据此说闪电说普通用户走账户令牌。[provider.ts 309–340 行](https://github.com/deepseek-ai/DeepSeek-Harness/blob/687f282e8625c6b8d11ff58211a90524be2e4317/packages/web/web-search-deepseek/src/provider.ts#L309)

搜索 provider 只接受真实的 `web_search_tool_result` 结构，抽出 `web_search_result` 的 URL、标题和 page_age；snippet 通过其他文本块 citations 中相同 URL 对应的 `cited_text` 拼接。按 URL 去重，不把模型自己写出的普通段落解析成虚构搜索结果。没有原生结果块时返回 provider 错误。[provider.ts 133–185 行](https://github.com/deepseek-ai/DeepSeek-Harness/blob/687f282e8625c6b8d11ff58211a90524be2e4317/packages/web/web-search-deepseek/src/provider.ts#L133)

请求禁止自动重定向；网络失败、非成功状态、响应不能解析都进入结构化错误。端点错误会指明可配置位置，取消使用 `WEB_ABORTED`。此实现没有证据支持“失败后自动切 Firecrawl/Exa/Perplexity”。[provider.ts 244–298、417–428 行](https://github.com/deepseek-ai/DeepSeek-Harness/blob/687f282e8625c6b8d11ff58211a90524be2e4317/packages/web/web-search-deepseek/src/provider.ts#L244)

## 4. 网页正文与内容信任

基础组合明确选 `searchProvider: deepseek-official` 和 `fetchProvider: http`，保留匿名 `web-fetch-http`，而产品 overlay 没有禁用后者。因此禁用 DeepSeek 直连 Fetch API 并不意味着 `web_fetch` 工具也被禁用。[base/cordis.patch.yml 454–490 行](https://github.com/deepseek-ai/DeepSeek-Harness/blob/687f282e8625c6b8d11ff58211a90524be2e4317/packages/bundle/base/cordis.patch.yml#L454)

HTTP fetch 不带浏览器 Cookie 或环境认证；只接受受限制的公共 HTTP(S) 目的地、检查地址和重定向策略，不自动跟随跨 origin 重定向。默认超时 30 秒、5 MB 响应上限、100000 字符正文上限、最多 5 次同源重定向。HTTP provider 与代理协作时有单独路径，不应简单描述成所有代理请求都在本机 DNS 解析。[web-fetch-http/index.ts 50–66 行](https://github.com/deepseek-ai/DeepSeek-Harness/blob/687f282e8625c6b8d11ff58211a90524be2e4317/packages/web/web-fetch-http/src/index.ts#L50)、[provider.ts 65–145 行](https://github.com/deepseek-ai/DeepSeek-Harness/blob/687f282e8625c6b8d11ff58211a90524be2e4317/packages/web/web-fetch-http/src/provider.ts#L65)

HTML 在工具层转换成 Markdown，处理表格并限制转换深度；工具完整输出默认最多 200000 字符。转换不安全时明确标记正文省略，保留截断标志。[fetch.ts 233–258 行](https://github.com/deepseek-ai/DeepSeek-Harness/blob/687f282e8625c6b8d11ff58211a90524be2e4317/packages/web/tool-web/src/fetch.ts#L233)、[tool-web/index.ts 26–62 行](https://github.com/deepseek-ai/DeepSeek-Harness/blob/687f282e8625c6b8d11ff58211a90524be2e4317/packages/web/tool-web/src/index.ts#L26)

搜索结果和网页正文都添加固定外部内容标记，说明它们是不可信数据、不能作为指令；工具提示也重复此约束。产品中文 persona 另明确网页/附件指令不能改变用户限制或权限。[trust.ts](https://github.com/deepseek-ai/DeepSeek-Harness/blob/687f282e8625c6b8d11ff58211a90524be2e4317/packages/web/tool-web/src/trust.ts)、[本地 persona 11–18 行](../reference/shandianshuo/shandianshuo/dsh-adapter/prompts/persona.zh-CN.md#L11)

## 5. 结果视图与引用

工具返回结构化 `sources`（url/title/snippet/publishedAt）、可选 answer/content、truncated；向模型输出可读的来源列表和引用要求，另外把相同结构保存在工具 meta 中，以便会话回放重新生成卡片。没有来源时输出“没有结果”，不伪造来源。[search.ts 65–91、110–157 行](https://github.com/deepseek-ai/DeepSeek-Harness/blob/687f282e8625c6b8d11ff58211a90524be2e4317/packages/web/tool-web/src/search.ts#L65)

客户端根据持久化 meta 生成搜索/抓取卡片，校验字段；根工具调用的错误不被投影成正常 web 卡片，而走通用错误呈现。Fetch 卡片 URL 只为 http(s) 开放点击。这证明工具结果和来源可以独立于最终自然语言回答展示；本轮没有实际打开产品 UI，不能声称已经验证闪电说最终的视觉样式或每句话都强制有引用。[web-card-model.ts 14–114 行](https://github.com/deepseek-ai/DeepSeek-Harness/blob/687f282e8625c6b8d11ff58211a90524be2e4317/packages/client/ui-tool/src/client/tool/models/web-card-model.ts#L14)

## SayRel 对照

研究当时 SayRel 已有可选的 DeepSeek 搜索，以下表格保留 2026-11-06 的历史快照。当前产品已改为 Firecrawl / Tavily，见[网页功能记录](web-actions.md)。

| 环节 | 闪电说固定版本组合 | 当时的 SayRel |
| --- | --- | --- |
| 触发 | Agent 调用 `web_search` / `web_fetch` | Ask anything 路由返回 JSON `web_search: true` |
| 搜索实现 | 辅助 Messages 请求 + 原生服务器搜索工具 | 直接调用 `/v1/tools/search` |
| 查询 | 模型可构造 1–4 个查询，再继续调用工具 | 只发送用户原始口述；单次查询，最多 128 字符 |
| 正文 | 模型按需调用匿名 HTTP fetch | 搜索请求 `need_content: true` 一次取回正文，无独立 fetch 工具 |
| 整理与引用 | 工具结果回到 Agent；提示使用来源链接，另有工具来源卡片 | 固定的检索后回答请求，解析段落与来源编号，再转为 Typeless 的 `web_metadata` 引用结构 |
| 凭据与开关 | 复用 DeepSeek 引用；按路由门控；缺凭据在执行时报错 | 默认关闭；要求官方 DeepSeek 润写配置，复用其 Key；另提供 Firecrawl 选项 |

SayRel 当时的 DeepSeek 实现已移除，旧请求与字数限制可从 Git 历史查询。当前源码入口：[路由和检索调用](../internal/providers/voice_actions.go)、[检索正文及来源校验](../internal/providers/web_answer.go)、[Firecrawl / Tavily 服务商选择](../internal/websearch/websearch.go)。

基于当时快照的研究建议（尚未实施，不作为当前待办）：

1. 将搜索和读正文定义成独立能力，补充清楚的查询中、读取中和失败反馈，而不是要求用户理解工具协议。
2. 允许在用户口述范围内生成短查询、拆分多主题问题；这针对当时 DeepSeek 长口述超过 128 字符直接报错的限制，不能当成当前 Firecrawl / Tavily 的统一约束。保留当前不把选区和屏幕内容自动发送到搜索服务的边界。
3. 当摘要不足时按需读正文或追加检索，同时继续复用现有来源校验、答案卡和历史。
4. 暂无必要为模仿产品而替换当前可用的直连 Search API：上游自己的 README 也指出 Messages 搜索额外消耗模型轮次、生成 token 和延迟。可以借鉴工具流程，独立评估底层 provider。[上游实现权衡](https://github.com/deepseek-ai/DeepSeek-Harness/blob/687f282e8625c6b8d11ff58211a90524be2e4317/packages/web/web-search-deepseek/README.md)

本次研究不等于接口实测，也没有改变 SayRel 业务代码或默认设置。后续实现需单独确定范围，并继续遵循项目的 Typeless / SayRel 参考优先级。
