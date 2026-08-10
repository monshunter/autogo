# REVIEW-006：补充 Standard 主循环与 Skill 路由图 Plan Revision Review

## 审查对象

- Objective：`OBJ-003`
- revision：`docs/plans/PLAN-003.md` 范围边界修订
- 父 Plan：[PLAN-003](../plans/PLAN-003.md)

## 审查范围

检查发现既有 `root-contract.md` 与根 `AGENTS.md` 存在 graph 外 dirty 差异后，Plan 是否把写入和一致性边界收紧到用户授权的 graph 及直接消费者，并保留无关修改 owner。

## 结论

PASS

## 发现

- `root-contract.md` 的“系统思维”章节与当前根 `AGENTS.md` 不一致，来源和交付边界不属于本 Objective，不能借 graph 修改擅自删除或发布。
- 修订后的 Plan 只要求两份根合同的新增 graph 片段和直接语义一致，不再声称消除整文件历史漂移。
- README、SPEC、Harness 说明、校验器、摘要和测试仍是 graph 的直接消费者，原 Phase 顺序与验收覆盖不变。

## 下一路由

进入 Phase 1，仅补充当前语义 graph，并在最终验证中区分本次结果与继承的整文件漂移。
