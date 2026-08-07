# Plans 工作区

## 目的

保存管理一个或多个子 Spec 的父 Plan、依赖、实施 Checklist、验证与回滚安排。

## 制品与命名

- 正式制品使用 `PLAN-<编号>.md`，并通过 `managed_specs` 声明受管子 Spec。
- Checklist 必须追溯到 Child Spec / Acceptance ID；没有 Evidence 前不得勾选。

## 生命周期与归档

使用 `draft → review → approved/active → closed/archive`，状态与根 `PROGRESS.md` 保持一致。

## 负责的 Skills

`autogo-plan-write`、`autogo-plan-review`、`autogo-change-close`。

## INDEX 维护

Agent 在 Plan 状态或受管 Spec 集合变化后同步维护 `INDEX.md`。
