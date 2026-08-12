# REVIEW-028：行为不变部署 Fast 路由 Change Review

## 审查对象

- Objective：`OBJ-010`
- 父 Plan：[PLAN-010](../plans/PLAN-010.md)
- Plan Review：[REVIEW-025](REVIEW-025-plan.md) / [REVIEW-026](REVIEW-026-plan-revision.md)
- Spec Review：[REVIEW-027](REVIEW-027-spec.md)
- revision：`fix/fast-local-redeploy` 当前完整 Diff

## 审查范围

审查项目变更交付规格、产品合同、仓库与发行根合同、Work Continue / Env Manage / Deploy 三个 consumer、严格校验器、资源测试、安装验收和交付制品是否共同满足行为不变部署的 Fast 路由，并确认独立高风险边界没有被误放宽。

## 结论

PASS

## Spec/Design 对账

| Type | Boundary ID | Decision | Target | Diff 结论 |
|---|---|---|---|---|
| Spec | `project-change-delivery` | `UPDATE` | [workflows/project-change-delivery.md](../../workflows/project-change-delivery.md) | 已补充稳定身份、行为不变部署准入、独立风险、恢复 consumer、完成条件和 `AC-PCD-011` |
| Spec | `autogo-harness-product` | `UPDATE` | [SPEC.md](../../SPEC.md) | 已同步产品行为并新增 `AC-HAR-013`，发行根合同、Skills 和机械门禁与其一致 |
| Design | — | `NOT_NEEDED` | — | Diff 未改变 CLI、资源 catalog、安装事务、组件职责、依赖方向或状态模型 |

## 发现

- 无阻断发现。
- 根合同不再把“依赖、运行环境或生产状态发生任何变化”作为局部性否决项；已授权目标环境内的受控运行状态更新明确不构成范围扩大。
- Fast 合同和 graph 都显式包含行为不变部署；Work Continue 不读取历史 Standard 制品决定新请求路由，Env Manage 与 Deploy 均接受 Fast 用户授权和轻量目标。
- Deploy 仍要求预检、版本/配置确认、健康、指标、日志、核心场景和恢复；没有把 Compose/Helm 命令退出码升级为部署成功。
- 未获授权的生产动作，以及产品契约、持久数据语义、跨边界拓扑、外部依赖、Secret、权限、破坏性、不可逆和公开影响仍按独立风险进入 Standard 或 Human Gate。
- 回归同时检查正向 Fast marker、旧局部性文本不得回归、三个 Skill consumer 输入分流，并在 Codex / Claude Code 安装产物上验证共同语义。
- Diff 只服务当前 Objective；未修改用户个人全局 Harness，未执行真实部署、merge、rebase、push 或 PR。

## 当前 Evidence

- `go test -count=1 ./internal/resources`：PASS。
- `make format-check test vet race cross-build acceptance`：PASS。
- Codex / Claude Code 隔离安装：各 68 个资源；严格 Harness 校验均为 `0 errors, 0 warnings`。
- `git diff --check`：PASS。

## 下一路由

执行 autogo-session-review；若没有新的未解决 Harness 缺陷，写入 Standard delivery Journal，运行 strict delivery trace 后关闭 `PLAN-010` 并创建原子 Commit。
