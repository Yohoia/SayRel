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
