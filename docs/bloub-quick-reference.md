# Bloub 动画悬浮条 - 一页纸快速参考

## 核心概念

### 问题
当前 SayRel 悬浮条是**静态胶囊**，无法表达不同录音状态的"情绪"和"活力"。

### 解决方案
将 **bloub 项目的 14 种动画状态**融入悬浮条，使其根据录音状态**自动展示对应的表情和动画**。

---

## 状态映射关键表

```
SayRel 录音状态          →    Bloub 动画状态       →    视觉效果
────────────────────────────────────────────────────────────────
idle-hidden             →    idle               →    轻微呼吸
hover                   →    wink               →    俏皮眨眼
starting-microphone     →    orbit              →    环绕加载
recording               →    play               →    旋转三角形
hands-free              →    wide               →    眼睛睁大
recording-dictating     →    thinking           →    三点跳动
hands-free-dictating    →    thinking           →    三点跳动
error                   →    alert              →    感叹号警告
long-pressing           →    notify             →    右上角闪烁点
```

---

## 技术架构（5 层）

```
┌─ 第 5 层 ─────────────────────────────────────┐
│  UI 显示层                                      │
│  (mygo Painter 绘制像素)                       │
└────────────────┬────────────────────────────┘
                 ↑
┌─ 第 4 层 ─────────────────────────────────────┐
│  渲染器 (bloub/renderer.go)                    │
│  • 将 Pose 转换为绘制指令                      │
│  • 处理坐标变换、透明度、颜色                  │
└────────────────┬────────────────────────────┘
                 ↑
┌─ 第 3 层 ─────────────────────────────────────┐
│  引擎核心 (bloub/engine.go)                    │
│  • 纯函数时间采样：f(t) → Pose                │
│  • 状态管理、形态变换插值                      │
└────────────────┬────────────────────────────┘
                 ↑
┌─ 第 2 层 ─────────────────────────────────────┐
│  状态定义 (bloub/states.go)                    │
│  • 14 种 StateId + 对应的 pose() 函数         │
│  • 每个状态描述身体、眼睛、装饰的变化         │
└────────────────┬────────────────────────────┘
                 ↑
┌─ 第 1 层 ─────────────────────────────────────┐
│  映射器 (ui/floating/state_mapper.go)         │
│  • 9 种 SayRel Status → 14 种 Bloub State   │
│  • 在 Bar.View() 中检测状态变化并切换         │
└─────────────────────────────────────────────┘
```

---

## 4 个核心数据结构

### 1. Pose（姿态）- 某一时刻的完整状态

```go
type Pose struct {
	Body      Body    // 身体形状（64 个径向采样点）
	Eyes      [2]Eye  // 两只眼睛
	Dots      []Dot   // 装饰点（thinking 的跳动点等）
	BodyAlpha float32 // 身体透明度（0.0-1.0）
	EyeAlpha  float32 // 眼睛透明度（0.0-1.0）
}
```

### 2. Body（身体）- 形状数据

```go
type Body struct {
	Shape    []float32 // 径向轮廓（64 个半径值）
	CenterX  float32   // 中心 X 坐标
	CenterY  float32   // 中心 Y 坐标
	Rotation float32   // 旋转角度（弧度）
}
```

### 3. Eye（眼睛）- 表情数据

```go
type Eye struct {
	Width  float32 // 眼睛宽度
	Height float32 // 眼睛高度
	Open   float32 // 睁闭程度（0=闭眼, 1=睁眼）
	PosX   float32 // 位置 X
	PosY   float32 // 位置 Y
}
```

### 4. StateDef（状态定义）- 状态的规则

```go
type StateDef struct {
	ID       StateId           // 状态名称
	Duration float64           // 默认持续时间（秒）
	Morph    float64           // 形态变换时间（秒）
	PoseFn   func(t float64) Pose // 时间采样函数
}
```

---

## 关键算法

### A. 时间采样

```go
// 核心：状态是时间的纯函数
pose := stateDef.PoseFn(elapsed_seconds)

// 例如 thinking 状态：三个点依次跳动
func thinkingPose(t float64) Pose {
	// 周期 0.3s，三个点错开 0.1s
	dot1 := 0.5 + 0.5*sin(t*3.33)       // 点 1
	dot2 := 0.5 + 0.5*sin((t-0.1)*3.33) // 点 2
	dot3 := 0.5 + 0.5*sin((t-0.2)*3.33) // 点 3
	
	return Pose{
		Body: { Shape: circleShape(0.2) },
		Dots: []Dot{
			{X: -0.3, Y: 0, Radius: 0.12, Opacity: dot1},
			{X: 0, Y: 0, Radius: 0.12, Opacity: dot2},
			{X: 0.3, Y: 0, Radius: 0.12, Opacity: dot3},
		},
	}
}
```

### B. 形态变换（Morph）

```go
// 状态切换时，平滑过渡（例如 0.4s）
if elapsed < morphDuration {
	// 在两个姿态之间插值
	t := elapsed / morphDuration
	pose = BlendPose(prevPose, currPose, t)
} else {
	// 完成变换后，正常采样
	pose = currPose.PoseFn(elapsed - morphDuration)
}

// BlendPose 使用线性插值
func BlendPose(a, b Pose, t float32) Pose {
	return Pose{
		BodyAlpha: a.BodyAlpha*(1-t) + b.BodyAlpha*t,
		EyeAlpha:  a.EyeAlpha*(1-t) + b.EyeAlpha*t,
		// ... 其他字段类似
	}
}
```

### C. 径向轮廓 → 坐标点

```go
// Bloub 使用"径向轮廓"表示形状
// 64 个采样点，每个点是从中心到边界的距离（半径）

// 转换为笛卡尔坐标
points := []Point{}
for i, radius := range body.Shape {
	angle := float64(i) / 64 * 2 * Pi
	x := radius * cos(angle)
	y := radius * sin(angle)
	points = append(points, Point{x, y})
}

// 最后绘制这个闭合多边形
```

---

## 6 个模块清单

| 模块 | 文件 | 行数 | 说明 |
|------|------|------|------|
| 数学工具 | `bloub/math.go` | ~50 | 插值、缓动、常数 |
| 形状生成 | `bloub/shapes.go` | ~200 | 圆、三角、矩形 |
| 状态定义 | `bloub/states.go` | ~1500 | 14 个 PoseFn |
| 引擎核心 | `bloub/engine.go` | ~300 | 采样 + 状态管理 |
| 渲染器 | `bloub/renderer.go` | ~400 | 转换为绘制指令 |
| 集成层 | `ui/floating/bloub_*.go` | ~200 | 连接悬浮条 |

**总计**：~2650 行新增代码

---

## 实现流程图

```
开发者（或 Agent）
    ↓
1️⃣ 阅读本文档 + 完整方案
    ↓
2️⃣ 克隆 bloub 项目
    ↓
3️⃣ 创建 ui/floating/bloub/ 目录
    ↓
4️⃣ 按顺序实现 6 个模块
    ├─ 每个模块完成后编写单元测试
    └─ 不能进行下一模块
    ↓
5️⃣ 修改 ui/floating/view.go
    ├─ 集成引擎
    ├─ 集成渲染
    └─ 测试状态切换
    ↓
6️⃣ 可选：实现皮肤系统
    ├─ 支持体型选择
    └─ 支持颜色选择
    ↓
7️⃣ 完整测试
    ├─ 功能测试（9 种状态）
    ├─ 性能测试（60 FPS）
    └─ 视觉测试（与现有 UI 协调）
    ↓
🎉 完成！
```

---

## 6 个常见问题

### Q1：为什么选择 14 种 bloub 状态而不是 9 种 SayRel 状态？

**A**：SayRel 的 9 种状态都需要*明确的视觉反馈*。Bloub 提供了 14 种*语义丰富*的动画，我们选择最合适的 9 种进行映射。这样可以：
- 每个 SayRel 状态都有专属的、有意义的动画
- 保留灵活性，可以后续调整映射
- 留出空间给未来的功能扩展

### Q2：需要将 bloub 的 TypeScript 代码完全转换为 Go 吗？

**A**：不一定。有 3 种方案：
- **方案 A**：完全转换为 Go（复杂，但纯 Go，容易维护）
- **方案 B**：使用 WASM（编译 TS 为 WASM，然后调用）
- **方案 C**：转换核心逻辑到 Go，保留数据为 JSON（推荐）

**建议**：方案 C，因为 bloub 的数据（形状、颜色）本质上是静态的，逻辑转 Go 就够了。

### Q3：动画会消耗很多 CPU 吗？

**A**：不会。采样函数都是*纯数学计算*，每帧 < 1ms。关键是避免：
- 频繁内存分配（使用对象池或预分配）
- 复杂的贝塞尔曲线（bloub 已优化）
- 超高分辨率（64 采样点足够）

目标：60 FPS 下 CPU < 5%。

### Q4：如果状态切换频繁会怎样？

**A**：*形态变换*保证平滑过渡。即使用户快速按键切换录音状态，bloub 引擎也会：
1. 保存当前姿态的最后一帧
2. 在 morph 时间内（0.3-0.6s）插值到新状态
3. 完成后正常循环

结果：永远不会"闪跳"，总是平滑动画。

### Q5：颜色怎么管理？

**A**：Bloub 支持 12 种预定义颜色 + 8 种体型。建议：
- **最小版**：固定黑色身体 + 白色眼睛
- **完整版**：用户可在 Settings 中选择颜色 + 体型

详见完整方案文档的"皮肤系统"部分。

### Q6：为什么不直接用 bloub 的 Vue 组件？

**A**：因为：
1. SayRel 不用 Vue，用 Go + mygo UI
2. 需要与悬浮条的波形、按钮等 UI 元素集成
3. 体积考虑（bloub 的 Vue 组件 + 依赖较重）

所以必须提取 bloub 的*核心引擎*，在 Go 层重新实现。

---

## 下一步（For Agents）

如果你要接手这个项目，请：

1. **读完整方案**：`bloub-floating-bar-integration-plan.md`
2. **克隆 bloub**：`git clone https://github.com/jeremy-prt/bloub.git /tmp/bloub`
3. **理解状态定义**：阅读 `/tmp/bloub/src/bot/states.ts`
4. **从最简模块开始**：先实现 `bloub/math.go`（50 行）
5. **逐步推进**：按模块清单顺序完成
6. **及时测试**：每个模块都要有单元测试

**预计总时间**：3-4 周（根据经验和现有代码质量）

---

## 关键文件位置

### Bloub 源代码
```
/tmp/bloub/src/bot/
├── states.ts       ← 14 种状态定义（必读）
├── engine.ts       ← 采样引擎（必读）
├── shapes.ts       ← 形状生成（必读）
├── skins.ts        ← 颜色数据（参考）
└── math.ts         ← 工具函数（参考）
```

### SayRel 现有代码
```
/Users/yohoia/mygo-SayRel/
├── ui/floating/
│   ├── view.go      ← 要修改的地方
│   ├── style.go     ← 9 种状态定义
│   ├── palette.go   ← 颜色管理
│   └── bloub/       ← 要新建的包
└── internal/settings/
    └── settings.go  ← 可选：扩展皮肤配置
```

---

## 成功标志

✅ **技术成功**：
- 14 个状态的 pose() 函数都能正确生成姿态
- 状态切换平滑、无闪烁
- 60 FPS 运行无卡顿

✅ **集成成功**：
- 9 种 SayRel 状态都映射到对应 bloub 动画
- 与现有 UI（波形、按钮）和谐共存
- 支持主题切换（浅色/深色）

✅ **用户成功**：
- 用户能直观看出录音状态（通过动画表情）
- 动画增加了产品的"生命力"和"现代感"
- 没有引起性能问题或视觉困扰

---

**版本**：v1.0 - 快速参考指南  
**作者**：Claude Opus 5.5  
**最后更新**：2026-11-09
