# Reviews 工作区

## 目的

保存对 Spec、Design、Plan、代码或交付结果的可追溯审查发现与结论。

## 制品与命名

- Review 使用 `REVIEW-<编号>.md` 或能稳定指向被审对象的文件名。
- 必须记录被审制品 ID、revision、发现、证据和结论；Review PASS 不替代交付验收。

## 生命周期与归档

使用 `draft → review → approved/closed → archive`，保留历史发现及其处置结果。

## 负责的 Skills

`autogo-spec-review`、`autogo-design-review`、`autogo-plan-review`、`autogo-change-review`。

## INDEX 维护

Agent 在 Review 新建、更新或关闭后同步维护 `INDEX.md`。
