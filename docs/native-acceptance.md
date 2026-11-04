# 原生联调记录

日期：2026-11-05。按“真实听写 → 操作及异常 → 翻译与提问 → 数据功能 → 发布”的顺序推进；界面截图、模拟协议和真实设备分别记录，不相互替代。

| 项目 | 当前证据 | 结论 |
| --- | --- | --- |
| 录音权限 | 直接执行包内二进制时 TCC 把请求归属 Codex；经 LaunchServices 启动后用户确认可录音 | 启动方式已修正，使用 `sh scripts/launch_app.sh` |
| 真实口述 | 两条历史记录含 `asr.kind=final`、润色 `completed` | 已有真实转写及润色成功证据 |
| 真实提问 | 一条 `ask_anything` 记录含最终转写与润色完成 | 模型链路已有成功证据，回复窗口实机交互仍需验收 |
| 真实翻译 | 当前记录的 ASR 结果为空，未产生可核验插入结果 | 待用户在空白编辑器中配合一次有效语音测试 |
| 文字插入 | 两条口述记录均为 `unknown/unreadable-input` | 不能宣称已成功插入，待目标应用内验证 |
| 原生窗口 | 无边框、关闭后隐藏、隐藏/可见窗口下退出检查通过 | 自动检查通过，全屏层级与真实焦点仍待验收 |
| 回调启停 | 三个隔离测试复现启动/停止持有回调锁，修复后含 race 检查连续三次通过 | Go 绑定已修复，不持有回调分发锁跨原生启停调用 |
| 使用指导 | 独立走查进入帮助中的功能指导，三种“开始”均禁用 | M6 练习引擎尚未实现，不能把指导页视为可用功能 |

记录只核对状态、模式和长度，不保存用户语音、识别文本或凭据。

## 回调锁修复

原版 `sessionController.ts` 要求停止确认发生在尾部音频交付之后；`KeyboardHelper.swift` 的 `stopMonitor` 会同步发送最终取消按键。Go 绑定此前在原生启停期间持有 `audioMu` / `kbMu`，而对应回调分发也需要这些锁，形成互相等待。

现将设备生命周期的串行锁与回调分发锁分开；PCM 回调在原生停止完成前仍可交付，启动失败后清除回调。Swift 源码和录音协议未改动。`native/lifecycle_test.go` 用有时间上限的原生函数替身重现该等待关系，不申请权限、不打开麦克风、不发送按键。

```sh
GOCACHE=/private/tmp/mygo-sayrel-gocache go test -race ./native -run 'TestAudio(StartAllows|StopDrains)|TestKeyboardStopDrains|TestAsyncRequestStress' -count=3
GOCACHE=/private/tmp/mygo-sayrel-gocache go test . ./internal/recording ./internal/flow -count=1
python3 scripts/check_quit.py --check-overlays
```

以上均已通过。真实长录音、设备切换、断网、耳机时序和录音中退出仍需设备验收。

## 当前人工配合点

在空白备忘录或文本编辑器内短按 `Fn+Shift`，说一句非敏感中文，再按同一快捷键结束，核对目标语言与光标处结果。测试期间保留用户对界面的控制，不由自动化同时操作窗口或重启应用。用户反馈后再继续定位未通过环节。

独立原生走查：`/root/native_translation_answer_ux`，通过实际界面完成入口及指导检查，未自行录音；结束时已恢复首页。此项不代表翻译录音和结果插入通过。
