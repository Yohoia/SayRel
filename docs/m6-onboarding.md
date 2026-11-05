# M6 首次设置与互动练习

日期：2026-11-05。本轮接入首次设置和三种互动练习；入口修复后用户检查反馈无明显问题。独立“桌面命令”属于 SayRel 扩展，不作为本轮 M6 必做项。外部应用的 Ask anything 处理见[选文对齐记录](ask-anything-alignment.md)。

## 来源

优先核对本仓库 Typeless 2.10.0 提取内容：

- `Typeless/analysis/beautified/renderer/static/mjs/JIU9bOLS.mjs`：设置步骤、排版与背景素材。
- `Typeless/analysis/i18n/en.json`、`zh-CN.json`：引导文案，保存到 `ui/hub/guide-locales.json`。品牌替换为 SayRel，账户、订阅及托管服务隐私承诺不用于界面。
- 原始 `5Il34t3K.webp`、`2hLN7eco.webp`、`BdWIyy5_.webp` 直接复用为开场、完成和麦克风背景。

本地服务端处理在 Typeless 客户端中不可读，按 `/Users/yohoia/Desktop/Yohoia/SayRel` 移植：

- `src/renderer/onboarding/App.tsx`、`src/main/ipc/windows.ts`：权限、麦克风、快捷键、完成与稍后设置。
- `src/shared/featureTour.ts`、`src/renderer/hub/components/FeatureTour.tsx`、`featureTourContent.ts`：各练习步骤、例句、选文和结果更新。
- `src/main/services/recordingMachine.ts`、`src/main/ipc/misc.ts`：练习所有权、配置快照、录音取消和结果路由。
- `src/main/services/voiceActions.ts`：选文改写 prompt；`src/main/ipc/system.ts`：权限已拒绝时进入系统设置。

## 已接入行为

首次启动或权限缺失时显示设置流程。当前进度和完成状态写入现有设置存储；保存失败保留页面和错误，不提前进入下一步。“稍后设置”与原版一样完成设置。麦克风页使用现有原生音量预览和设备对话框；快捷键试按只做按键反馈，更改入口复用现有快捷键编辑器。

功能导览的开始按钮已开放。口述包含四个示例，翻译包含目标语言选择及一个示例，提问包含选文改写、日文阅读和无选文提问三个示例。录音接入真实转写与润写处理，不在产品中返回示例答案。缺少模型时提示打开相应服务商；原始转写回退会显示警告，不标记口述练习完成。

每个示例拥有唯一目标 ID；开始时复制目标与配置。非练习步骤阻止普通录音，练习期间不能切换到其他模式或重试历史。练习只使用页面提供的模拟文本上下文，不抓取前台应用上下文，不插入其他应用、不改剪贴板、不写历史、不保存音频、不触发编辑学习。成功、失败和取消路径均覆盖这些约束。

切换步骤、退出或隐藏 Hub 会释放目标并取消在途练习；迟到结果按所有者及目标 ID 丢弃。窗口失焦停止快捷键试按，保留已挂载练习的目标；重新聚焦恢复试按及权限状态。麦克风预览在离开、失焦及实际录音前停止。

原生适配：首次设置和练习复用现有 1080×750 Hub 窗口，最小 750×520 时纵向滚动；未另建 Electron 风格的 onboarding 窗口。Swift 文件无改动。

## 验证

自动检查：

```sh
GOCACHE=/private/tmp/mygo-sayrel-gocache go test ./...
GOCACHE=/private/tmp/mygo-sayrel-gocache go test -race ./internal/recording ./internal/flow ./internal/providers
python3 scripts/check_quit.py --check-activation --check-overlays
GOCACHE=/private/tmp/mygo-sayrel-gocache go tool mygo build
```

UI 检查包含权限操作、保存失败、进度读回、麦克风预览生命周期、快捷键试按、三种练习开始/结束、录音期间禁用继续、Unicode 局部改写、离开与迟到结果、回退提示及目标语言弹窗。750×520 滚动测试确认输入框完整位于可见区域。协议检查使用本地模拟转写/模型接口，不消耗真实服务额度。

入口回归：用户反馈“探索关键功能”无法进入练习后，补测“帮助 → 开始 → 选择练习 → 继续 → 录音 → 退出 → 返回帮助”。原实现将完整引导放在普通绝对定位层，仍打开的设置对话框在框架 overlay 层遮挡它。现改用 overlay modal，与原版 portal 的层级一致，保留退出后返回帮助的行为；三种练习的完整入口检查通过。此项录音按钮使用测试回调，仍不代表真实音频链路已验收。

浅深色与小窗口截图在本地 `.oil-ui/m6/`，不提交。独立视觉评审 `/root/m6_visual_review` 已复核代表画面和有效滚动截图，未留下阻断项。快捷键页中文标题沿用 Typeless 原文；窄窗口保留原始例句和阅读字号。此项为静态视觉观察，未完成独立原生 UX 走查。

仍需实机验收：干净安装的系统权限弹窗、真实音量和快捷键反馈，以及三类练习使用实际模型的完整录音。原生退出检查不加载 Swift helper，不能代替以上验收；本轮不重置用户设置或权限来制造首次启动环境。
