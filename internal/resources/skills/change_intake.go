package skills

import "autogo/internal/resources/model"

var changeIntakeContent = `---
name: autogo-change-intake
description: "评估新请求的范围与 R0–R3 风险，并选择最小充分工作流；在功能、Bug、重构、运维或调研开始时使用。"
metadata:
  harness-version: "{{AUTOGO_VERSION}}"
  harness-type: "router"
  risk-ceiling: "R3"
  group: "intake"
  native-agent-first: "true"
---
# autogo-change-intake
## 目标
从 \u0060PROGRESS.md\u0060 接收或登记自然语言目标，以父 Plan 管理子 Spec，将当前 ready Spec 转成最小充分执行路径；由 Agent 维护完整循环，而不是要求用户执行 CRUD。
## 触发条件
- 出现新的功能、Bug、重构、文档、运维或调研请求
- 当前任务范围、风险或成功标准发生变化
- autogo-work-continue 恢复后需要重新路由

## 输入与发现
- 用户目标、约束、非目标和成功标准
- 根及所有受影响组件的项目指令规则链
- \u0060PROGRESS.md\u0060 中的 Objective、父 Plan、子 Spec、依赖和当前焦点
- 现有代码、测试、运行状态及相关 Spec/Plan

## 输出与持久制品
- 已创建或对账的 Objective → Plan → Spec 状态及唯一当前 ready Spec
- 任务类型、影响范围、R0–R3、工作流和 Done When
- 需要复用、创建或更新的最小制品集合
- 下一 Skill、验证计划以及必要 Human Gate
- 已回写的 Progress 当前焦点、状态、Next Action；仅复杂并行、复杂 DAG 或 R3 协调需要时考虑 Workgraph

## 副作用与 Human Gate
可创建或更新必要文档与进度；不得在 Intake 阶段执行生产、删除、权限或不可逆副作用。

## 执行步骤
1. 先读取 \u0060PROGRESS.md\u0060；不存在则为当前真实目标创建最小 Objective、父 Plan 和子 Spec
2. 用 Git、代码、测试和运行事实对账 Progress，区分规范事实、实际事实、历史记录和假设
3. 首次使用且缺少完成当前任务所必需的项目事实入口时，先路由 \u0060autogo-harness-init\u0060；不得机械初始化整个仓库
4. 将目标拆为一个父 Plan 管理的可独立验收子 Spec，登记依赖和优先级；复用现有条目，不重复创建
5. 只领取依赖已满足、最高优先级的一个 ready Spec 并标记 in_progress
6. 识别受影响语义组件与跨组件契约，按最高风险维度判定风险，无法判断时上调
7. 应用渐进式形式化，避免为低风险任务创建全套长篇文档
8. 选择最小充分 Skill 路径并直接开始；只在不可推断决策点请求用户
9. 范围变化时重新 Intake，更新父 Plan 和子 Spec，不让旧 Plan 静默扩张
10. 退出前回写 Progress 的 Stage、Status、Next Action 和 Last Reconciled

## 验证与完成
- 风险与工作流一致
- Done When 可由测试或 Evidence 验证
- 当前 Spec 唯一归属于一个父 Plan，Plan 掌握全部子 Spec 和依赖
- 当前焦点只指向一个可执行 Spec；并行领取具有明确 Agent/Worktree 边界
- 所有受影响组件规则已加载
- 没有要求用户手工创建 Work、Doc 或 Component

## 失败、重试与幂等
事实不足时路由 autogo-investigate；产品语义有多种合理解释时先给推荐方案，只提出当前唯一必须决策的问题。
- 重复执行前读取当前文件、Git 和运行状态；不重复创建已存在制品或重复执行已生效副作用。
- 相同失败再次出现时停止机械重试，回到 \u0060autogo-investigate\u0060 或上层设计。
- 状态和文档由 Agent 自动维护，不要求用户执行 Harness CRUD 命令。
`

var changeIntake = model.Asset{
	ID:      "skills/autogo-change-intake/SKILL.md",
	Path:    "skills/autogo-change-intake/SKILL.md",
	Content: model.DecodeRawContent(changeIntakeContent),
	Mode:    model.ModeFile,
}
