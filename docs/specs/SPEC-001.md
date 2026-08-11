# SPEC-001：Standard 交付追踪与关闭合同

父 Plan：[PLAN-005：建立可验证的 Standard 交付闭环](../plans/PLAN-005.md)

状态：Fast Journal 边界已由 [SPEC-002](SPEC-002.md) 取代；本文定义的 Standard delivery trace 合同继续有效。

## 背景与目标

Askme 的真实全量交付证明，Standard 可以完成实现、运行与多轮 Review，却仍遗漏 Plan-owned capability Spec、Scenario、Session Review 和 Journal。目标是让这些知识 owner 进入 Commit 前主干，并由只读 trace 校验阻止新的活动 Plan 静默缺失，同时不伪造历史制品。

## 范围

- Plan Review 对当前语义变化记录 `CREATE | REUSE | NOT_NEEDED`。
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

1. `CREATE` 用于新增用户行为、公共契约、持久数据、权限、失败恢复或兼容语义，并链接当前 Plan 唯一拥有的 Spec；`REUSE` 只能复用当前 Plan-owned Spec；`NOT_NEEDED` 必须给出具体理由。
2. 其他 Plan 可以引用某个 Spec 作为上层依赖，但不能把父 Plan 不匹配的 Spec 声明为自己的关联 Spec。
3. Scenario 定义可重复的前置状态、用户步骤、UI/API/后台预期、清理恢复与自动化入口；Operation/Review 只证明当前 revision 的执行结果，不能替代 Scenario。
4. Session Review 固定输出 `NO_EVOLUTION | OBSERVATION | CANDIDATE | PROPOSAL`。产品、测试或恢复缺陷返回 Reconcile；只有后三态创建或更新 `EVO-*`。
5. `autogo-work-journal` 是 Journal 唯一写 owner。`delivery` 在 Standard Commit 前写入，`handoff`/`cancel` 在 Waiting/Cancelled 前写入；Journal 不回填 Commit hash。
6. `validate_delivery_trace.py --mode strict --plan <PLAN_PATH>` 对当前关闭 Plan fail closed；`--mode audit` 只以 warning 报告历史差距并返回成功。

## 失败与兼容边界

- 缺少 Contract decision、Spec owner、`SCN-*`、delivery Journal、Session Review 结果或 Index 链接时，strict 返回非零并定位真实 owner。
- 历史已完成 Plan 的相同缺口只产生 warning；不得为了消除 warning 改写历史。
- Python 不可用时 Agent 执行等价只读检查并说明证据边界，不能把未检查状态报告为 PASS。
- Session Review 发现交付缺陷时不得继续 Journal 或 Commit；普通失败进入 Reconcile，不自动回滚。

## 验收标准

- [x] AC-001：Plan Review 能记录三态 Contract decision，并拒绝父 Plan 不匹配的关联 Spec。
- [x] AC-002：真实 E2E 的 Skill、Review、参考 Scenario 和根合同都要求运行前 `SCN-*` 链接。
- [x] AC-003：Session Review、Journal、trace 与 Commit 的 owner 和顺序在根 graph 与 Skills 中一致。
- [x] AC-004：strict 正反例覆盖缺少 capability Spec、Spec owner 冲突、缺少 Scenario、Journal 和 Session Review。
- [x] AC-005：Askme 历史 audit 返回成功，并报告 `PLAN-001` 至 `PLAN-006` 的已知缺口而不修改历史。
- [x] AC-006：隔离安装产物包含 25 个 Skills、5 个内包脚本，Codex/Claude 严格 Harness 校验均无错误或 warning。
- [x] AC-007：当前 `PLAN-005` 完成 Session Review 与 delivery Journal 后，strict trace 收敛为零错误。

## 验收证据

| 验收项 | 当前 Evidence |
|---|---|
| AC-001～AC-004 | `go test -count=1 ./internal/resources` PASS，包含 strict 正反例 fixtures 与资源语义断言 |
| AC-005 | 对 `temp/askme` 运行 audit：`0 errors`，当前 7 个历史 Plan 共 30 warnings；其中 Spec owner 冲突 5、Contract decision 7、Journal 7、Scenario 11 |
| AC-006 | `make acceptance` PASS；两种 Agent 安装均为 68 资源、25 Skills、5 Python scripts，严格校验 `0 errors, 0 warnings` |
| AC-007 | 当前 `PLAN-005` strict trace：`0 errors, 0 warnings, 1 plans` |
