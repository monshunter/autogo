# 2026-08-12 交付日志：Spec 与 Design 生命周期 workflow

记录类型：delivery

路由：Standard

Objective：`OBJ-008`

Plan：[PLAN-008](../plans/PLAN-008.md)

Session Review：NO_EVOLUTION

## 范围与 Diff 摘要

- 通过 `loop-me` grilling 逐项确认 Spec/Design 的长期 owner、四态决策、新建门槛、稳定身份、多目标矩阵、迁移、Review、strict close 与 Human Gate 边界。
- 新建 `workflows/spec-design-lifecycle.md` 作为上述子循环的唯一行为规格源。
- 在 `workflows/project-change-delivery.md` 最小接入 Intake、Plan Review、执行、Change Review、strict close 与完成验收路由。
- 更新 `NOTES.md` 的 `Boundary ID`、`Owner boundary`、四态决策和触碰即迁移术语。

## 关键决定

- Spec/Design 是长期边界 owner；Plan 只拥有本次决策与变更，不再独占长期文档。
- Spec 与 Design 正交使用 `CREATE | UPDATE | REFERENCE | NOT_NEEDED`；默认 `UPDATE`，`CREATE` 必须证明独立边界。
- 每个 active 制品声明稳定 `Boundary ID`、`Owner boundary` 和 `Status`；同类型每个 ID 只能有一个 active owner。
- Plan Review 使用多目标决策矩阵，Change Review 判断语义，strict close 对身份、Git 基线、Diff、唯一性和替代关系 fail closed。
- 无身份旧文档首次收编必须使用 `UPDATE`；整体替代记录新边界 `CREATE` 和旧边界 `UPDATE`。
- 默认自主执行，只有无法通过调查消除且会改变产品或架构语义的 owner 冲突才进入 push-right Human Gate。

## 实际验证

- 关键合同 marker 检查：PASS。
- workflow 相对链接与目标文件存在性检查：PASS。
- 授权范围文件检查：PASS；未修改 Harness、validator、产品 `SPEC.md`、根 `AGENTS.md` 或实现代码。
- strict delivery trace：PASS，`0 errors / 0 warnings / 1 plans`。
- `git diff --check`：PASS。

## 未验证项与边界

- 当前 Harness 仍使用 Plan-owned Spec 与缺少 Design 四态门禁的旧实现；本次没有把 workflow 规格冒充为运行修复。
- 未修改用户个人全局 Harness，未执行安装、部署、merge、rebase、push 或 PR。
- 后续实现需要新的授权变更，并按 workflow 第 15 节完成资源、测试和双 Agent 安装验证。

## Session Review

- `loop-me` 按一次一个问题推进，用户逐项确认全部语义决策，没有由 Agent 替用户决定 owner 边界。
- 落盘前发现“旧文档首次 REFERENCE 需要加身份字段”与“REFERENCE 不修改目标”冲突；暂停写正文并追加一问，最终统一为首次收编必须 `UPDATE`。
- 该冲突已在当前 workflow 内闭合，没有产生新的 Harness 演进问题或范围外修复需求。
- 结果：`NO_EVOLUTION`。

## 恢复方式

若提交前检查失败，从 [REVIEW-022](../reviews/REVIEW-022-change.md) 对账 grilling 共识与 workflow；只修复规格、链接或本次 Standard 制品，不提前实施 Harness。

## 预期 Commit subject

`docs(workflow): define spec and design lifecycle`
