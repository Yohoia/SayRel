# Bloub 动画悬浮条 - 实现路线图

## 📋 文档清单

本项目已为你准备了 **3 份核心文档**，按复杂度递进：

### 1️⃣ **快速参考** (`bloub-quick-reference.md`)
- **目标读者**：想快速了解项目的人
- **内容**：1 页纸概览、核心概念、常见问题
- **阅读时间**：15 分钟
- **何时读**：作为入门第一步

### 2️⃣ **集成评估** (`bloub-integration-assessment.md`)
- **目标读者**：决策者、项目经理
- **内容**：技术可行性评估、3 个方案对比、风险分析
- **阅读时间**：30 分钟
- **何时读**：需要做技术决策时

### 3️⃣ **完整实现方案** (`bloub-floating-bar-integration-plan.md`)
- **目标读者**：开发者、其他 AI Agent
- **内容**：详细的架构、代码示例、6 个模块、完整步骤
- **阅读时间**：1-2 小时（认真阅读）
- **何时读**：开始编码前必读

---

## 🚀 快速启动（3 步）

### Step 1：理解整体方案
```bash
cat docs/bloub-quick-reference.md
```

### Step 2：阅读完整技术方案
```bash
cat docs/bloub-floating-bar-integration-plan.md
```

### Step 3：开始实现（或委托给 Agent）
根据方案中的"实现步骤"部分，按阶段进行

---

## 📊 项目规模估算

| 维度 | 数值 |
|------|------|
| **总代码量** | ~2,650 行 Go 代码 |
| **新文件数** | ~6 个 Go 文件 + 1 配置文件 |
| **修改现有文件** | 2-3 个（floating/view.go 等） |
| **单元测试** | ~500 行测试代码 |
| **预计工作量** | 3-4 周（1 名开发者） |
| **难度级别** | 中等（数学 + 动画逻辑） |

---

## 🎯 核心创新点

### 问题陈述
SayRel 的悬浮条目前是**静态的黑色胶囊**，无法表达录音状态的"情感"和"生命力"。

### 解决方案
集成 **bloub 项目的 14 种动画状态**，使悬浮条根据录音状态自动展示对应的表情和动画。

### 状态映射
```
9 种 SayRel 录音状态  →  14 种 Bloub 动画状态  →  独特的视觉表现

例如：
- recording（录音）      →  play（三角形旋转）     →  活动感
- recording-dictating    →  thinking（点跳动）     →  处理感
- error（错误）         →  alert（感叹号）       →  警告感
```

---

## 🏗️ 技术架构

**5 层架构**（从下到上）：

```
Layer 5: UI 显示      ← mygo Painter 最终输出
Layer 4: 渲染器       ← 转换 Pose → 绘制指令
Layer 3: 引擎核心     ← 纯函数时间采样
Layer 2: 状态定义     ← 14 种 StateId + pose()
Layer 1: 映射器       ← 9 种 Status → 14 种 State
```

**关键特性**：
- ✅ **纯函数引擎** - 同一时刻输入必得相同输出，易测试
- ✅ **平滑形态变换** - 状态切换时 0.3-0.6s 的插值动画
- ✅ **高性能** - 每帧采样 < 1ms，60 FPS 无压力
- ✅ **模块化** - 6 个独立模块，逐步实现

---

## 📁 代码组织结构

实现后，项目结构将如下：

```
/Users/yohoia/mygo-SayRel/
├── ui/floating/
│   ├── bloub/
│   │   ├── math.go           (50 行)   - 数学工具
│   │   ├── math_test.go      (100 行)  - 单元测试
│   │   ├── shapes.go         (200 行)  - 形状生成
│   │   ├── shapes_test.go    (150 行)
│   │   ├── states.go         (1500 行) - 状态定义【最复杂】
│   │   ├── states_test.go    (200 行)
│   │   ├── engine.go         (300 行)  - 引擎核心
│   │   ├── engine_test.go    (150 行)
│   │   ├── renderer.go       (400 行)  - 渲染器
│   │   └── renderer_test.go  (200 行)
│   ├── state_mapper.go       (80 行)   - 映射层 ← 新增
│   ├── view.go               (修改)    - 集成层
│   └── palette.go            (修改)    - 可选：颜色扩展
├── docs/
│   ├── bloub-quick-reference.md          ← 你在读
│   ├── bloub-integration-assessment.md
│   ├── bloub-floating-bar-integration-plan.md
│   ├── bloub-implementation-checklist.md
│   └── IMPLEMENTATION_ROADMAP.md
└── ...
```

---

## ⏱️ 实现阶段（预计 3-4 周）

| 阶段 | 工作 | 时间 | 产出 |
|------|------|------|------|
| **准备** | 环境搭建、bloub 源码研究 | 1-2 天 | 项目框架 |
| **引擎** | 数学工具 → 形状生成 → 状态定义 → 核心引擎 | 3-5 天 | `bloub/` 包 |
| **渲染** | 坐标转换、路径生成、mygo 适配 | 2-3 天 | 渲染输出 |
| **集成** | 状态映射、悬浮条修改、功能测试 | 3-4 天 | 工作的动画 |
| **皮肤** | 颜色 + 体型系统（可选） | 2-3 天 | 用户定制 |
| **优化** | 性能调优、边界测试、视觉调整 | 3-5 天 | 生产就绪 |

---

## ✅ 验收标准

### 功能验收
- [ ] 9 种 SayRel 状态都能映射到对应 bloub 动画
- [ ] 状态切换有平滑的形态变换
- [ ] 每个动画循环播放正确
- [ ] 支持浅色/深色主题
- [ ] 所有状态的单元测试通过

### 性能验收
- [ ] 60 FPS 流畅运行
- [ ] CPU 占用增量 < 5%（空闲时）
- [ ] 内存占用增量 < 10MB

### 视觉验收
- [ ] 动画与状态语义一致
- [ ] 不遮挡关键信息
- [ ] 与 SayRel 设计语言协调

---

## 🔗 关键资源

### Bloub 项目
- **GitHub**：https://github.com/jeremy-prt/bloub
- **许可**：MIT
- **关键文件**：`src/bot/` 目录

### SayRel 现有代码
- **悬浮条**：`ui/floating/` 
- **状态定义**：`ui/floating/style.go`（9 种状态）
- **渲染**：`ui/floating/view.go`（~2400 行）

### 参考文档
- bloub 的 `docs/architecture.md` - 架构说明
- bloub 的 `docs/measurements.md` - 数据由来

---

## 🎓 学习路径

如果你是第一次接触这个项目，建议阅读顺序：

```
1. 这份 ROADMAP（你现在在读）
   ↓
2. bloub-quick-reference.md（快速概览）
   ↓
3. 克隆 bloub，阅读 src/bot/states.ts（理解状态）
   ↓
4. 阅读 bloub-floating-bar-integration-plan.md（详细方案）
   ↓
5. 创建 ui/floating/bloub/ 目录，开始编码
   ↓
6. 按模块清单逐个实现 + 测试
```

---

## 🤔 常见问题的快速答案

**Q：需要用 TypeScript 吗？**  
A：不需要，完全用 Go 实现，保留 bloub 的数据结构和算法。

**Q：会影响悬浮条的现有功能吗？**  
A：不会。bloub 作为背景层，现有的波形、按钮、进度条等都在前面。

**Q：用户的网络会不会因为动画变慢？**  
A：不会。动画完全本地计算，不涉及网络。

**Q：可以关闭动画吗？**  
A：可以扩展 Settings 添加开关，但方案中暂未规划。

**Q：支持移动设备吗？**  
A：当前方案针对 macOS。移动设备需要调整（简化动画、降低帧率）。

---

## 🚨 已知风险与缓解

| 风险 | 缓解措施 |
|------|---------|
| TS → Go 转换复杂 | 优先转换核心逻辑，保留数据为 JSON |
| 性能不达标 | 降低采样精度、缓存形状、按需渲染 |
| 动画过花哨 | 提供简化模式，关闭复杂动画 |
| 快速状态切换 | 依赖 morph 插值自动处理 |

---

## 📞 需要帮助？

如果遇到问题，请查阅：

1. **快速参考**：`bloub-quick-reference.md` 的 FAQ 部分
2. **完整方案**：`bloub-floating-bar-integration-plan.md` 的对应章节
3. **评估文档**：`bloub-integration-assessment.md` 的风险部分

如果以上都找不到答案，请记录问题并反馈。

---

## 📋 下一步

### 如果你是项目经理/决策者
- [ ] 阅读 `bloub-integration-assessment.md`
- [ ] 确认技术方案是否可行
- [ ] 与团队讨论时间和资源
- [ ] 做出实施决策

### 如果你是开发者
- [ ] 阅读 `bloub-quick-reference.md`
- [ ] 克隆 bloub 项目，理解源码
- [ ] 阅读 `bloub-floating-bar-integration-plan.md`
- [ ] 创建项目框架
- [ ] 开始 Step 1（bloub/math.go）

### 如果你是 AI Agent
- [ ] 调用 `get_context()` 加载本 ROADMAP
- [ ] 定位目标（例如"实现 bloub/states.go"）
- [ ] 参考方案中的代码示例
- [ ] 逐步实现 + 测试

---

**版本**：v1.0  
**作者**：Claude Opus 5.5  
**创建日期**：2026-11-09  
**项目**：SayRel + Bloub 集成  

---

## 许可与致谢

- **Bloub**：MIT 协议，作者 jeremy-prt
- **本方案**：参考 Bloub 项目，扩展应用于 SayRel
- **SayRel**：原项目许可

致谢：感谢 Bloub 项目的优秀设计和开源贡献。
