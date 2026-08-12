# Architecture 工作区

## 目的

保存满足 Spec 的系统方案、组件边界、契约、状态、失败恢复与迁移设计。

## 制品与命名

- 设计文档使用 `DESIGN-<编号>.md` 或稳定的领域文件名。
- 每份 active Design 声明稳定 `Boundary ID`、一句话 `Owner boundary` 和 `Status`；Spec 与 Design 可共享 Boundary，但同类型只能有一个 active owner。
- 只保存跨组件或需要长期维护的架构事实；一次性探索不在此固化。

## 生命周期与归档

Plan Review 独立记录 Design 的 `CREATE | UPDATE | REFERENCE | NOT_NEEDED`。旧文档首次被使用时以 `UPDATE` 收编；使用 `draft → review → active → superseded`，并保留替代关系。

## 负责的 Skills

`autogo-solution-design`、`autogo-design-review`。

## INDEX 维护

Agent 在设计状态变化后同步维护 `INDEX.md`。
