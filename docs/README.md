# 开发文档

当前产品基准为 Typeless 2.10.0；首页布局、实时字幕、服务商功能和本地词典学习为用户保留的扩展。当前行为与差异统一从逐模块复核进入，实机结果单独查询。

## 当前基准与开发

- [Typeless 逐模块复核](typeless-parity-review.md)：产品范围、用户例外、源码证据、已实现行为及能力边界。
- [项目目录说明](project-structure.md)：源码分工、原生桥接、素材来源、构建和生成文件约定。
- [检查脚本说明](../scripts/README.md)：自动检查、原生探针和模型联调命令。
- [原生验收记录](native-acceptance.md)：实际设备、独立原生探针和用户确认的验收范围。

主要功能已接入；跨应用插入、有效语音翻译、设备切换、长录音、全屏与多屏等场景仍按原生验收记录继续确认。[自动更新与发布](updates.md) 已配置 GitHub 发布源，正式公证和线上升级待验证。静态源码核对、模拟协议和 UI 截图不能替代实机验收。

## 功能说明与源码依据

这些文档保留模块特有的行为、数据口径、源码来源和验证方法；实现完成后仍作为维护资料。较早的阶段描述与当前基准冲突时，以逐模块复核及用户后续决定为准。

- [Typeless UI 对齐](typeless-ui-alignment.md)：控件、悬浮条、答案卡和界面修正记录。
- [引导与互动练习](m6-onboarding.md)
- [Ask anything 选文处理](ask-anything-alignment.md)
- [网页动作与联网回答](web-actions.md)
- [首页统计](home-statistics.md)
- [词典学习入口与历史](dictionary-learning.md)
- [LiquidType 0.2.0 学习适配](liquidtype-learning-implementation.md)：替换旧规则和候选模式，独立提词、自动入库、撤销拒绝及适配边界。
- [LiquidType 0.2.0 清理前审计](liquidtype-learning-parity-audit.md)：替换前的偏差证据，最终状态以替换记录为准。
- [学到的词如何用于识别](hotword-application-evaluation.md)：权重、预算、润写参考与 LiquidType 的取舍评估。
- [本地凭据存储](credentials.md)

历史列表、音频导出、音频重试和保留清理已统一记录在[逐模块复核](typeless-parity-review.md)中；当前没有额外的列表内播放器或重新润写入口。

## 待讨论的自动学习研究

下列文档保留各阶段的研究与未采纳建议。2026-11-10 用户已选择 LiquidType 0.2.0 路线，已实施部分以[学习适配](liquidtype-learning-implementation.md)为准；其余研究不代表排期，也不授权增加手动风格、润写等级、自定义 prompt 或规则管理功能。

- [当前策略与参考产品核查](reference-auto-learning-research.md)：先了解当前实现、限制及 Typeless 等产品的证据边界。
- [自动词典学习技术方案](auto-dictionary-solution-research.md)：Typeless 官方描述、中文提取与语义审查建议，含用户此前讨论原文。
- [同类产品实现调研](auto-added-products-implementation-research.md)：VoiceInk、TypeWhisper、SaidDone 等产品的固定源码与文档依据。
- [中文词典学习项目设计](chinese-dictionary-project-design.md)：结合当前 Go/Swift 链路的适配建议与待决定事项。
- [Digo、LiquidType、Offhand 学习比较](digo-liquidtype-offhand-learning-comparison.md)：2026-11-10 本地新增资料复核、当前中文漏学实跑与下一轮建议。
- [Digo 更正学习](digo-auto-learning-source-review.md)：历史显式纠正、替换规则持久化及后处理边界。
- [LiquidType 0.3.5 本地资料复核](liquidtype-local-auto-learning-source-review.md)：新版云端学习协议、客户端来源校验、撤销拒绝及 ASR 传词，与旧公开源码分开记录。
- [Offhand 本地编辑学习](offhand-auto-learning-source-review.md)：中文分词与拼音筛选、词典/误听分离、隔离样本与编译层证据边界。
- [Talk 自动热词学习](talk-auto-learning-source-review.md)：中文语义提取、编辑捕获、保存、应用和测试边界；已包含交叉核对结论。
- [LiquidType 编辑学习与中文边界](liquidtype-auto-learning-source-review.md)
- [LiquidType Jev 快速通道](liquidtype-jev-source-review.md)
- [F09 表达偏好学习调研](f09-preference-learning-research.md)
- [F09 四款产品源码对照](f09-four-app-source-research.md)
- [F09 暂存方案 v1.1](f09-implementation-spec.md)：已吸收早期提案与实施前核对，不代表当前接口或已批准方案。

## 其他技术研究

- [闪电说网页搜索实现](shandianshuo-web-search.md)：独立工具调用、搜索协议和正文处理研究，供后续技术比较。

2026-11-10 文档清理：删除被当前逐模块复核替代的早期开发计划、功能清单与历史播放器记录；删除已收敛的 F09 早期提案、实施前核对，以及重复的 Talk 交叉核对。保留有独立来源、维护价值或尚未决定的研究，旧版本可从 Git 历史查询。
