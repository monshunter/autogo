# Journal 工作区

## 目的

保存交付过程、关键决策、验证结果、未完成项和可恢复上下文。

## 制品与命名

- Journal 默认按日期或稳定工作单元命名，声明 `路由：Fast | Standard`，并只引用该路由实际存在的 Objective、Plan、Spec 或 Bug；不回填 Commit hash。
- 记录类型只使用 `delivery`、`handoff` 或 `cancel`。每个 Fast / Standard Commit 前必须有当前工作单元的 `delivery`，Waiting / Cancelled 前分别写 `handoff` / `cancel`。
- Fast `delivery` 不要求 Objective、Plan 或 Session Review；Standard `delivery` 保存 `Session Review：NO_EVOLUTION`，或链接唯一 `EVO-*`。
- 只记录可复核事实，不复制大段日志或伪造未运行的验证。

## 生命周期与归档

Journal 为追加式历史记录；更正时保留原结论及修订原因。

## 负责的 Skills

`autogo-work-journal` 是唯一写 owner；`autogo-change-close` 只读校验，`autogo-work-continue` 读取恢复上下文。

## INDEX 维护

Agent 在新增或更正 Journal 后同步维护 `INDEX.md`。
