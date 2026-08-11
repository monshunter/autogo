# SPEC-002：Fast 与 Standard Journal 合同

父 Plan：[PLAN-006：统一 Fast 与 Standard 的 Journal 合同](../plans/PLAN-006.md)

## 背景与目标

当前 Harness 把 `autogo-work-journal` 描述为 Standard 专用能力，并允许 Fast 在 Commit 前不写 Journal。这与期望语义不一致。目标是让两种交付路由都通过同一个 Skill 保存短恢复摘要，同时不把 Standard 的 Objective、Plan、Review、Session Review 或 delivery trace 引入 Fast。

## 范围

- Fast 与 Standard 的 `delivery` 都在对应原子 Commit 前写入并同步 Journal Index。
- Journal 显式记录 `路由：Fast | Standard`，并保存真实范围、Diff 摘要、验证、风险、恢复方式和预期 Commit subject。
- Standard 继续引用 Objective、Plan 和 Session Review 结果，并由 strict delivery trace 校验。
- Fast 只引用轻量目标和当前 Evidence，不依赖 Progress、Plan、Review、Session Review 或 strict delivery trace。
- `handoff` 与 `cancel` 继续在相应状态生效前保存恢复上下文。

## 非目标

- 不让 Fast 创建 Objective、正式 Plan、Review、Session Review 或 Standard delivery trace。
- 不改变 Standard 的固定关闭顺序或 `validate_delivery_trace.py` 的 Plan-based 校验范围。
- 不回填或改写已完成 Journal 的历史结论。
- 不修改用户个人全局 Harness，不自动 merge、push 或发布。

## 行为合同

1. `autogo-work-journal` 是 Fast 与 Standard 的 Journal 唯一写 owner；两种路由都在 Commit 前写入 `delivery`，不回填 Commit hash。
2. 每条新 Journal 必须声明 `路由：Fast` 或 `路由：Standard`。公共字段包括记录类型、实际完成、Diff 摘要、实际验证、未验证项/风险、恢复方式和预期 Commit subject。
3. Fast Journal 不要求 Objective、Plan 或 Session Review；缺少这些 Standard 专属字段不得阻止 Fast 收口。Fast 条件失效时先升级 Standard，再按 Standard 合同记录。
4. Standard Journal 必须引用当前 Objective、Plan，并记录 `Session Review：NO_EVOLUTION` 或唯一 `EVO-*`；strict delivery trace 仍只校验 Standard Plan。
5. Journal 与 Index 无法安全更新时，两种路由都不得继续 Commit；Journal 不替代测试、Review、Operation、Progress 或 Git 的事实 owner。

## 失败与兼容边界

- Fast 缺少可复核目标、Diff 或验证事实时不得创建猜测记录，也不得继续 Commit。
- Standard 缺少当前 Plan 或 Session Review 结果时返回对应 owner Reconcile。
- 已完成的旧 Journal 可以没有 `路由` 字段；当前修改只约束新交付，不伪造历史。
- Fast 的 Journal 由根合同直接调用，不经过 `autogo-change-close`，也不运行 Plan-based strict trace。

## 验收标准

- [x] AC-001：根 Fast 路由在对账后、Commit 前调用 `autogo-work-journal`。
- [x] AC-002：Journal Skill 的发现描述、输入、输出、步骤和完成条件同时覆盖 Fast 与 Standard。
- [x] AC-003：Fast Journal 不依赖 Progress、Plan、Review、Session Review 或 strict delivery trace；Standard 现有关闭不变量保持不变。
- [x] AC-004：参考样例、workspace 规则、README 与当前产品 Spec 使用相同边界。
- [x] AC-005：资源测试、严格 Harness 校验和隔离安装验收能机械阻止“Fast 默认不写 Journal”的语义回归。

## 验收证据

| 验收项 | 当前 Evidence |
|---|---|
| AC-001 | 发行 `root-contract.md` 的 Fast 步骤与 graph 都在对账后、Commit 前调用 `autogo-work-journal`；资源语义测试 PASS |
| AC-002～AC-003 | `go test -count=1 ./internal/resources` 与 `make test` PASS；Journal Skill 明确 Fast 输入和 Standard 专属字段，delivery trace audit 只处理 Standard Plan |
| AC-004 | README、当前 `SPEC.md`、docs contract、Journal workspace 与完整参考样例已对账，`git diff --check` PASS |
| AC-005 | `make acceptance` PASS；Codex / Claude Code 均安装 68 个资源、25 个 Skills、5 个 Python scripts，严格 Harness 校验均为 `0 errors, 0 warnings` |

完整门禁 `make format-check`、`make test`、`make race`、`make vet`、`make cross-build`、`make acceptance` 当前均 PASS。
