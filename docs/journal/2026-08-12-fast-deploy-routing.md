# 2026-08-12 交付日志：修正行为不变部署的 Fast 路由

记录类型：delivery

路由：Standard

Objective：`OBJ-010`

Plan：[PLAN-010](../plans/PLAN-010.md)

Session Review：NO_EVOLUTION

## 范围与 Diff 摘要

- 将行为不变部署明确为 Fast 工作：部署类型、目标环境和受控运行状态变化不再自动触发 Standard。
- 更新项目变更交付规格、AutoGo 产品合同、仓库根合同、发行根合同和用户 README。
- 使 Work Continue、Env Manage 和 Deploy 同时接受 Fast 轻量目标与 Standard 持久状态，历史 Plan 不再决定新部署请求的路由。
- 增加严格 Harness marker、资源回归和 Codex / Claude Code 隔离安装断言。

## 关键决定

- 路由依据是产品行为和独立风险，不是“部署”“生产”或“环境变化”等操作标签。
- 不改变产品定义行为且明确、局部、可逆、可验的部署一律 Fast；生产环境只影响授权、预检、验证和 Human Gate，不自动改变路由。
- 产品契约、持久数据语义、跨边界拓扑、外部依赖、Secret、权限、破坏性、不可逆和公开影响仍按自身风险进入 Standard 或 Human Gate。
- 部署成功继续以实际版本、健康、指标、日志、核心场景和恢复能力判断，不以部署命令退出码代替。

## 实际验证

- `go test -count=1 ./internal/resources`：PASS。
- `make format-check test vet race cross-build acceptance`：PASS。
- Codex / Claude Code 隔离安装各生成 68 个资源；严格 Harness 校验均为 `0 errors, 0 warnings`。
- `git diff --check`：PASS。

## 未验证项与边界

- 本次没有执行真实部署；验证对象是 AutoGo 路由合同、发行资源和安装投影。
- 未修改或安装用户个人全局 Harness，未执行 merge、rebase、push 或 PR。
- 当前仍需完成 `PLAN-010` strict trace、Progress 与 Git 提交前最终对账。

## 恢复方式

- Commit 前从当前分支、`PROGRESS.md`、[PLAN-010](../plans/PLAN-010.md)、[REVIEW-028](../reviews/REVIEW-028-change.md) 和本 Journal 恢复。
- Commit 后如需撤销，创建新的反向 Commit 还原本次单一工程意图，不改写共享历史。

## 预期 Commit subject

`fix(harness): route behavior-neutral deploys through Fast`
