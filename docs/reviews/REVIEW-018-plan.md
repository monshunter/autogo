# REVIEW-018：真实 UI E2E 能力路由 Plan Review

## 审查对象

- Objective：`OBJ-007`
- revision：`docs/plans/PLAN-007.md` 初始版本
- 父 Plan：[PLAN-007](../plans/PLAN-007.md)
- 子 Spec：[SPEC-003](../specs/SPEC-003.md)

## 审查范围

检查 Plan 是否完整覆盖真实 UI E2E 的自主识别、能力选择、显式约束、失败关闭、Evidence、跨 Agent 安装投影与交付收口，并保持 Plan 是简单的 Phase Checklist。

## 结论

PASS

## Contract decision

`CREATE`。本 Plan 新增前端验收触发、交互能力选择、显式工具约束与失败关闭等公开 Harness 行为，由当前 Plan 唯一拥有的 [SPEC-003](../specs/SPEC-003.md) 定义。

## 发现

- Phase 1 先固定用户可见行为与失败边界，再进入 Skill、Scenario 和文档投影，顺序成立。
- Phase 2 将运行 owner 与 Review consumer 一起对账，避免 E2E 声明能力选择但关闭门禁不检查。
- Phase 3 同时覆盖发行资源语义、结构校验和两个 Agent 的隔离安装投影，不把某个 Agent 的插件名固化为共同依赖。
- Phase 4 保留完整 Standard 验证与关闭顺序；全部 Item 都是可一次领取的结果，没有包含执行日志或具体文件清单。
- 范围排除个人全局 Harness、插件自动安装、权限扩大和 Git 发布副作用，不需要新的 Human Gate。

## 下一路由

先执行 `autogo-spec-review` 审查 `SPEC-003`；通过后进入 Phase 1 与后续实现。
