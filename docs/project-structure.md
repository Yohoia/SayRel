# 项目目录说明

## 源码入口

根目录只保留 `main.go`：嵌入现有打包图标，并调用 `internal/app.Run`。应用实现和对应测试集中在 `internal/app/`，继续使用 `go tool mygo dev` 开发。此布局沿用 Godraw 将应用代码和测试放在内部包的组织方式。

| 路径 | 职责 |
| --- | --- |
| `main.go` | 图标嵌入、调用 `app.Run(app.Icons{…})`、报告启动错误 |
| `internal/app/lifecycle.go` | 单实例、启动顺序、字体注册、退出标记与主循环 |
| `internal/app/app.go` | 初始化窗口、设置、历史和录音服务，绑定回调 |
| `internal/app/app_platform.go` | 外观、麦克风设备列表与托盘菜单 |
| `internal/app/app_adapters.go` | 原生插入及录音文件存储适配 |
| `internal/app/recording_controller.go` | 快捷键、麦克风和悬浮条的会话控制 |
| `internal/app/permissions.go` | 持续刷新真实权限，按授权变化恢复/停止键盘监听 |
| `internal/app/shortcuts.go` | 快捷键配置与模式映射 |
| `internal/app/credentials.go` | 旧凭据只读迁移和凭据不可用状态 |
| `internal/app/answer_window.go`、`internal/app/floatingui.go` | 答案窗口、悬浮窗口的原生生命周期 |
| `internal/app/history_audio.go`、`internal/app/recording_feedback.go`、`internal/app/result_delivery.go` | 音频操作、录音反馈与结果投递 |
| `internal/app/sounds/` | 原版录音提示音，随应用模块嵌入二进制 |
| `mygo.json`、`sayrel.entitlements` | 应用配置与 macOS 签名权限 |

测试与被测源码放在同一包内，以 `_test.go` 结尾；原来根目录的 6 个测试文件现位于 `internal/app/`，仍随 `go test ./...` 执行。`app.Run` 必须在主线程调用，接收根目录嵌入的托盘/Dock 图标；关闭应用后返回主循环错误，由入口统一报告。图标、配置文件和 Swift dylib 的打包路径保持原有约定。

## 业务与界面

| 目录 | 职责 |
| --- | --- |
| `internal/app/` | 应用组装、窗口生命周期、录音控制与结果投递 |
| `internal/recording/` | 录音状态机、取消、重试与练习流程 |
| `internal/flow/` | 连接转写、润写、插入、历史及答案卡 |
| `internal/providers/` | 33 个服务商预设、协议适配与原版 prompt |
| `internal/insertion/` | 插入、替换与结果校验 |
| `internal/history/`、`internal/settings/`、`internal/credentials/` | 本地数据、设置及加密凭据 |
| `internal/context/`、`internal/learning/` | 上下文与编辑学习 |
| `internal/audio/`、`internal/textutil/` | 音频与文字处理 |
| `internal/webaction/` | 网页地址和站内搜索动作 |
| `internal/websearch/` | 检索接口、请求边界与正文过滤 |
| `internal/grounding/` | 来源引用和文字位置映射 |
| `ui/hub/` | 主页面、设置、引导与答案卡内容；含界面素材和翻译 |
| `ui/floating/`、`ui/brand/` | 悬浮条组件与品牌标识 |
| `native/` | Go 与 Swift 原生能力桥接、helper 构建脚本 |
| `native/swift/` | 复用的原生实现；变更记入 `CHANGES.md` |

`internal/websearch/websearch.go` 定义配置及分流；`firecrawl.go`、`tavily.go` 保留各自协议；`transport.go` 统一请求边界、过滤、去重和 Unicode 长度限制。

## 素材与参考

- `assets/readme/`：README 展示素材。
- `ui/hub/assets/`、`ui/hub/fonts/`：界面嵌入素材。首页背景及 Prompt 字体使用可读名称，原版哈希名保留在对应 Go 文件的注释中。
- `internal/app/sounds/`：原版录音开始/结束提示音；源文件内容保持不变。
- `resources/`：应用图标及打包资源；`resources/darwin/lib/` 是生成的 Swift dylib。
- `reference/Typeless/`：本地原版提取资源与分析，优先核对；不提交 Git。
- SayRel 可读参考源码：`/Users/yohoia/Desktop/Yohoia/SayRel`。

## 文档、脚本与生成文件

| 路径 | 管理方式 |
| --- | --- |
| `docs/` | 按[文档索引](README.md)查找进度、实现与验收记录 |
| `scripts/` | 开发及检查工具，见[脚本说明](../scripts/README.md) |
| `scripts/fixtures/` | 检查脚本使用的源码模板，随脚本提交 |
| `.oil-ui/` | 本地截图、验收记录及检索资料；忽略提交 |
| `.build/modulecache/` | Swift/Clang 编译缓存，可重新生成 |
| `build/` | mygo 生成的应用与安装包，忽略提交 |
| `resources/darwin/lib/` | 本机生成的 dylib，忽略提交 |

不要把截图、检索资料或测试应用复制进源码目录。清理缓存前确认没有 Swift 编译任务运行；下次执行 `bash native/build.sh` 会重新生成模块缓存和 helper。不要把 `reference/` 参考资料、验收记录或正在使用的构建产物当作缓存删除。

仓库继续保留在普通本地目录，避免放到 Desktop / Documents 等 FileProvider 托管位置。

## 开发与构建约定

- UI 使用 mygo 原生组件，不使用 WebView；Go 通过 purego 加载 Swift helper 的 C ABI，保持 `CGO_ENABLED=0`。依赖版本以 `go.mod` 为准，原生接口变更见 `native/swift/CHANGES.md`。
- 使用 `go tool mygo dev` / `go tool mygo build`；Go 缓存设为 `GOCACHE=/private/tmp/mygo-sayrel-gocache`。首次构建 helper 执行 `bash native/build.sh`，生成通用 dylib 后由 mygo 打包签名。
- 原生回调内复制所需音频或字符串后尽快返回，不直接操作 UI；异步上下文请求复用回调并按请求 ID 分发，超时结果丢弃。不要照搬每次请求创建 purego 回调的方式。
- 仓库放在普通本地目录，避免 FileProvider 的 FinderInfo 扩展属性干扰签名。当前构建产物为 `build/darwin-arm64/SayRel.app` 和 DMG；本地签名成功不代表正式公证或自动更新发布完成。
- 正式应用通过 `sh scripts/launch_app.sh` 或 Finder 启动。直接执行包内二进制可能使 macOS 将麦克风授权归属终端或开发工具；不通过修改 TCC 数据库解决。
- 日常检查和隔离探针见[脚本说明](../scripts/README.md)，当前范围见[逐模块复核](typeless-parity-review.md)，真实设备结果见[原生验收](native-acceptance.md)。

## 迁移验证（2026-11-06）

- 原根目录的 17 个实现/测试文件移至 `internal/app/`，其中 6 个为测试文件；除包名、初始化图标参数和提示音路径外，逐文件核对内容一致。
- 根目录 `main.go` 负责图标嵌入与启动；提示音逐字节一致，现由应用包嵌入。Swift、模型协议及用户数据路径未改动。
- `go test ./...`、`go vet ./...`、`go test -race ./internal/app` 通过；测试不依赖根目录同包访问。
- `python3 scripts/check_quit.py --check-overlays --check-activation` 通过：隔离数据下实际启动应用，检查隐藏窗口、关闭窗口、可见答案卡三种状态，均确认 Dock 重开主窗口、悬浮窗口无原生标题栏及退出清理。
- 插入探针及历史 Git 版本退出探针均可编译。上述启动检查不加载 Swift helper；没有重新进行麦克风录音、远程模型和外部应用插入验收。
