# Ask anything 网页搜索与跳转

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
