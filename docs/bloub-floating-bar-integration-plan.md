# Bloub 动画头像集成到 SayRel 悬浮条 - 完整技术方案

## 项目目标

将 **bloub 的 14 种动画状态**集成到 **SayRel 悬浮条**，使悬浮条从静态胶囊变为**有生命力的动画 IP 形象**，不同录音状态对应不同的动画表情。

---

## 一、Bloub 状态系统分析

### 1.1 Bloub 的 14 种动画状态

根据 `bloub/src/bot/states.ts`，bloub 提供以下 14 种状态：

| # | StateId | 中文名 | 特点 | 持续时长 | 形态变换时间 |
|---|---------|--------|------|---------|------------|
| 1 | `idle` | 待机 | 圆形身体，眨眼，轻微凝视漂移 | 2.4s | 0.45s |
| 2 | `thinking` | 思考 | 三个跳动的点（类似加载动画） | 2.6s | 0.4s |
| 3 | `wink` | 眨眼 | 单眼眨眼，俏皮表情 | 1.6s | 0.3s |
| 4 | `wide` | 惊讶 | 眼睛睁大，抬头 | 1.8s | 0.55s |
| 5 | `alert` | 警告 | 斜向右的感叹号 "!" | 2.4s | 0.45s |
| 6 | `notify` | 通知 | 右上角蓝色通知点 | 2.2s | 0.5s |
| 7 | `exclaim` | 感叹 | 竖直的感叹号 "!" | 2.0s | 0.45s |
| 8 | `sleep` | 睡眠 | 小圆球上下弹跳 | 2.4s | 0.5s |
| 9 | `egg` | 蛋形 | 拉长成鸡蛋形状 | 1.8s | 0.4s |
| 10 | `hexagon` | 六边形 | 变成六边形 | 1.6s | 0.4s |
| 11 | `play` | 播放 | 三角形旋转 | 2.0s | 0.5s |
| 12 | `orbit` | 轨道 | 彗星轨道环绕 | 3.4s | 0.6s |
| 13 | `burst` | 爆裂 | 粒子爆炸动画 | 2.6s | 0.4s |
| 14 | `comet` | 彗星 | 彗星尾迹飞过 | 2.4s | 0.45s |

**关键特性：**
- 每个状态都有独特的**身体形状**和**眼睛表情**
- 状态切换时有**平滑的形态变换动画**（morph）
- 部分状态有**循环动画**（如 thinking 的点跳动，sleep 的弹跳）
- 支持**自定义体型**（8 种）和**颜色**（12 种）

---

## 二、SayRel 悬浮条状态系统分析

### 2.1 SayRel 的 9 种录音状态

根据 `ui/floating/style.go`，SayRel 悬浮条有以下 9 种状态：

| # | Status | 中文名 | 用途 | 当前表现 |
|---|--------|--------|------|---------|
| 1 | `idle-hidden` | 隐藏待机 | 未激活时完全透明 | 不可见 |
| 2 | `hover` | 悬停 | 鼠标悬停时显示状态点 | 黑色胶囊 + 灰点 |
| 3 | `starting-microphone` | 启动麦克风 | 正在初始化麦克风 | 扫描光圈动画 |
| 4 | `recording` | 录音中 | 正在录音（手动模式） | 波形条 + 倒计时 |
| 5 | `hands-free` | 免提录音 | 免提模式录音 | 取消/完成按钮 |
| 6 | `recording-dictating` | 录音润写中 | 录音同时 AI 处理 | 进度条 + 波形 |
| 7 | `hands-free-dictating` | 免提润写中 | 免提模式 AI 处理 | 进度条 + 按钮 |
| 8 | `error` | 错误 | 出现错误 | 红色警告卡片 |
| 9 | `long-pressing` | 长按中 | 用户长按快捷键 | 气泡提示 |

---

## 三、状态映射方案

### 3.1 映射逻辑

**核心原则：**
1. **语义匹配优先** - 录音状态的语义应匹配动画表情
2. **视觉一致性** - 动画应增强用户对当前状态的理解
3. **性能可控** - 避免过于复杂的动画影响性能

### 3.2 详细映射表

| SayRel 状态 | 映射到 Bloub | 理由 | 视觉效果 |
|-----------|-------------|------|---------|
| **idle-hidden** | `idle` | 待机状态，轻微呼吸感 | 圆形轻微缩放，偶尔眨眼 |
| **hover** | `wink` | 悬停交互，俏皮响应 | 单眼眨眼，友好感 |
| **starting-microphone** | `orbit` | 启动准备，轨道旋转 | 彗星环绕，表示加载 |
| **recording** | `play` | 正在录音，活跃状态 | 三角形旋转 + 波形 |
| **hands-free** | `wide` | 免提模式，更开放 | 眼睛睁大，表示持续监听 |
| **recording-dictating** | `thinking` | AI 处理中，思考状态 | 三个点跳动 + 进度条 |
| **hands-free-dictating** | `thinking` | 同上，免提 AI 处理 | 三个点跳动 + 按钮 |
| **error** | `alert` 或 `exclaim` | 错误警告 | 感叹号 "!" + 错误卡片 |
| **long-pressing** | `notify` | 长按提示 | 通知点 + 气泡 |

**备用映射（可选扩展）：**
- `sleep` - 用于"静音模式"或"休眠"功能
- `egg` / `hexagon` - 作为彩蛋或特殊事件
- `burst` - 录音完成时的庆祝动画
- `comet` - 快速命令模式

---

## 四、技术架构设计

### 4.1 整体架构

```
┌─────────────────────────────────────────────────────────────┐
│                     SayRel 主程序 (main.go)                   │
│  - 录音状态管理                                                │
│  - 事件分发                                                    │
└──────────────────────┬──────────────────────────────────────┘
                       │ Status 变化
                       ↓
┌─────────────────────────────────────────────────────────────┐
│              ui/floating/Bar (悬浮条组件)                      │
│  - 接收 Status 更新                                            │
│  - 映射 Status → BloubState                                   │
│  - 驱动动画引擎                                                │
└──────────────────────┬──────────────────────────────────────┘
                       │ 调用动画引擎
                       ↓
┌─────────────────────────────────────────────────────────────┐
│            ui/floating/bloub/ (Bloub 引擎移植)                │
│  ├─ engine.go          ← 核心采样引擎                          │
│  ├─ states.go          ← 14 种状态定义                         │
│  ├─ shapes.go          ← 形状算法                             │
│  ├─ skins.go           ← 颜色和体型                           │
│  ├─ renderer.go        ← SVG/Canvas 渲染器                    │
│  └─ math.go            ← 数学工具                             │
└──────────────────────┬──────────────────────────────────────┘
                       │ 返回渲染数据
                       ↓
┌─────────────────────────────────────────────────────────────┐
│            ui.Painter (mygo UI 渲染层)                        │
│  - 将 Bloub 的 SVG 路径转换为 Go Painter 指令                  │
│  - 绘制到悬浮窗                                                │
└─────────────────────────────────────────────────────────────┘
```

### 4.2 核心模块

#### 模块 1：状态映射器 (`ui/floating/state_mapper.go`)

```go
package floating

import "github.com/yohoia/mygo-sayrel/ui/floating/bloub"

// BloubStateMapper 将 SayRel 的 Status 映射到 Bloub 的 StateId
type BloubStateMapper struct {
	mapping map[Status]bloub.StateId
}

func NewBloubStateMapper() *BloubStateMapper {
	return &BloubStateMapper{
		mapping: map[Status]bloub.StateId{
			StatusIdleHidden:         bloub.StateIdle,
			StatusHover:              bloub.StateWink,
			StatusStartingMicrophone: bloub.StateOrbit,
			StatusRecording:          bloub.StatePlay,
			StatusHandsFree:          bloub.StateWide,
			StatusRecordingDictating: bloub.StateThinking,
			StatusHandsFreeDictating: bloub.StateThinking,
			StatusError:              bloub.StateAlert,
			StatusLongPressing:       bloub.StateNotify,
		},
	}
}

// Map 返回对应的 Bloub 状态
func (m *BloubStateMapper) Map(status Status) bloub.StateId {
	if state, ok := m.mapping[status]; ok {
		return state
	}
	return bloub.StateIdle // 默认
}
```

#### 模块 2：Bloub 引擎核心 (`ui/floating/bloub/engine.go`)

```go
package bloub

import "time"

// StateId 是 bloub 的 14 种状态之一
type StateId string

const (
	StateIdle     StateId = "idle"
	StateThinking StateId = "thinking"
	StateWink     StateId = "wink"
	StateWide     StateId = "wide"
	StateAlert    StateId = "alert"
	StateNotify   StateId = "notify"
	StateExclaim  StateId = "exclaim"
	StateSleep    StateId = "sleep"
	StateEgg      StateId = "egg"
	StateHexagon  StateId = "hexagon"
	StatePlay     StateId = "play"
	StateOrbit    StateId = "orbit"
	StateBurst    StateId = "burst"
	StateComet    StateId = "comet"
)

// Pose 表示某一时刻的完整姿态（身体、眼睛、装饰）
type Pose struct {
	Body        Body       // 身体形状
	Eyes        [2]Eye     // 两只眼睛
	Dots        []Dot      // 装饰点（thinking 的三个点等）
	BodyAlpha   float32    // 身体透明度
	EyeAlpha    float32    // 眼睛透明度
}

// Body 表示身体的形状
type Body struct {
	Shape   []float32  // 径向轮廓（64 个采样点）
	CenterX float32
	CenterY float32
	Rotation float32
}

// Eye 表示一只眼睛
type Eye struct {
	Width  float32
	Height float32
	Open   float32  // 0=闭眼, 1=睁眼
	PosX   float32
	PosY   float32
}

// Dot 表示装饰点
type Dot struct {
	X       float32
	Y       float32
	Radius  float32
	Opacity float32
}

// Engine 是时间采样引擎
type Engine struct {
	currentState StateId
	startTime    time.Time
	scale        float32  // 缩放比例
}

// NewEngine 创建引擎实例
func NewEngine(scale float32) *Engine {
	return &Engine{
		currentState: StateIdle,
		startTime:    time.Now(),
		scale:        scale,
	}
}

// SetState 切换到新状态
func (e *Engine) SetState(state StateId) {
	e.currentState = state
	e.startTime = time.Now()
}

// Sample 在时间 t 采样，返回当前帧的姿态
func (e *Engine) Sample(t time.Time) Pose {
	elapsed := t.Sub(e.startTime).Seconds()
	
	// 根据当前状态调用对应的 pose 函数
	state := GetStateDef(e.currentState)
	return state.PoseFn(elapsed)
}
```

#### 模块 3：状态定义 (`ui/floating/bloub/states.go`)

```go
package bloub

import "math"

// StateDef 定义一个状态的属性和姿态函数
type StateDef struct {
	ID       StateId
	Duration float64              // 建议持续时长（秒）
	Morph    float64              // 形态变换时长（秒）
	PoseFn   func(t float64) Pose // 时间采样函数
}

// GetStateDef 根据 StateId 返回状态定义
func GetStateDef(id StateId) StateDef {
	defs := map[StateId]StateDef{
		StateIdle:     idleState(),
		StateThinking: thinkingState(),
		StateWink:     winkState(),
		StateWide:     wideState(),
		StateAlert:    alertState(),
		StateNotify:   notifyState(),
		StatePlay:     playState(),
		StateOrbit:    orbitState(),
		// ... 其他状态
	}
	
	if def, ok := defs[id]; ok {
		return def
	}
	return idleState() // 默认
}

// idleState - 待机状态：圆形身体，轻微呼吸
func idleState() StateDef {
	return StateDef{
		ID:       StateIdle,
		Duration: 2.4,
		Morph:    0.45,
		PoseFn: func(t float64) Pose {
			// 轻微呼吸效果（缩放 0.98-1.02）
			breathe := 1.0 + 0.02*math.Sin(t*2.0)
			
			return Pose{
				Body: Body{
					Shape:   circleShape(float32(breathe)),
					CenterX: 0,
					CenterY: 0,
				},
				Eyes: [2]Eye{
					{Width: 0.236, Height: 0.464, Open: 1, PosX: -0.1, PosY: -0.05},
					{Width: 0.236, Height: 0.464, Open: 1, PosX: 0.1, PosY: -0.05},
				},
				BodyAlpha: 1.0,
				EyeAlpha:  1.0,
			}
		},
	}
}

// thinkingState - 思考状态：三个跳动的点
func thinkingState() StateDef {
	return StateDef{
		ID:       StateThinking,
		Duration: 2.6,
		Morph:    0.4,
		PoseFn: func(t float64) Pose {
			// 三个点依次跳动（0.3s 周期）
			dotPulse := func(index int) float32 {
				phase := t*3.33 - float64(index)*0.33
				return float32(0.5 + 0.5*math.Sin(phase*2*math.Pi))
			}
			
			return Pose{
				Body: Body{
					Shape:   circleShape(0.2), // 中间的点（缩小）
					CenterX: 0,
					CenterY: 0,
				},
				Dots: []Dot{
					{X: -0.3, Y: 0, Radius: 0.12, Opacity: 0.5 + 0.5*dotPulse(0)},
					{X: 0.3, Y: 0, Radius: 0.12, Opacity: 0.5 + 0.5*dotPulse(2)},
				},
				BodyAlpha: 1.0,
				EyeAlpha:  0.0, // 无眼睛
			}
		},
	}
}

// winkState - 眨眼状态：一只眼睛闭合
func winkState() StateDef {
	return StateDef{
		ID:       StateWink,
		Duration: 1.6,
		Morph:    0.3,
		PoseFn: func(t float64) Pose {
			return Pose{
				Body: Body{
					Shape: circleShape(1.0),
				},
				Eyes: [2]Eye{
					{Width: 0.236, Height: 0.464, Open: 1, PosX: -0.1, PosY: -0.05}, // 左眼睁开
					{Width: 0.447, Height: 0.089, Open: 1, PosX: 0.1, PosY: -0.05},  // 右眼闭合（变扁）
				},
				BodyAlpha: 1.0,
				EyeAlpha:  1.0,
			}
		},
	}
}

// playState - 播放状态：三角形旋转
func playState() StateDef {
	return StateDef{
		ID:       StatePlay,
		Duration: 2.0,
		Morph:    0.5,
		PoseFn: func(t float64) Pose {
			// 三角形旋转（1.5s 一圈）
			angle := float32(t * 2 * math.Pi / 1.5)
			
			return Pose{
				Body: Body{
					Shape:    triangleShape(),
					Rotation: angle,
				},
				BodyAlpha: 1.0,
				EyeAlpha:  0.0, // 三角形无眼睛
			}
		},
	}
}

// orbitState - 轨道状态：彗星环绕
func orbitState() StateDef {
	return StateDef{
		ID:       StateOrbit,
		Duration: 3.4,
		Morph:    0.6,
		PoseFn: func(t float64) Pose {
			// 彗星绕圈（2s 一圈）
			angle := t * 2 * math.Pi / 2.0
			radius := float32(0.5)
			
			return Pose{
				Body: Body{
					Shape: circleShape(0.15), // 小圆球
				},
				Dots: []Dot{
					{
						X:       radius * float32(math.Cos(angle)),
						Y:       radius * float32(math.Sin(angle)),
						Radius:  0.08,
						Opacity: 1.0,
					},
				},
				BodyAlpha: 1.0,
				EyeAlpha:  0.0,
			}
		},
	}
}

// alertState - 警告状态：感叹号
func alertState() StateDef {
	return StateDef{
		ID:       StateAlert,
		Duration: 2.4,
		Morph:    0.45,
		PoseFn: func(t float64) Pose {
			// 感叹号：竖条 + 底部点
			return Pose{
				Body: Body{
					Shape:   rectangleShape(0.15, 0.6), // 竖条
					CenterY: -0.1,
				},
				Dots: []Dot{
					{X: 0, Y: 0.4, Radius: 0.1, Opacity: 1.0}, // 底部点
				},
				BodyAlpha: 1.0,
				EyeAlpha:  0.0,
			}
		},
	}
}

// notifyState - 通知状态：右上角蓝点
func notifyState() StateDef {
	return StateDef{
		ID:       StateNotify,
		Duration: 2.2,
		Morph:    0.5,
		PoseFn: func(t float64) Pose {
			// 蓝点闪烁（0.5s 周期）
			pulse := float32(1.0 + 0.2*math.Sin(t*4*math.Pi))
			
			return Pose{
				Body: Body{
					Shape: circleShape(1.0),
				},
				Eyes: [2]Eye{
					{Width: 0.505, Height: 0.498, Open: 1, PosX: -0.12, PosY: -0.05},
					{Width: 0.505, Height: 0.498, Open: 1, PosX: 0.12, PosY: -0.05},
				},
				Dots: []Dot{
					{X: 0.5, Y: -0.5, Radius: 0.12 * pulse, Opacity: 1.0}, // 右上角蓝点
				},
				BodyAlpha: 1.0,
				EyeAlpha:  1.0,
			}
		},
	}
}

// wideState - 惊讶状态：眼睛睁大
func wideState() StateDef {
	return StateDef{
		ID:       StateWide,
		Duration: 1.8,
		Morph:    0.55,
		PoseFn: func(t float64) Pose {
			return Pose{
				Body: Body{
					Shape: circleShape(1.0),
				},
				Eyes: [2]Eye{
					{Width: 0.356, Height: 0.875, Open: 1, PosX: -0.15, PosY: -0.1}, // 眼睛更大更圆
					{Width: 0.356, Height: 0.875, Open: 1, PosX: 0.15, PosY: -0.1},
				},
				BodyAlpha: 1.0,
				EyeAlpha:  1.0,
			}
		},
	}
}
```

#### 模块 4：形状生成工具 (`ui/floating/bloub/shapes.go`)

```go
package bloub

import "math"

const ProfileSamples = 64 // 轮廓采样点数量

// circleShape 生成圆形轮廓（64 个半径值）
func circleShape(radius float32) []float32 {
	shape := make([]float32, ProfileSamples)
	for i := range shape {
		shape[i] = radius
	}
	return shape
}

// triangleShape 生成三角形轮廓
func triangleShape() []float32 {
	shape := make([]float32, ProfileSamples)
	for i := 0; i < ProfileSamples; i++ {
		angle := float64(i) / float64(ProfileSamples) * 2 * math.Pi
		// 三角形顶点在 0°, 120°, 240°
		// 使用正三角形的径向函数
		r := 1.0 / math.Cos(math.Mod(angle+math.Pi/6, 2*math.Pi/3)-math.Pi/6)
		shape[i] = float32(r * 0.6) // 缩放到合适大小
	}
	return shape
}

// rectangleShape 生成矩形轮廓（用于感叹号竖条）
func rectangleShape(width, height float32) []float32 {
	shape := make([]float32, ProfileSamples)
	hw := width / 2
	hh := height / 2
	
	for i := 0; i < ProfileSamples; i++ {
		angle := float64(i) / float64(ProfileSamples) * 2 * math.Pi
		// 矩形的径向距离
		cos := float32(math.Cos(angle))
		sin := float32(math.Sin(angle))
		
		if math.Abs(float64(cos)) > math.Abs(float64(sin)) {
			shape[i] = hw / float32(math.Abs(float64(cos)))
		} else {
			shape[i] = hh / float32(math.Abs(float64(sin)))
		}
	}
	return shape
}

// BlendShapes 在两个形状之间插值（形态变换动画）
func BlendShapes(from, to []float32, t float32) []float32 {
	if len(from) != len(to) || len(from) != ProfileSamples {
		return from
	}
	
	result := make([]float32, ProfileSamples)
	for i := 0; i < ProfileSamples; i++ {
		result[i] = from[i]*(1-t) + to[i]*t
	}
	return result
}
```

#### 模块 5：渲染器 (`ui/floating/bloub/renderer.go`)

```go
package bloub

import (
	"math"
	"github.com/egoist/mygo/ui"
)

// Renderer 将 Pose 转换为 mygo UI 绘制指令
type Renderer struct {
	scale float32 // 缩放比例（像素单位）
}

func NewRenderer(scale float32) *Renderer {
	return &Renderer{scale: scale}
}

// RenderBody 渲染身体形状
func (r *Renderer) RenderBody(p *ui.Painter, pose Pose, color ui.Color) {
	body := pose.Body
	
	// 将径向轮廓转换为笛卡尔坐标点
	points := make([]ui.Point, len(body.Shape))
	for i, radius := range body.Shape {
		angle := float64(i) / float64(len(body.Shape)) * 2 * math.Pi
		x := float64(radius) * math.Cos(angle)
		y := float64(radius) * math.Sin(angle)
		
		// 应用旋转
		if body.Rotation != 0 {
			cos := math.Cos(float64(body.Rotation))
			sin := math.Sin(float64(body.Rotation))
			x, y = x*cos-y*sin, x*sin+y*cos
		}
		
		// 应用平移和缩放
		points[i] = ui.Point{
			X: float32(x)*r.scale + body.CenterX*r.scale,
			Y: float32(y)*r.scale + body.CenterY*r.scale,
		}
	}
	
	// 绘制闭合路径
	p.Path(points...).Fill(color.WithAlpha(pose.BodyAlpha))
}

// RenderEyes 渲染眼睛
func (r *Renderer) RenderEyes(p *ui.Painter, pose Pose, color ui.Color) {
	if pose.EyeAlpha <= 0 {
		return
	}
	
	for _, eye := range pose.Eyes {
		// 眼睛是椭圆形
		centerX := eye.PosX * r.scale
		centerY := eye.PosY * r.scale
		radiusX := eye.Width * r.scale * 0.5
		radiusY := eye.Height * r.scale * 0.5 * eye.Open // Open 控制眼睛睁闭
		
		// 绘制椭圆
		p.Ellipse(
			ui.Rect{
				X: centerX - radiusX,
				Y: centerY - radiusY,
				W: radiusX * 2,
				H: radiusY * 2,
			},
		).Fill(color.WithAlpha(pose.EyeAlpha))
	}
}

// RenderDots 渲染装饰点
func (r *Renderer) RenderDots(p *ui.Painter, pose Pose, color ui.Color) {
	for _, dot := range pose.Dots {
		p.Circle(
			dot.X*r.scale,
			dot.Y*r.scale,
			dot.Radius*r.scale,
		).Fill(color.WithAlpha(dot.Opacity))
	}
}

// Render 渲染完整帧
func (r *Renderer) Render(p *ui.Painter, pose Pose, bodyColor, eyeColor ui.Color) {
	// 先渲染身体
	r.RenderBody(p, pose, bodyColor)
	
	// 再渲染装饰点
	r.RenderDots(p, pose, bodyColor)
	
	// 最后渲染眼睛（叠加在上面）
	r.RenderEyes(p, pose, eyeColor)
}
```

#### 模块 6：集成到悬浮条 (`ui/floating/view.go` 修改)

```go
// 在 Bar 结构中添加 bloub 引擎
type Bar struct {
	// ... 现有字段
	
	// Bloub 动画引擎
	bloubEngine  *bloub.Engine
	bloubMapper  *BloubStateMapper
	bloubRenderer *bloub.Renderer
	lastStatus   Status // 用于检测状态变化
}

// 初始化 Bloub 引擎
func NewBar() *Bar {
	b := &Bar{
		bloubEngine:   bloub.NewEngine(17.0), // 17px 是悬浮条高度的一半
		bloubMapper:   NewBloubStateMapper(),
		bloubRenderer: bloub.NewRenderer(17.0),
		lastStatus:    StatusIdleHidden,
	}
	return b
}

// 修改 View 方法，集成 bloub 渲染
func (b *Bar) View(c *ui.Context) {
	// ... 现有代码
	
	// 检测状态变化
	if b.Status != b.lastStatus {
		bloubState := b.bloubMapper.Map(b.Status)
		b.bloubEngine.SetState(bloubState)
		b.lastStatus = b.Status
	}
	
	// 采样当前帧
	pose := b.bloubEngine.Sample(time.Now())
	
	// 在胶囊内渲染 bloub 动画
	capsule.Draw(func(p *ui.Painter, r ui.Rect) {
		// 计算中心位置
		centerX := r.X + r.W/2
		centerY := r.Y + r.H/2
		
		// 设置变换原点
		p.Save()
		p.Translate(centerX, centerY)
		
		// 渲染 bloub
		b.bloubRenderer.Render(p, pose, capsuleBackground, ui.RGBA(255, 255, 255, 1))
		
		p.Restore()
		
		// 请求下一帧
		c.AnimationFrame()
	})
}
```

---

## 五、实现步骤

### 阶段 1：环境准备（1-2 天）

**Step 1.1 - 创建目录结构**
```bash
mkdir -p ui/floating/bloub
mkdir -p ui/floating/bloub/testdata
```

**Step 1.2 - 提取 bloub 核心代码**
- 从 `bloub/src/bot/` 复制以下文件到临时目录：
  - `states.ts` (616 行)
  - `engine.ts` (558 行)
  - `shape.ts` (310 行)
  - `skins.ts` (147 行)
  - `math.ts` (31 行)
  - `profiles.ts` (2077 行 - 形状数据)

**Step 1.3 - 转换为 Go**
- 可选方案 A：手动转换 TypeScript → Go
- 可选方案 B：使用 WASM 直接运行 TypeScript 代码
- **推荐方案 C**：转换核心逻辑到 Go，保留数据文件为 JSON

---

### 阶段 2：核心引擎实现（3-5 天）

**Step 2.1 - 实现数学工具** (`bloub/math.go`)
- 插值函数 (lerp)
- 缓动函数 (easings)
- 数学常量 (TAU, PI)

**Step 2.2 - 实现形状生成** (`bloub/shapes.go`)
- 圆形生成器
- 三角形生成器
- 矩形生成器
- 形状插值器

**Step 2.3 - 实现状态定义** (`bloub/states.go`)
- 14 个状态的 PoseFn 实现
- 每个状态 50-100 行 Go 代码
- **预计总量**：~1500 行

**Step 2.4 - 实现引擎核心** (`bloub/engine.go`)
- 时间采样逻辑
- 状态切换逻辑
- 形态变换（morph）插值

**Step 2.5 - 单元测试**
```go
// bloub/engine_test.go
func TestEngineIdle(t *testing.T) {
	engine := NewEngine(1.0)
	engine.SetState(StateIdle)
	
	pose := engine.Sample(time.Now())
	assert.Equal(t, 1.0, pose.BodyAlpha)
	assert.Len(t, pose.Body.Shape, 64)
}
```

---

### 阶段 3：渲染器实现（2-3 天）

**Step 3.1 - 实现基础渲染器** (`bloub/renderer.go`)
- 径向轮廓 → 笛卡尔坐标转换
- SVG 路径生成
- mygo Painter 适配

**Step 3.2 - 实现高级特性**
- 眼睛渲染（椭圆 + 睁闭动画）
- 装饰点渲染（圆形 + 透明度）
- 颜色管理

**Step 3.3 - 渲染测试**
```go
// bloub/renderer_test.go
func TestRenderCircle(t *testing.T) {
	renderer := NewRenderer(10.0)
	pose := Pose{
		Body: Body{Shape: circleShape(1.0)},
	}
	
	// 渲染到测试 canvas
	// 验证输出路径
}
```

---

### 阶段 4：集成到悬浮条（3-4 天）

**Step 4.1 - 创建状态映射器** (`ui/floating/state_mapper.go`)
- 实现 9 → 14 的映射表
- 提供可配置接口

**Step 4.2 - 修改 Bar 结构**
- 添加 bloub 引擎字段
- 添加状态检测逻辑

**Step 4.3 - 集成渲染**
- 在 `View()` 中调用 bloub 渲染
- 调整位置、缩放
- 处理颜色主题

**Step 4.4 - 平滑过渡**
- 实现状态切换的形态变换动画
- 保持原有波形、进度条等 UI 元素

---

### 阶段 5：皮肤系统（2-3 天）

**Step 5.1 - 扩展 Settings**
```go
// internal/settings/settings.go
type Settings struct {
	// ...
	BloubSkin BloubSkinConfig `json:"bloubSkin"`
}

type BloubSkinConfig struct {
	Shape string `json:"shape"` // "circle", "capsule", "triangle"...
	Color string `json:"color"` // hex color
}
```

**Step 5.2 - 皮肤数据**
- 从 bloub/skins.ts 提取 12 种颜色
- 定义 8 种体型

**Step 5.3 - Hub UI 集成**
- 新增皮肤选择页面
- 实时预览

---

### 阶段 6：测试与优化（3-5 天）

**Step 6.1 - 功能测试**
- 每个状态的动画是否正确
- 状态切换是否平滑
- 性能是否满足 60fps

**Step 6.2 - 边界测试**
- 快速切换状态
- 长时间运行
- 不同屏幕分辨率

**Step 6.3 - 性能优化**
- 减少内存分配
- 优化渲染路径
- 缓存形状数据

---

## 六、技术细节与注意事项

### 6.1 坐标系转换

**Bloub 坐标系：**
- 原点在中心
- Y 轴向下为正
- 单位：相对于"静止圆形半径"的比例

**SayRel 坐标系（mygo UI）：**
- 原点在左上角
- Y 轴向下为正
- 单位：像素

**转换公式：**
```go
// Bloub → SayRel
pixelX = bloubX * scale + centerX
pixelY = bloubY * scale + centerY

// scale 通常是悬浮条高度的一半（~17px）
```

### 6.2 形态变换（Morph）

Bloub 的核心特性是状态切换时的**平滑形态变换**：

```go
// 在切换状态时，保存上一个状态的最后一帧
prevPose := engine.Sample(time.Now())

// 切换到新状态
engine.SetState(newState)
newStateStartTime := time.Now()

// 在 morph 时间内（例如 0.4s），插值两个姿态
func sample(t time.Time) Pose {
	elapsed := t.Sub(newStateStartTime).Seconds()
	morphDuration := newState.Morph
	
	if elapsed < morphDuration {
		// 插值阶段
		t := elapsed / morphDuration
		return BlendPose(prevPose, newState.PoseFn(0), t)
	} else {
		// 已完成变换，正常采样
		localTime := elapsed - morphDuration
		return newState.PoseFn(localTime)
	}
}
```

### 6.3 性能优化建议

**关键指标：**
- 目标帧率：60 FPS（16.6ms per frame）
- 采样开销：< 1ms
- 渲染开销：< 5ms

**优化措施：**
1. **缓存形状轮廓** - 预计算 64 个采样点
2. **避免重复分配** - 复用 slice
3. **简化复杂状态** - 对于手机端，可降低采样点数量到 32
4. **按需渲染** - idle 状态降低帧率到 30fps

### 6.4 兼容性处理

**与现有 UI 元素共存：**
- Bloub 动画作为**背景层**
- 波形、进度条、按钮作为**前景层**
- 通过 `z-index` / 绘制顺序控制

**颜色主题适配：**
```go
// 根据系统主题调整 bloub 颜色
func getBloubColors(darkMode bool) (bodyColor, eyeColor ui.Color) {
	if darkMode {
		return ui.Hex("#0a0a0c"), ui.Hex("#ffffff") // 黑身白眼
	} else {
		return ui.Hex("#f1efe9"), ui.Hex("#0a0a0c") // 白身黑眼
	}
}
```

---

## 七、数据流示意图

```
用户触发录音
    ↓
main.go 更新 Status: StatusRecording
    ↓
Bar.View() 检测到 Status 变化
    ↓
BloubStateMapper.Map(StatusRecording) → bloub.StatePlay
    ↓
BloubEngine.SetState(StatePlay)
    ↓
每帧调用 BloubEngine.Sample(time.Now())
    ↓
返回 Pose {
  Body: { Shape: triangleShape(), Rotation: angle },
  Eyes: [ ... ],
  ...
}
    ↓
BloubRenderer.Render(painter, pose, colors)
    ↓
mygo Painter 绘制到悬浮窗
    ↓
显示：旋转的三角形 + 波形条
```

---

## 八、可选扩展功能

### 8.1 用户自定义动画

允许用户选择不同的状态映射：

```go
// 例如用户可以选择：
// recording → orbit（轨道动画）而不是 play（三角形）
```

### 8.2 动画序列

某些场景播放多个状态的组合：

```go
// 录音完成时：burst（爆裂） → idle（回到待机）
```

### 8.3 彩蛋动画

特殊事件触发隐藏动画：

```go
// 长按 10 秒 → comet（彗星飞过）
// 连续录音 100 次 → burst（庆祝爆裂）
```

---

## 九、风险与缓解措施

| 风险 | 影响 | 缓解措施 |
|------|------|--------|
| **TypeScript → Go 转换复杂** | 开发周期 ↑ | 优先转换核心逻辑，保留数据为 JSON |
| **性能不达标** | 用户体验 ↓ | 降低采样精度，缓存形状，按需渲染 |
| **与现有 UI 冲突** | 视觉混乱 | 分层渲染，bloub 作为背景 |
| **动画过于花哨** | 分散注意力 | 提供"简化模式"，关闭复杂动画 |
| **状态映射不直观** | 用户困惑 | A/B 测试，收集反馈，调整映射 |

---

## 十、验收标准

### 功能验收

- [ ] 所有 9 种 SayRel 状态都能映射到对应的 bloub 动画
- [ ] 状态切换时有平滑的形态变换动画
- [ ] 动画循环播放正确（如 thinking 的点跳动）
- [ ] 支持浅色/深色主题
- [ ] 支持至少 3 种体型和 5 种颜色的皮肤切换

### 性能验收

- [ ] 60 FPS 流畅运行（MacBook Pro 2020+）
- [ ] CPU 占用 < 5%（空闲时）
- [ ] 内存占用增量 < 10MB

### 视觉验收

- [ ] 动画与录音状态语义一致
- [ ] 动画不遮挡关键信息（波形、倒计时、按钮）
- [ ] 颜色与 SayRel 整体设计协调

---

## 十一、时间估算

| 阶段 | 工作量 | 时间 |
|------|--------|------|
| 阶段 1：环境准备 | 基础设施搭建 | 1-2 天 |
| 阶段 2：核心引擎 | ~2000 行 Go 代码 | 3-5 天 |
| 阶段 3：渲染器 | ~500 行 + 测试 | 2-3 天 |
| 阶段 4：集成悬浮条 | 修改现有代码 | 3-4 天 |
| 阶段 5：皮肤系统 | UI + 配置 | 2-3 天 |
| 阶段 6：测试优化 | 测试 + 调优 | 3-5 天 |
| **总计** | **核心开发** | **14-22 天** |
| 缓冲时间 | 应对意外 | +5 天 |
| **最终估算** | **完整实现** | **3-4 周** |

---

## 十二、决策清单

在开始实现前，需要确认以下决策：

### 技术选型

- [ ] **方案选择**：手动转换 Go / WASM / 混合方案？
  - **推荐**：核心逻辑转 Go，数据保留 JSON

- [ ] **状态映射确认**：是否同意上述 9→14 映射表？
  - 可以调整，例如 `error` 是用 `alert` 还是 `exclaim`？

- [ ] **动画复杂度**：是否实现全部 14 种状态？
  - **最小方案**：只实现 5 种核心状态（idle, thinking, play, wink, alert）
  - **完整方案**：实现全部 14 种

### 功能范围

- [ ] **皮肤系统**：是否实现体型+颜色自定义？
  - **最小方案**：仅支持颜色切换
  - **完整方案**：8 体型 × 12 颜色

- [ ] **用户配置**：是否允许用户自定义状态映射？
  - **最小方案**：固定映射
  - **扩展方案**：用户可配置

- [ ] **性能优先级**：是否接受降低动画复杂度以保证性能？
  - 例如：手机端使用简化版动画

---

## 十三、参考资料

### Bloub 项目

- **GitHub**：https://github.com/jeremy-prt/bloub
- **Demo**：https://bloub.vercel.app/
- **许可**：MIT
- **关键文件**：
  - `src/bot/states.ts` - 状态定义
  - `src/bot/engine.ts` - 引擎核心
  - `docs/architecture.md` - 架构说明

### SayRel 项目

- **悬浮条代码**：`ui/floating/`
- **状态定义**：`ui/floating/style.go`
- **渲染逻辑**：`ui/floating/view.go`

### 技术文档

- **mygo UI 文档**：（假设项目内部文档）
- **Go SVG 渲染**：标准库 `image/svg` 或第三方库
- **动画原理**：线性插值、缓动函数

---

## 附录：快速启动指南（For Other Agents）

如果你是另一个 agent，需要基于这份方案开始实现，请按以下步骤：

### Step 1：克隆 bloub 项目

```bash
cd /tmp
git clone https://github.com/jeremy-prt/bloub.git
```

### Step 2：阅读核心文件

```bash
cat bloub/src/bot/states.ts    # 理解状态定义
cat bloub/src/bot/engine.ts    # 理解采样逻辑
cat bloub/src/bot/shape.ts     # 理解形状生成
```

### Step 3：创建 Go 包结构

```bash
cd /Users/yohoia/mygo-SayRel
mkdir -p ui/floating/bloub
```

### Step 4：开始转换

从最简单的开始：

1. `bloub/math.go` - 数学工具（~50 行）
2. `bloub/shapes.go` - 形状生成（~200 行）
3. `bloub/states.go` - 状态定义（~1500 行，最耗时）
4. `bloub/engine.go` - 引擎核心（~300 行）
5. `bloub/renderer.go` - 渲染器（~400 行）

### Step 5：测试

每完成一个模块，立即编写单元测试：

```bash
go test ./ui/floating/bloub/...
```

### Step 6：集成

最后修改 `ui/floating/view.go`，集成 bloub 引擎。

---

## 联系与反馈

如有疑问或需要澄清，请提供：

1. **哪个阶段**不清楚？
2. **哪个模块**需要更详细的说明？
3. **技术选型**是否需要调整？

我会根据反馈完善这份方案。

---

**版本历史：**
- v1.0 - 2026-11-09 - 初始版本
- （后续版本将记录在这里）

**作者：** Claude Opus 5.5  
**项目：** SayRel - Bloub 集成方案
