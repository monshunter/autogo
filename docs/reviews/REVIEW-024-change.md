# REVIEW-024：Spec 与 Design 生命周期 Harness Change Review

## 审查对象

- Objective：`OBJ-009`
- 父 Plan：[PLAN-009](../plans/PLAN-009.md)
- Plan Review：[REVIEW-023](REVIEW-023-plan.md)
- 行为规格：[Spec 与 Design 生命周期 workflow](../../workflows/spec-design-lifecycle.md)
- revision：当前未提交 Diff

## 审查范围

审查发行根合同、相关 Skills、关闭脚本、参考与 workspace 资源、产品合同和测试是否完整实现长期 Spec/Design owner 生命周期，并对账 Plan Review 的四态矩阵、实际 Diff、兼容边界和双 Agent 安装结果。

## 结论

PASS

## Spec/Design decision matrix 对账

| Type | Boundary ID | Decision | Target | 对账结果 |
|---|---|---|---|---|
| Spec | `spec-design-lifecycle` | `UPDATE` | [workflows/spec-design-lifecycle.md](../../workflows/spec-design-lifecycle.md) | 基线已存在，当前 Diff 完成稳定身份收编，仍是生命周期行为规格唯一 owner |
| Spec | `standard-delivery-trace` | `UPDATE` | [docs/specs/SPEC-001.md](../specs/SPEC-001.md) | 基线已存在，当前 Diff 将关闭合同更新为四态矩阵、Git Diff、身份、唯一性和替代链校验 |
| Spec | `autogo-harness-product` | `UPDATE` | [SPEC.md](../../SPEC.md) | 基线已存在，当前 Diff 同步发行产品合同与 AC，没有创建平行产品 Spec |
| Design | — | `NOT_NEEDED` | — | 当前 Diff 未新增或修改项目正式 Design；资源脚本仍位于既有 Skill owner，组件职责和分发架构未变化 |

## 发现

- 根合同、Intake、Plan Review、Spec Write/Review、Solution Design/Review、Change Review、Change Close 与 Continue 使用相同四态和长期 owner 语义；Plan 不再成为长期 Spec/Design owner。
- docs managed block、Spec/Design/Review/Scenario 参考样例及 Specs/Architecture/Reviews workspace 规则均声明稳定身份、触碰即迁移和 superseded 边界，没有批量改写历史项目文档。
- `validate_delivery_trace.py` 从旧单一 Spec 父 Plan 检查升级为矩阵解析、Target 路径约束、Git HEAD 基线、staged/unstaged/untracked Diff、身份字段、同类型 active 唯一性和同 Diff 替代关系校验；Scenario、Journal、Session Review 和 Index 旧门禁继续保留。
- fixtures 覆盖四态正反例、多 Spec 边界、错误 Target/Boundary/Diff、重复 active owner、无身份旧文档收编、合法与非法 superseded、历史 audit，以及原有 Scenario/Journal/Session Review 缺失路径。
- `harness/pack.json` 的资源路径没有变化，当前实现也没有资源正文 digest 合同，因此无需修改 catalog；安装仍为 68 个资源、25 个 Skills、5 个 Python scripts。
- Diff 未修改仓库根 `AGENTS.md`、用户个人全局 Harness、安装路径、Manifest schema 或 Agent 支持范围，也未执行 merge、rebase、push 或 PR。

## 验证

- `go test -count=1 ./internal/resources`：PASS。
- `make format-check`：PASS。
- `make test`：PASS。
- `make vet`：PASS。
- `make race`：PASS；首次与 acceptance 并行时因后者清理 `temp/claude-project` 发生目录扫描干扰，串行重跑通过。
- `make cross-build`：PASS，linux/darwin × amd64/arm64。
- `make acceptance`：PASS；Codex / Claude Code 隔离安装与共存更新通过，两侧 `Harness validation: 0 errors, 0 warnings`。
- `git diff --check`：PASS。

## 剩余关闭动作

执行 Session Review；若为 `NO_EVOLUTION`，写入本次 delivery Journal 并同步 Index，再运行 `PLAN-009` strict delivery trace。strict 为零错误后才能完成 AC-007、Plan、Progress 与 Commit。
