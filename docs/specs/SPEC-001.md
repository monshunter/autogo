# SPEC-001：Standard 交付追踪与关闭合同

Boundary ID：`standard-delivery-trace`

Owner boundary：Standard Plan 在 Commit 前的制品追踪与机械关闭合同

Status：active

Created by Plan：[PLAN-005：建立可验证的 Standard 交付闭环](../plans/PLAN-005.md)

状态：Fast Journal 边界已由 [SPEC-002](SPEC-002.md) 取代；本文定义的 Standard delivery trace 合同继续有效。

## 背景与目标

Askme 的真实全量交付证明，Standard 可以完成实现、运行与多轮 Review，却仍遗漏长期 Spec/Design owner、Scenario、Session Review 和 Journal。目标是让这些知识 owner 进入 Commit 前主干，并由只读 trace 校验阻止新的活动 Plan 静默缺失，同时不伪造历史制品。

## 范围

- Plan Review 对每个 Spec/Design 边界记录 `CREATE | UPDATE | REFERENCE | NOT_NEEDED` 决策矩阵。
- 真实浏览器、跨组件 smoke、from-zero/restart 或部署后 E2E 在运行前链接稳定 `SCN-*`。
- 每个 Standard Commit 前完成四态 Session Review 和 delivery Journal。
- Close 在 Commit 前运行 strict delivery trace；历史已完成 Plan 使用 audit warning。
- Codex 与 Claude Code 获得相同 Skills、脚本、参考样例和根合同。

## 非目标

- 不回填 Askme 已完成 Plan、Spec、Scenario、Journal 或 Evolution。
- 不新增 Git hook、后台调度器、全局 Evidence 台账或第二套 Plan 状态。
- 不改变 Fast 默认无 Objective、Plan、Review 和详细 Journal 的边界。
- 不修改用户个人全局 Harness，不自动 merge、push 或发布。

## 行为合同

1. Spec 与 Design 正交按 `Type | Boundary ID | Decision | Target | Reason` 记录；`UPDATE` 为默认，`CREATE` 必须证明新的独立边界，`REFERENCE` 只引用且不得修改 Target，`NOT_NEEDED` 必须给出具体理由。
2. 每份 active Spec/Design 声明稳定 `Boundary ID`、`Owner boundary` 和 `Status`；Plan 只拥有本次决策与变更，同类型每个 Boundary 最多一个 active owner。
3. Scenario 定义可重复的前置状态、用户步骤、UI/API/后台预期、清理恢复与自动化入口；Operation/Review 只证明当前 revision 的执行结果，不能替代 Scenario。
4. Session Review 固定输出 `NO_EVOLUTION | OBSERVATION | CANDIDATE | PROPOSAL`。产品、测试或恢复缺陷返回 Reconcile；只有后三态创建或更新 `EVO-*`。
5. `autogo-work-journal` 是 Journal 唯一写 owner。`delivery` 在 Standard Commit 前写入，`handoff`/`cancel` 在 Waiting/Cancelled 前写入；Journal 不回填 Commit hash。
6. `validate_delivery_trace.py --mode strict --plan <PLAN_PATH>` 对当前关闭 Plan fail closed；`--mode audit` 只以 warning 报告历史差距并返回成功。

## 失败与兼容边界

- 缺少决策矩阵、Target 身份、可验证 Git 基线、正确 Diff、active 唯一性、`SCN-*`、delivery Journal、Session Review 结果或 Index 链接时，strict 返回非零并定位真实 owner。
- 历史已完成 Plan 的相同缺口只产生 warning；不得为了消除 warning 改写历史。
- Python 不可用时 Agent 执行等价只读检查并说明证据边界，不能把未检查状态报告为 PASS。
- Session Review 发现交付缺陷时不得继续 Journal 或 Commit；普通失败进入 Reconcile，不自动回滚。

## 验收标准

- [x] AC-001：Plan Review 能记录 Spec/Design 四态决策矩阵，并拒绝错误 Target 或重复 active owner。
- [x] AC-002：真实 E2E 的 Skill、Review、参考 Scenario 和根合同都要求运行前 `SCN-*` 链接。
- [x] AC-003：Session Review、Journal、trace 与 Commit 的 owner 和顺序在根 graph 与 Skills 中一致。
- [x] AC-004：strict 正反例覆盖四态、Git Diff、身份、重复 owner、superseded、缺少 Scenario、Journal 和 Session Review。
- [x] AC-005：历史已完成 Plan 的旧合同缺口只产生 audit warning，不修改历史或返回失败。
- [x] AC-006：隔离安装产物包含 25 个 Skills、5 个内包脚本，Codex/Claude 严格 Harness 校验均无错误或 warning。
- [x] AC-007：当前活动 Plan 完成 Session Review 与 delivery Journal 后，strict trace 收敛为零错误。

## 验收证据

| 验收项 | 当前 Evidence |
|---|---|
| AC-001～AC-004 | `go test -count=1 ./internal/resources` PASS；覆盖四态与多边界正例，以及错误 Target、Diff、身份、重复 active owner、旧文档收编、superseded 和既有关闭条件反例 |
| AC-005 | `TestDeliveryTraceAuditKeepsHistoricalGapsAsWarnings` PASS；历史缺口保持 warning，audit 返回成功 |
| AC-006 | `make acceptance` PASS；两种 Agent 安装均为 68 资源、25 Skills、5 Python scripts，严格校验 `0 errors, 0 warnings` |
| AC-007 | 当前 `PLAN-009` strict trace：`0 errors, 0 warnings, 1 plans` |
