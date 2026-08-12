# REVIEW-022：Spec 与 Design 生命周期 workflow Change Review

## 审查对象

- Objective：`OBJ-008`
- 父 Plan：[PLAN-008](../plans/PLAN-008.md)
- workflow 规格：[Spec 与 Design 生命周期 workflow](../../workflows/spec-design-lifecycle.md)
- revision：当前未提交 Diff

## 审查范围

审查新子 workflow 是否完整、无歧义地覆盖本次 grilling 的全部确认答案，主交付 workflow 与 `NOTES.md` 是否只保留必要引用和术语，并确认本轮没有提前修改 Harness 实现。

## 结论

PASS

## Contract decision 对账

Plan Review 的 `NOT_NEEDED` 正确。本次用户结果就是 `workflows/spec-design-lifecycle.md` 行为规格；没有 Harness 实现，也不需要再创建一份 Plan-owned capability Spec 复制相同合同。

## 发现

- 长期身份已从 Plan 解耦：每份 active Spec/Design 使用稳定 `Boundary ID`、`Owner boundary` 和 `Status`，同类型每个 ID 只允许一个 active owner。
- Spec 与 Design 分别按 `CREATE | UPDATE | REFERENCE | NOT_NEEDED` 判断；`UPDATE` 是默认，`CREATE` 必须提供独立边界 Evidence，`REUSE` 歧义已删除。
- 候选发现覆盖 ID、Index、现有链接、代码/测试事实、superseded 链与无身份旧文档；多个候选时禁止再建第三份。
- Plan Review 以多目标矩阵锁定 Decision、Target 和 Reason；Spec 与 Design 正交判断，可独立选择不同决策。
- Change Review 负责边界与 owner 的语义正确性，strict close 负责决策、身份、Git 基线、Diff、唯一性和替代链的机械一致性。
- `REFERENCE` 与旧文档迁移的冲突已消除：无身份旧文档首次收编必须使用 `UPDATE`，完成后后续 Plan 才能只引用且不修改。
- 整体替代明确记录新边界 `CREATE` 与旧边界 `UPDATE` 两行，没有增加第五种决策。
- 默认自主执行；只有多个合理 owner 会改变产品或架构语义时才 push right 提交一次 Human Gate brief。
- 主 workflow 只增加子 workflow 的 owner、Intake、Plan Review、执行、Change Review、strict close 和完成验收路由，没有复制详细规则。
- Diff 仅包含 workflow、`NOTES.md` 和本次 Standard 交付制品；未修改 Harness Skills、validator、产品 `SPEC.md`、发行资源或个人全局 Harness。

## 验证

- 关键合同 marker 检查：PASS，覆盖四态、默认 UPDATE、多目标、触碰即迁移、语义 Review、机械 close、历史 audit 和 push-right Gate。
- workflow 相对链接与目标文件存在性检查：PASS。
- 授权范围文件检查：PASS，未出现 `harness/`、`internal/`、`Makefile`、根 `AGENTS.md` 或产品 `SPEC.md` Diff。
- `git diff --check`：PASS。

## 剩余边界

- 当前 Harness 仍保留 Plan-owned Spec 和 Design 无四态门禁的旧实现；本次只完成 workflow 规格，不能把上述运行缺口报告为已修复。
- 后续 Harness 实施必须作为新的获授权变更，按本文第 15 节完成 Skills、Review、validator、参考文档、资源测试和双 Agent 安装验收。

## 下一路由

执行 autogo-session-review；若没有超出当前 workflow 的新演进，写入 Standard delivery Journal，运行 strict delivery trace 后关闭 `PLAN-008`。
