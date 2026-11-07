# AGENTS.md

## 产品基准

当前阶段对齐 Typeless 2.10.0 的 UI、功能逻辑、模块划分、交互、默认值和存储行为。依赖 Typeless 云端的能力采用本地方案实现对应功能，内部算法和实现不要求与原版完全一致。旧 SayRel 和其他参考产品不再作为产品实现依据。

用户明确保留的例外：首页保持当前布局；保留实时字幕（悬浮条上方最近两行、设置开关、实时更新）和服务商功能（配置页面、凭据、模型选择及协议接入）；接入本地词典学习链路（口述后编辑追踪、候选确认/忽略、持久化与撤销）。复核时保持这些扩展可用，差异在 `docs/typeless-parity-review.md` 中单列。

## 源码核对

- 原版位于 `reference/Typeless/`。先定位 `analysis/` 报告，再读 `analysis/deobfuscated/main.index.deobf.js` 和 `analysis/beautified/renderer/` 的对应实现；原始打包资源位于 `extracted/app_asar/`。
- 修改一个模块前，先读 Typeless 对应代码。能直接复用的资源、文案、token、协议和默认值直接复用；改写为 Go 时保留已核实行为。
- 对照结果记录来源文件、行为、实际修改和验证。旧报告与原始实现冲突时以实现为准。
- 云端 prompt、表达学习等不可见实现记录证据边界；按用户授权用本地方案实现对应功能，不要求算法完全一致。本地策略、来源和技术适配明确标注，不将其宣称为原版云端算法。
- F09 本地学习提案暂存为研究资料，当前不按其新增手动风格、润写等级、自定义 prompt 或规则管理功能。
- Swift 只在核实原生契约后修改，差异记入 `native/swift/CHANGES.md`。

## 仓库与验证

- 仓库保持 `/Users/yohoia/mygo-SayRel`，避免 Desktop 的 FileProvider/FinderInfo 干扰签名。
- 使用 `go tool mygo dev` / `go tool mygo build`；沙箱设 `GOCACHE=/private/tmp/mygo-sayrel-gocache`。
- 构建产物、参考解包文件和凭据不提交。相关测试、构建、UI 截图及实机结果分别记录；静态对照或自动测试不能记成实机验收。
