# PLAN-005：建立可验证的 Standard 交付闭环

## 目标与范围

根据已批准的 Askme `EVO-001` 真实交付复盘，使渐进式契约、可复用 Scenario、Session Review 与 Journal 成为 AutoGo Harness 的明确 owner 和 Standard Commit 前关闭不变量，并用确定性 trace 校验区分新活动 Plan 的 strict 失败与历史已完成 Plan 的 audit warning。

范围包括共同根合同、相关 Skills、Skill 内包校验脚本、参考示例、资源目录、产品文档、测试与隔离安装验收；不回填或改写 Askme 历史制品，不修改用户个人全局 Harness，不新增 Git hook、外部服务或第二套状态台账，也不执行用户个人安装、merge、rebase、push 或 PR。

## Phase 1：建立交付追踪契约

关联：[SPEC-001：Standard 交付追踪与关闭合同](../specs/SPEC-001.md) / AC-001 至 AC-007

- [x] 1.1 建立渐进式 Spec、Scenario、Session Review 与 Journal 的唯一 owner 和关闭不变量
- [x] 1.2 建立区分活动交付与历史制品的确定性 trace 校验

## Phase 2：收敛 Harness 主循环

- [x] 2.1 使相关 Skills 服从 Contract decision、Scenario 和 Commit 前复盘规则
- [x] 2.2 增加独立 Journal 能力并精简 Close 的写入职责
- [x] 2.3 更新根 Standard graph 与文档边界，使关闭顺序和失败回流一致

## Phase 3：建立回归门禁

- [x] 3.1 更新 Harness 校验、资源测试和安装验收以覆盖新增不变量
- [x] 3.2 回放正反例、历史 audit 与新活动 Plan strict 场景

## Phase 4：验证与收口

- [x] 4.1 运行定向验证并 Reconcile 发现的不一致
- [x] 4.2 运行完整独立门禁并完成 Change Review
- [x] 4.3 完成 Session Review、Journal、Progress 与 Git 提交前对账
