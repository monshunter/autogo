# PLAN-006：统一 Fast 与 Standard 的 Journal 合同

## 目标与范围

修正 `autogo-work-journal` 的适用边界，使 Fast 与 Standard 都在 Commit 或中断状态生效前保存最小恢复上下文，同时保持 Fast 不创建 Objective、正式 Plan、Review、Session Review，也不进入 Standard delivery trace。

范围包括当前产品合同、发行根合同、Journal 与相关 Skills、参考样例、workspace 规则、结构校验、资源测试和隔离安装验收；不修改用户个人全局 Harness，不改写已完成 Journal 的历史结论，不扩展 Fast 的其他生命周期制品，也不执行 merge、rebase、push 或 PR。

## Phase 1：建立共用 Journal 合同

关联：[SPEC-002：Fast 与 Standard Journal 合同](../specs/SPEC-002.md) / AC-001 至 AC-005

- [x] 1.1 明确 Fast 与 Standard 的共用字段、路由专属字段和关闭边界
- [x] 1.2 使产品合同、根路由和相关 Skills 使用同一语义

## Phase 2：更新发行资源与回归门禁

- [x] 2.1 更新 Journal 参考样例、workspace 规则与文档说明
- [x] 2.2 更新结构校验、资源测试和隔离安装验收

## Phase 3：验证与收口

- [x] 3.1 运行定向与完整门禁并 Reconcile 不一致
- [x] 3.2 完成 Change Review、Session Review、Journal、Progress 与 Git 提交前对账
