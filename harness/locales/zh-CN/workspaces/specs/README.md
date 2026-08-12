# Specs 工作区

## 目的

保存可审阅、可验收的行为与质量契约。

## 制品与命名

- 正式制品使用 `SPEC-<编号>.md` 或项目已有稳定领域文件名，并记录稳定 AC ID。
- 每份 active Spec 声明稳定 `Boundary ID`、一句话 `Owner boundary` 和 `Status`；同一个 Boundary 只能有一份 active Spec。
- Plan Review 使用 `CREATE | UPDATE | REFERENCE | NOT_NEEDED` 决策矩阵；Plan 只拥有本次决策与变更，`Created by Plan` 只记录来源。

## 生命周期与归档

使用 `draft → review → active → superseded`；旧文档首次被使用时以 `UPDATE` 补充稳定身份，不批量迁移；被替代内容保留新 owner 指向。

## 负责的 Skills

`autogo-spec-write`、`autogo-spec-review`。

## INDEX 维护

Agent 在创建、更新或归档 Spec 后同步维护 `INDEX.md`。
