# 词典学习与候选确认（F08）

日期：2026-11-06；更新：2026-11-07。本地闭环已接入，用户已确认苹果备忘录中的实机验收通过。

## 原版依据

- Typeless 2.10.0：`Typeless/analysis/deobfuscated/main.index.deobf.js` 的 `sendTrackResultToServer` 将编辑反馈发往 `/user/traits`，读取 `auto_add_dictionary` 并发送 `dictionary:word-auto-added`。核心学习算法在服务端，不能从客户端复刻。
- SayRel：`src/shared/editLearning.ts` 提供输入快照约束、口述区域提取和短词修正 diff；`src/main/services/dictionaryLearning.ts` 提供本地追踪、候选、确认、忽略及撤销。`src/renderer/hub/pages/Dictionary.tsx` 提供候选列表和 5 秒内联撤销；`SettingsPanel.tsx` 提供显式启用开关。
- 生命周期对照：SayRel `recordingMachine.ts` 在开始新录音、取消时停止追踪；`settingsEffects.ts` 在关闭学习时清空候选。练习不追踪外部输入框。

本次沿用已有 Go 移植的 diff 与候选规则，接上 SayRel 的本地确认路径。布局复用当前 Typeless 词典页面和设置控件，不增加云端学习接口。

## 使用与保留规则

1. 在设置底部的「词典」组开启「从编辑中学习词汇」，默认关闭，开关保存至现有设置文件。
2. 仅普通口述的最终 ASR、成功插入后开始追踪；翻译、提问、历史重试、仅润写重试和练习不生成编辑学习候选。读取沿用插入服务的快照校验，排除密码、IME 组合输入、无焦点与越界快照。
3. 按原版在 250ms 后首次检查、每秒复查，最多追踪 15 秒；编辑稳定 1.5 秒或按 Enter/Return 时提取短词修正。每次最多 5 个候选，过滤规则保留原版，不将整句重写当作词条。
4. 词典页显示「建议词汇」，用户可添加或忽略；确认前不写词典。确认后保存为 `source=auto`，立即刷新列表，可在「自动添加」筛选中查看，并提供 5 秒撤销。
5. 已存在的词条按大小写无关匹配，不重复创建，也不授予删除该旧词条的撤销权限。撤销仅移除本次新建且词面未改变的自动词条；用户已编辑或已删除时不误删、不重建。存储失败显示错误反馈。
6. 候选按原版最多保留 50 条，超过 10 分钟过期；候选与撤销状态仅存内存，重启不恢复。已确认的词条保存在现有 SQLite，重启仍可使用。
7. 关闭学习立即停止追踪并清空候选与撤销状态；新录音、取消、禁用录音、进入导览/练习及退出停止追踪。原生读取晚到时检查取消状态，不发布旧追踪候选。停止追踪不移除此前已生成的有效候选。

学习过程在本机完成，不为学习发送输入框文字或请求模型。开启历史时沿原版回写 `finalEditedText`；关闭历史仍可产生候选。回写现有记录使用 `UpdateExisting`，避免并发删除后的记录重建。

## 实现与验证

- `internal/app/app.go`：同一个 Manager 交给录音处理流程与词典 UI，`OnChanged` 派发到 UI 线程刷新，关闭学习和退出时清理。
- `ui/hub/dictionary_learning.go`：候选确认、忽略、过期刷新、撤销和错误反馈；`modal.go`：启用开关，保存失败沿用设置回滚。
- `internal/flow/flow.go`、`internal/recording/`：会话边界停止编辑追踪。
- `internal/learning/lifecycle_test.go`：确认持久化、重启时临时状态丢弃、候选与撤销过期、重复词保护、删除/编辑保护、存储错误、晚到读取取消和历史并发删除。
- `ui/hub/dictionary_learning_test.go`：使用真实 Manager、合成输入读取与临时 SQLite，从编辑产生候选，经真实界面点击完成确认/忽略/撤销；检查开关保存、重读和失败回滚。

本轮通过全量 `go test ./...`、`go vet ./...`，相关业务包及新增词典界面测试的竞态检查。浅深色、1080/750 宽度和 520 高度截图保存在忽略提交的 `.oil-ui/f08/`，已检查控件、换行和可滚动区域。

本地 `go tool mygo build` 和应用严格签名校验通过，产物位于 `build/darwin-arm64/`，未启动或发布。

这些检查不操作用户输入框，不触发真实录音、模型调用或外部应用编辑，不代表外部应用已实机通过。

## 2026-11-07：空白备忘录实机失败与修复

用户在苹果备忘录口述「今天下午我准备去商店买一些东西，然后回家整理项目记录。」，插入后 1–2 秒将「商店」改为「星河书屋」，仍无候选，并出现输入框不可读的结果卡。临时诊断确认：学习已开启、ASR 为 final，但插入前快照无 value，插入结果为 unknown，追踪没有开始。

原因是空白备忘录的 AXValue 返回 noValue，同时 AXNumberOfCharacters=0、选区为 (0,0)。移植的 SayRel helper 只接受显式 String，误将合法空输入框判为不可读；Typeless 原始 InputHelper 的 readNativeInputText 对缺少值有空字符串处理。现仅在 noValue、字符数明确为 0 且选区为 (0,0) 时输出空字符串，保留真正读取失败、非空字段、密码及 IME 的原有保护；原版依据和变更见 native/swift/CHANGES.md。

新增 `python3 scripts/check_native_flow.py --dictionary-learning`，使用独立 Cocoa NSTextView 暴露同样的 AX 契约，经过真实 Swift helper、Go 插入校验和学习 Manager，检查同一句话的修改是否生成「星河书屋」。同一探针使用修复前 helper 可复现失败；修复后插入 verified、候选生成、剪贴板恢复和非空不可读保护通过。这是原生自动回归。随后用户确认修复后的苹果备忘录功能正常、实机测试通过；不据此扩展为所有外部应用和输入法均已验收。


## 2026-11-07：词典 hover 布局修复

用户验收通过后反馈已添加词条在 hover 时文字偏移。UI 回归复现：操作按钮加入普通行布局使当前行文字下移 6px、下一行下移 12px。对照 Typeless RM1，将 32px 操作区改为行内独立定位、垂直居中，仅为文字保留原版 68px/36px 右侧空间，hover 不再撑高词条或移动网格。

`TestDictionaryHoverKeepsWordPositions` 覆盖浅深色、1080/750 宽度、自动/手动及长词条、下一行位置，并验证选择框和移出行后的编辑菜单仍可操作。
