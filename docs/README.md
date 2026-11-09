# 开发文档

## 进度与目录

- [Typeless 逐模块复核](typeless-parity-review.md)：当前基准、用户保留例外、源码证据、修正及验证边界。
- [早期功能对照清单](functional-parity-audit.md)：保留历史修复背景，当前实施以逐模块复核为准。
- [开发计划](development-plan.md)：技术选型、里程碑与开发约定。
- [项目目录说明](project-structure.md)：源码分工、素材来源、缓存和构建产物。
- [检查脚本说明](../scripts/README.md)：自动检查、实机回归和模型联调命令。

## 功能实现

- [Typeless UI 对齐](typeless-ui-alignment.md)
- [引导与互动练习](m6-onboarding.md)
- [Ask anything](ask-anything-alignment.md)
- [网页动作与联网回答](web-actions.md)
- [历史音频早期实现记录](history-audio.md)：当前只保留原版下载和音频重试入口，已移除额外的列表内播放器。
- [首页统计](home-statistics.md)
- [本地词典学习与候选确认](dictionary-learning.md)：用户授权扩展，已重新接入；当前策略保留，后续优化待用户明确方案。

## 暂存研究

以下资料保留研究背景，当前不按其新增学习策略或手动写作偏好。实时字幕和服务商功能属于用户明确保留的扩展。

- [当前自动学习策略与参考产品核查](reference-auto-learning-research.md)：本地词汇学习规则、限制，以及 Typeless、Wispr Flow、闪电说和 OpenTypeless 的源码证据。
- [自动词典学习技术方案](auto-dictionary-solution-research.md)：Typeless 官方描述与客户端证据、中文候选提取、语义审查、用户确认及后续识别验证建议；仅为调研，尚未实施。
- [同类产品自动词典学习实现调研](auto-added-products-implementation-research.md)：VoiceInk、TypeWhisper、SaidDone 等产品的官方文档、固定提交源码与证据边界；外部机制仅供讨论，不能直接作为项目修改依据。
- [中文自动词典学习项目设计](chinese-dictionary-project-design.md)：结合当前 Go/Swift、学习 Manager、服务商和词典 UI 的适配建议；讨论稿，未实施。
- [Talk 自动热词学习源码深读](talk-auto-learning-source-review.md)：固定提交核查中文 LLM 提取、编辑捕获、直接入库及后续应用，说明 SayRel 可借鉴部分与可靠性缺口；附[独立交叉核对](talk-auto-learning-crosscheck.md)，仅研究。
- [LiquidType 编辑学习与中文边界](liquidtype-auto-learning-source-review.md)：核查锚点/光标追踪、目标词与字符差异校验、撤销抑制，实跑纯函数检查未合并中文补词 PR；另附 [Jev 快速通道专项](liquidtype-jev-source-review.md)。仅研究，未接入产品。
- [F09 表达偏好学习调研](f09-preference-learning-research.md)
- [F09 四款产品源码对照](f09-four-app-source-research.md)
- [F09 方案](f09-implementation-spec.md)
- [F09 核对记录](f09-implementation-readiness.md)
- [F09 早期提案](f09-personalization-plan.md)

2026-11-07 用户决定先保存当前代码，自动学习的后续完善待找到合适方案后再推进。F09 文档统一作为暂存研究，不代表当前开发排期或已实现功能。

## 数据与验收

- [本地凭据存储](credentials.md)
- [原生验收记录](native-acceptance.md)

当前差异以逐模块复核为入口；是否通过实机测试，以原生验收记录为准。
