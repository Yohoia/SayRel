# AGENTS.md

## 复刻原则(最高优先级)

本项目是 SayRel(Electron + React + Swift)的 Go + mygo 重写版。SayRel 本身复刻自 Typeless,因此移植时**优先以 Typeless 为基准**,SayRel 作为可读的移植蓝本。SayRel 工程位于:

`/Users/yohoia/Desktop/Yohoia/SayRel`

所有移植工作必须遵循:

1. **能直接复用的就直接复用原版,不要重写**:
   - Swift 原生层 `native/swift/` 直接拷贝 `SayRel/swift/`,改动记入 `native/swift/CHANGES.md`。
   - 纯逻辑、prompt、协议参数、默认值等,优先从原版源码逐条移植。
2. **无法直接复用的,严格按原版逻辑移植**,逐条对照原版实现;可以借鉴、改写为 Go,但不自创逻辑、不偏离行为、不凭猜测写。
3. **写任何新代码前,先读原版对应文件**,对照理解后再动手。关键对照文件:
   - 录音状态机:`src/main/services/recordingMachine.ts`
   - 润写与 prompt:`src/.../prompts.ts`、`refinementPrompt.ts`(先定位)
   - ASR / 实时转写:`src/.../providers/audio.ts`、`realtime*.ts`
   - 设置与默认值:`src/shared/settings.ts`
   - 插入与校验:`src/.../insertion.ts`
4. **不确定时先查原版,不要猜**;找不到对应实现就停下来问,而不是自己编一个。

## 其他约定

- 仓库放在 `/Users/yohoia/mygo-SayRel`,不要移到 `~/Desktop`(会引入 FileProvider/FinderInfo 导致签名失败)。
- 构建产物不提交:`build/`、`.build/`、`resources/darwin/lib/`(dylib)已加入 `.gitignore`。
- 运行用 `go tool mygo dev` / `go tool mygo build`;沙箱里需设 `GOCACHE=/private/tmp/mygo-sayrel-gocache`。

## 参考优先级:Typeless 优先(最高优先级)

SayRel 本身复刻了 Typeless,因此**样式、动画、交互、功能逻辑、协议参数、默认值、存储结构等,都优先以 Typeless 为准**,其次再对照 SayRel:

1. **优先核对 Typeless**。本仓库已解开到 `Typeless/`:`Typeless/analysis/`(9 份报告、主题 token、i18n、字体、SVG/图标、迁移 SQL)与 `Typeless/extracted/app_asar/`(原始源码与静态资源);`Typeless/analysis/beautified/renderer/` 是可读的格式化产物。色值、尺寸、状态、动画参数和功能逻辑优先从这里提取。
2. **再核对 SayRel**,`/Users/yohoia/Desktop/Yohoia/SayRel`,确认细节;SayRel 源码可读,便于逐条移植。
3. **能直接用 Typeless 的就沿用**,不要凭记忆或自行设计;两边冲突时以 Typeless 为准。

注意:Typeless 是编译产物(压缩后的 JS)。当 Typeless 里找不到可读实现时,以 SayRel 的源码为移植蓝本,不得自行编造。
