# 开发与检查脚本

以下命令从仓库根目录运行。Go 缓存使用 `/private/tmp/mygo-sayrel-gocache`。

## 日常检查

```sh
GOCACHE=/private/tmp/mygo-sayrel-gocache go test ./...
GOCACHE=/private/tmp/mygo-sayrel-gocache go vet ./...
```

原生测试在 helper 不可用时可能跳过；真实模型联调需要显式配置，不会随普通测试自动启用。测试通过不代表实机插入已验收。

以下命令只编译诊断程序，不启动窗口、不录音，也不请求模型：

```sh
python3 scripts/check_native_flow.py --build-only
python3 scripts/check_native_flow.py --dictionary-learning --build-only
python3 scripts/check_context_flow.py --build-only
python3 scripts/check_quit.py --build-only
python3 scripts/check_quit.py --ref HEAD --build-only
```

`--ref` 使用该 Git 版本的完整源码快照，避免旧入口与当前包混编；临时源码和程序在命令结束后清理。

## 实机与模型联调

| 命令 | 实际行为 |
| --- | --- |
| `python3 scripts/check_quit.py` | 使用隔离数据启动应用窗口，检查隐藏窗口、关闭窗口及退出清理，不加载 Swift helper |
| `python3 scripts/check_quit.py --check-overlays --check-activation` | 额外检查悬浮窗口边框与 Dock 再次打开主窗口 |
| `python3 scripts/check_native_flow.py` | 从已有构建复制并签名测试应用，在自建编辑框中插入、替换文字，检查剪贴板恢复；需要辅助功能权限 |
| `python3 scripts/check_native_flow.py --dictionary-learning` | 在自建 Cocoa 编辑框复现空白备忘录的 `AXValue=noValue`，验证插入校验、真实 AX 编辑追踪生成候选、剪贴板恢复及非空不可读保护；不录音、不请求模型 |
| `python3 scripts/check_context_flow.py` | 在自建窗口检查 AX 选文、模拟复制与剪贴板恢复及上下文采集；需要辅助功能权限 |
| `python3 scripts/check_native_hotkeys.py` | 编译并回放 Swift 键盘逻辑，不安装系统 event tap，也不发送真实按键 |
| `python3 scripts/check_voice_actions.py` | 用隔离的设置和凭据副本请求已配置模型，检查生成文字的动作分流 |
| `python3 scripts/check_voice_actions.py --web-answers` | 请求已配置模型，用合成网页正文检查答案与引用 |
| `python3 scripts/check_voice_actions.py --live-search` | 使用已配置的 DeepSeek 账号执行真实检索及回答 |
| `sh scripts/launch_app.sh` | 通过 LaunchServices 启动 `build/darwin-arm64/SayRel.app` |

模型和真实检索命令会使用所配置服务的额度。插入检查只编辑测试窗口；外部应用回归另见[原生验收记录](../docs/native-acceptance.md)。

插入探针覆盖根目录入口与 `internal/app/lifecycle.go`；退出探针覆盖应用生命周期文件，对旧 Git 版本仍兼容根目录入口。

`go_overlay.py` 为诊断程序补充自身所需的 Go import，不依赖应用入口恰好引用哪些包；`fixtures/native_flow_probe.go.txt` 是插入检查模板，不会编入正式应用。Swift helper 构建入口仍是 `bash native/build.sh`。
