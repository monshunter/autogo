# REVIEW-027：行为不变部署 Fast 路由 Spec Review

## 审查对象

- Objective：`OBJ-010`
- 父 Plan：[PLAN-010](../plans/PLAN-010.md)
- Plan Review：[REVIEW-025](REVIEW-025-plan.md) / [REVIEW-026](REVIEW-026-plan-revision.md)
- Spec Target：[项目变更交付 workflow](../../workflows/project-change-delivery.md) / [AutoGo 产品合同](../../SPEC.md)
- revision：当前工作树实现版本

## 审查范围

审查行为不变部署的 Fast 定义、独立升级边界、工作恢复语义、Human Gate、完成条件和机械验收是否一致、完整、可测试，并确认两个 `UPDATE` Target 仍是唯一正确 owner。

## 结论

PASS

## 发现

- `project-change-delivery` 已补充稳定 `Boundary ID`、owner 和 active 状态；`SPEC.md` 的 `autogo-harness-product` 继续拥有发行 Harness 产品边界，没有创建平行 Spec。
- “行为不变部署”必须同时满足明确、局部、可逆、可验；部署类型、目标环境和受控运行状态不再是 Standard 信号，产品契约、持久数据语义、跨边界拓扑、外部依赖、安全、破坏性和不可逆变化仍会独立失败关闭。
- 生产环境不再因名称自动进入 Standard，但未获授权的生产动作仍受 Human Gate；这保持了路由与授权的正交关系。
- Work Continue 明确区分 Fast 轻量恢复和 Standard 持久恢复，历史 Objective、Plan 或部署记录不能决定新请求路由。
- `AC-PCD-001` 至 `AC-PCD-011` 与 `AC-HAR-001` 至 `AC-HAR-013` 使用稳定 ID；新增部署验收可由根合同 marker、三个 Skill consumer、资源测试和双 Agent 隔离安装独立验证。
- 规范没有要求真实部署作为本次验收；本次只修订 AutoGo 路由合同和发行资源，实际生产或测试环境部署属于后续使用方行为。

## 下一路由

进入最终 Change Review；若实现仍把 Fast 绑定到 Progress/Plan，或安装投影缺少行为不变部署 marker，则返回对应 Skill 或机械校验 owner Reconcile。
