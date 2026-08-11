# 2026-08-12 交付日志：统一 Fast 与 Standard 的 Journal 合同

记录类型：delivery

路由：Standard

Objective：`OBJ-006`

Plan：[PLAN-006](../plans/PLAN-006.md)

Session Review：NO_EVOLUTION

## 范围与 Diff 摘要

- 将 `autogo-work-journal` 从 Standard 专用能力修正为 Fast / Standard 共用的 Commit 前收口能力。
- Fast 根路由在验证和对账后直接调用 Journal，再执行原子 Commit；Fast 仍不创建 Objective、Plan、Review、Session Review，也不进入 Standard delivery trace。
- Standard 保持 Change Review → Session Review → Journal → strict trace → Close 的既有顺序。
- 同步更新当前产品合同、发行根合同、相关 Skills、Journal workspace、完整参考样例、结构校验、资源测试和隔离安装验收。

## 关键决定

- 新 Journal 显式声明 `路由：Fast | Standard`；公共字段保存真实完成、Diff、验证、风险、恢复方式和预期 Commit subject。
- Fast Journal 不要求 Objective、Plan 或 Session Review；Standard Journal 继续引用这些专属制品。
- `validate_delivery_trace.py` 继续只校验 Standard Plan，不为 Fast 新建第二套 trace。
- 已完成旧 Journal 不回填 `路由` 字段；`SPEC-001` 只标记 Fast 边界由 `SPEC-002` 取代，不改写历史交付结论。

## 实际验证

- `make format-check`、`make test`、`make race`、`make vet`、`make cross-build`：PASS。
- `make acceptance`：PASS；Codex / Claude Code 均安装 68 个资源、25 个 Skills、5 个 Python scripts。
- 隔离安装后的 Codex / Claude Code 严格 Harness 校验均为 `0 errors, 0 warnings`。
- 资源测试验证 Fast Journal graph、Fast 专属边界和旧 `Fast 默认不调用` 文案不存在。
- `git diff --check`：PASS。

## 未验证项与边界

- 未修改用户个人全局 Harness，未执行 merge、rebase、push 或 PR。
- 未回填历史 Journal 的 `路由` 字段；旧记录由当前 Spec 的兼容条款保留。
- 当前仍需完成 `PLAN-006` strict trace、Progress 与 Git 提交前最终对账。

## 恢复方式

- Commit 前从当前分支、`PROGRESS.md`、[PLAN-006](../plans/PLAN-006.md)、[SPEC-002](../specs/SPEC-002.md)、[REVIEW-017](../reviews/REVIEW-017-change.md) 和本 Journal 恢复。
- Commit 后如需撤销，创建新的反向 Commit 还原本次单一工程意图，不改写共享历史。

## 预期 Commit subject

`fix(harness): apply journal to Fast and Standard`
