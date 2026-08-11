---
name: autogo-work-journal
description: "为 Standard 交付保存可恢复的短 Journal；在每个 Standard Plan 原子 Commit 前、进入 Waiting 前或用户明确 Cancelled 前使用；Fast 默认不调用，除非已升级 Standard、出现跨会话恢复上下文或用户明确要求。"
---
# autogo-work-journal
## 目标
在 Commit 或中断状态生效前，把本次交付的最小恢复上下文追加到 Journal，并保持 Journal 是交付摘要 owner 而不是第二套 Evidence 台账。

## 输入与发现
- Progress 中当前 Objective 和正式 Plan
- 当前 Diff、Review、测试与运行 Evidence
- 关键决定、未验证项、剩余风险和恢复入口
- autogo-session-review 的 `NO_EVOLUTION` 或 `EVO-*` 结果

## 输出与持久制品
- `docs/journal/` 中一条 `delivery`、`handoff` 或 `cancel` 记录
- Objective、Plan、范围与 Diff 摘要、关键决定、实际验证、风险、恢复方式和预期 Commit subject
- `Session Review：NO_EVOLUTION`，或指向 `EVO-*` 的链接
- 已同步且幂等的 Journal `INDEX.md`

## 副作用与 Human Gate
只修改 Journal 与对应 Index；不创建 Commit、不改写 Review/Operation 原始 Evidence，也不决定 Objective 或 Plan 状态。

## 执行步骤
1. 从 Progress 锁定当前 Objective 和 Plan，确认记录类型为 `delivery`、`handoff` 或 `cancel`
2. 读取当前 Diff 与事实 owner，只摘要已经发生的范围、决定和验证，不复制日志
3. 写入 `记录类型：<type>`、Objective、Plan、未验证项/风险、恢复方式和预期 Commit subject
4. 写入 autogo-session-review 结果；无可复用 Harness 改进时使用 `Session Review：NO_EVOLUTION`，其他结果链接唯一 `EVO-*`
5. 在 Commit、Waiting 或 Cancelled 状态变更前更新 Journal，并通过 autogo-doc-index 同步 `docs/journal/INDEX.md`
6. 重复执行时更新同一工作单元记录；不重复追加相同 delivery，也不回填 Commit hash 形成第二个 Commit

## 验证与完成
- Journal 只引用当前 Objective/Plan 和真实 Diff/Evidence
- `delivery` 在对应 Standard Commit 前存在，`handoff`/`cancel` 在状态变化前存在
- Session Review 结果为 `NO_EVOLUTION` 或可解析的 `EVO-*` 链接
- 未把 Journal 当作测试、Review、Operation 或 Git 的替代 owner
- Index 与正文一致且重复更新不产生 Diff

## 失败、重试与幂等
缺少当前 Plan、Session Review 结果或可复核 Evidence 时返回对应 owner，不创建猜测记录；Journal 或 Index 无法安全更新时不得继续 Standard Close。
- 重复执行前读取当前文件、Git 和运行状态；不重复创建已存在制品或重复执行已生效副作用。
- 相同失败再次出现时停止机械重试，回到 `autogo-investigate` 或上层设计。
- 状态和文档由 Agent 自动维护，不要求用户执行 Harness CRUD 命令。
