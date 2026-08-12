# PLAN-008：定义 Spec 与 Design 生命周期 workflow

## 目标与范围

根据已完成的 `loop-me` grilling 共识，定义 Spec 与 Design 的长期边界 owner、独立四态决策、候选发现、渐进迁移、Change Review 与 strict close 合同，并把该子循环接入现有项目变更交付 workflow。

范围只包含 `workflows/` 中的行为规格、`NOTES.md` 术语和本次 Standard 交付制品；不修改 Harness Skills、validator、产品 `SPEC.md`、发行资源或用户个人全局 Harness，也不执行 merge、rebase、push 或 PR。

## Phase 1：建立长期制品身份合同

- [x] 1.1 定义稳定 Boundary、四态决策和新建门槛
- [x] 1.2 定义候选发现、多目标矩阵与渐进迁移

## Phase 2：接入项目变更交付循环

- [x] 2.1 定义 Plan Review、执行、Change Review 与 strict close 的职责和顺序
- [x] 2.2 更新主 workflow 路由引用与共享术语

## Phase 3：审查与收口

- [x] 3.1 审查 workflow 是否覆盖全部已确认决策且不扩张 Harness 实施范围
- [x] 3.2 完成 Change Review、Session Review、Journal、Progress 与 Git 提交前对账
