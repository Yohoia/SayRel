# Ask anything 网页搜索与跳转

## 2026-11-06：Firecrawl / Tavily 服务商配置

按用户要求移除 DeepSeek Search，当前网页检索仅支持 Firecrawl 与 Tavily。两家使用独立配置、凭据、启用状态和默认选择，服务商页复用语音转写/文本润写的卡片与配置弹窗；无需配置搜索模型，继续使用当前文本润写模型生成答案。弹窗支持 HTTPS API 基础 URL、框内眼睛图标、获取 Key/接口文档链接、连接测试、保存与放弃草稿；结果使用已有顶部 toast。测试连接只检索固定关键词，不提交用户口述或参考上下文。

Firecrawl 沿用 `/v2/search` + Markdown 抓取；Tavily 使用 `/search`、`search_depth=basic`、`max_results=5`、`include_raw_content=markdown`、`include_answer=false`，优先正文、无正文时使用检索片段，并沿用来源过滤/正文长度/引用校验。接口依据 [Tavily 官方 Search 文档](https://docs.tavily.com/documentation/api-reference/endpoint/search)。

凭据分别保存至现有本地加密凭据库的 `search.firecrawl` / `search.tavily`，不写入设置 JSON；读失败时保留原凭据，取消不保存。旧 Firecrawl 配置与同名凭据继续沿用；旧 DeepSeek Search 选择迁移为关闭、无默认服务，不自动借用润写 Key 或启用其他服务商。切换默认服务不会删除另一家的配置。

用户提供的 `图标集tubiao-firecrawl-light.svg`（替换首版 `irecrawl.svg`）/ `tavily.svg` 原样复制为 `ui/hub/assets/search-firecrawl.svg` / `search-tavily.svg`，用于 32px 卡片标志与 40px 弹窗标志。保留 Firecrawl 原橙色；Tavily 的 currentColor 跟随深浅色主题。

以下旧记录描述此前实现及当时验收，不代表当前仍支持 DeepSeek Search。


2026-11-05：按用户选择跳过外部应用实机回归，先推进网页功能。本轮接入搜索结果页跳转，继续使用当前配置的润写模型，不增加搜索 API 凭据。

## 已接入

在提问模式中，可以说：

- “在 YouTube 搜索 Go 语言教程。”
- “在 GitHub 搜索 go sqlite。”
- “在 Amazon 搜索 Patagonia jackets。”
- “搜索 Go 泛型教程。”（未指定站点时使用 Google）
- “打开 https://example.org/guide?lang=zh”（完整 HTTP/HTTPS 地址需出现在口述中）

模型返回 `delivery: external` 以及 `external_action.target`，客户端验证后调用系统默认浏览器打开目标页，不将搜索描述粘贴到当前输入框。搜索词取自口述，保持原文、进行 URL 编码，不将选文或屏幕内容擅自拼进网址。“如何在 YouTube 搜索”等询问仍通过答案卡回答。

站点搜索目前使用 Google、YouTube、Amazon、GitHub 的基础搜索入口；不支持的站点会提示指定受支持的站点。网页打开失败会显示本地化失败反馈。取消或新会话之后的迟到结果不会打开网页；历史重试和练习结果不会触发跳转。

历史 `aiResult` 保留 `delivery` 和 `external_action`。它记录模型处理结果，不能单凭历史完成状态断言浏览器已打开。

## 原版来源和适配范围

- Typeless 2.10.0 `BHIm7wKJ.mjs` 的 `zo` / `qo`：`external` 分流并将 `externalAction.target` 交给 `page:open-url`。
- Typeless 主进程 `main.index.deobf.js` 的 `page:open-url`：解析并按协议限制后调用系统打开。本轮网页功能只接受 HTTP/HTTPS，不调用应用 scheme 或邮件操作。
- Typeless 官方 Ask anything 示例包含 Google、YouTube、Amazon、GitHub 搜索。本地云端意图生成实现不可读，SayRel 没有对应搜索实现；沿用用户已批准的本地适配方式，扩展现有模型路由 prompt，版本 `ask-anything-2026-11-05.2`。

本地站点 URL 规范化与校验是适配代码，不声称来自 Typeless 云端源码。

## 验证与边界

自动检查覆盖四个站点、中文/英文及空格编码、显式网页地址、非法协议、伪造站点、额外参数、引用上下文被拼为搜索词、失败反馈、取消、历史重试及练习隔离。全量测试、相关包竞态检查、Dock/退出/无边框检查与签名打包通过。

`python3 scripts/check_voice_actions.py` 用当前配置模型检查四站点、显式网页地址、搜索方法提问和原位改写，共七项通过，并核对目标站点。该脚本使用生成的非敏感文本、私有配置副本和 SQLite 备份，不录音、不打开浏览器、不写正式历史，也不打印凭据或模型正文。

原生浏览器自动打开的实机验收本轮按用户选择跳过，调用分流由注入的 opener 验证。外部应用录音、插入和设备回归仍未补齐。

上述 11 月 5 日阶段只实现搜索结果页跳转；答案卡联网回答已在下面的 11 月 6 日阶段接入。


## 答案卡联网回答（2026-11-06）

「服务商 → 网页检索」现提供可选检索适配，默认关闭：

- **DeepSeek（默认）**：复用当前已选官方 DeepSeek 润写服务的 API Key，调用 `POST https://api.deepseek.com/v1/tools/search`，`count: 5`、`need_content: true`。无需单独输入检索凭据。按[官方接口](https://api-docs.deepseek.com/guides/search)限制，搜索问题最多 128 个 Unicode 字符；超长时提示缩短，不截断或把选文混入搜索。仅接受来自官方 HTTPS DeepSeek endpoint 的模型凭据，避免将其他服务商或代理凭据转发给 DeepSeek。
- **Firecrawl（可选）**：用户另配 API Key，调用[官方 v2 Search API](https://docs.firecrawl.dev/api-reference/endpoint/search)，同时抓取 Markdown。凭据沿用现有加密 SQLite 保存，不写入普通设置 JSON；不可读凭据不会因无关设置修改而丢失。此后端没有做真实账号验收。

启用后，提问模式可说“请联网查询 Go 编程语言官方发布记录，回答最新稳定版版本号并附来源”。路由先决定是否检索；普通解释、改写、翻译与指定网站的搜索结果页跳转保持原分流。每次检索只发送口述问题，不发送焦点选文或屏幕内容。只把实际返回的、带可读正文的 HTTP/HTTPS 页面交给当前润写模型；网页按不可信数据处理。模型返回逐段文本和来源编号，本地核对编号范围，并生成 `grounding_chunks` / `grounding_supports`，不信任模型自行提供的来源地址。引用能对应实际取得的页面，并不保证模型对页面内容的每个总结都正确。

答案卡按 Typeless `BKM3Eizp.js` 的 q/ne/se/$/oe 移植：UTF-16 段落偏移、URI 去重、默认显示三个引用、`+N more` 展开、标题提示与网页打开；引用用原版缺图时的链接图标样式，不额外请求 favicon。普通 Markdown 保持原渲染器，带引用的常规段落使用框架富文本内联对象；复杂 HTML、公式和脚注保留框架渲染，来源放在其后单独一行。复制答案不含引用按钮，历史记录保存来源元数据，再打开仍可查看。

### 原版服务证据与本地适配边界

Typeless 客户端请求自家 `https://api.typeless.com/ai/voice_flow`，接收 `web_metadata`；主进程 `main.index.deobf.js:20118` 明确识别 `https://vertexaisearch.cloud.google.com/grounding-api-redirect/`。这是 Google grounding 引用体系的证据，但安装包没有云端搜索实现，不能据此确认具体模型或所有搜索后端。Firecrawl 与 DeepSeek Search 都是本地替代方案，不称为原版后端。

DeepSeek 普通 Chat Completions 请求没有内置联网步骤。本次由客户端先调用同厂商 Search API，再让现有模型整理回答。[Responses API 官方文档](https://api-docs.deepseek.com/guides/responses_api)另注明服务端 `web_search` 支持 `deepseek-v4-pro`，对 `deepseek-flash` 忽略；所以保留当前 Flash 模型时使用独立 Search API。

### 验证

- 协议模拟：两种搜索请求、来源地址与正文过滤、失败/限额/无结果/过大响应、取消、未知引用、Unicode 偏移、历史保存读回与答案卡交付；DeepSeek 复用自身凭据，不使用 Firecrawl key 或其他模型服务凭据。
- UI：真实入口切换、密钥遮罩、保存和失败保留草稿、默认 DeepSeek 无新增凭据输入；引用折行、展开、打开、复制与新答案重置。浅色、深色、窄窗口截图已检查。
- `python3 scripts/check_voice_actions.py --web-answers`：当前真实润写模型 + 固定检索正文，联网回答/站点结果页/改写三项通过。该项不是实时搜索验收。
- `python3 scripts/check_voice_actions.py --live-search`：使用现有 DeepSeek 配置，对 Go 官方发布记录做一次公开查询，真实检索、当前模型回答与非测试来源元数据校验通过。脚本使用私有配置副本与 SQLite 备份，结束即清理，不写正式配置或历史，不录音、不打开浏览器、不打印凭据和回答全文。不把这项格式与协议检查等同于人工事实核查。
- 全量 Go 测试、全量竞态检查通过；DeepSeek 适配完成后再检查受影响的协议与界面测试，并重新签名打包。

外部应用的录音、目标焦点、插入与设备回归继续按用户选择跳过。本轮不将协议和离屏界面检查记为外部应用实机验收。

### 本次配置改造的验证

- 本地 HTTP 替身验证 Firecrawl / Tavily 的请求头、参数、正文/片段处理、无结果、错误和来源去重；检索 Key 与文本模型 Key 分离，Tavily 可配合任意已支持的润写模型。
- 凭据库测试验证两家独立保存、单独清除、锁定读取失败时保留，以及旧 Firecrawl / DeepSeek Search 配置迁移。
- 真实 mygo 组件测试验证卡片入口、缺 Key 拦截、默认切换、保存失败保留草稿、取消确认、连接测试反馈与过期结果隔离。已查看浅色与 760px 深色窗口截图，确认用户图标分别在卡片和弹窗显示；过程图片在本地 `.oil-ui/search-providers/shots/`，不提交。
- `go test ./...`、`go vet ./...`、受影响配置/协议/交互的竞态检查通过。未使用用户凭据调用实际搜索服务，未进行实机语音或插入回归。

### 2026-11-06：凭据眼睛按钮与网页检索启用修复

用户反馈显隐按钮出现深色实底、图标对比不足，以及 Firecrawl 已保存且连接测试通过，但打开总开关仍提示选择默认服务。使用合成凭据复现：共享眼睛按钮使用了 ButtonBase.Selected 的整块反色样式；配置中只有一个可用服务、Provider 为空时，总开关校验直接拒绝。

- 显隐按钮改为显式透明底，保留悬停颜色和焦点指示，不再使用选中按钮的背景；眼睛图标与可访问名称继续反映当前显隐状态。浅深色像素测试在修复前分别观察到白底变近黑、深底变近白，修复后底色一致。
- 首次保存已启用且可用的搜索配置会补上默认选择，总开关保持关闭；沿用原版 Providers.tsx 保存可用模型时指定默认项的做法。全局开启优先采用已有有效默认；没有默认时，只有一家已启用可用配置就选用它，没有已启用项但只有一家已配置可用服务也可选用并启用。存在多家同优先级候选时明确要求选择，不随机使用。凭据不可读不作为可用候选。
- 设置选择在副本上完成，保存成功才应用；写入失败不改变总开关、默认或服务启用状态。未更改或读取真实 Key，也未重复调用用户账户的连接测试。
- 回归命令：`go test ./ui/hub -run 'TestCredentialEyeRevealKeepsNeutralSurface|TestEnableSearch|TestSaveFirstEnabledSearchProviderBecomesDefault' -count=1` 修复前失败、修复后通过；相关竞态检查、完整 hub 测试与 go vet 通过。已查看合成凭据的浅深色渲染截图，位于本地 `.oil-ui/search-fixes/shots/`。
