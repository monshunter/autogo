package skills

import "autogo/internal/resources/model"

var planReviewContent = `---
name: autogo-plan-review
description: "只读审查计划的顺序、覆盖、验证、Human Gate 和回滚；在复杂计划进入实现前使用。"
metadata:
  harness-version: "{{AUTOGO_VERSION}}"
  harness-type: "reviewer"
  risk-ceiling: "R3"
  group: "plan"
  native-agent-first: "true"
---
# autogo-plan-review
## 目标
只读审查 Plan 的可执行性、顺序、覆盖范围、风险门禁、验证和回滚。
## 触发条件
- 复杂 Plan 进入实现前
- 计划因调查、失败或范围变化被更新

## 输入与发现
- Progress 中当前父 Plan、受管子 Spec 和状态
- Plan、Spec、Design、当前代码事实和风险工作流

## 输出与持久制品
- PASS / PASS_WITH_NOTES / FAIL / BLOCKED
- 遗漏步骤、错误依赖、验证不足和范围扩张发现
- 修订建议、下一路由和已回写的 Progress Stage/Next Action

## 副作用与 Human Gate
默认只读被审 Plan；只可写 Review 记录和 Progress 结论。

## 执行步骤
1. 检查 Plan 的 \u0060managed_specs\u0060 与 Progress 子 Spec 集合、状态和依赖一致
2. 检查每个 Plan Item 对 Child Spec / Acceptance ID 的追溯关系
3. 检查真实文件/组件/命令入口是否存在
4. 检查契约、数据、测试、文档、部署和回滚覆盖
5. 检查并行写入边界和 Human Gate
6. 只记录发现，不隐式修改 Plan
7. 将 Verdict 和下一 ready Spec/阶段回写 Progress；PASS 不代表 Checklist 已执行

## 验证与完成
- 计划可由另一 Agent 按步骤执行
- 关键失败点有恢复方案
- Plan 可完整管理所有子 Spec，且没有孤立或未追溯的验收项
- R2/R3 验证强度与风险一致

## 失败、重试与幂等
计划问题返回 autogo-plan-write；上层设计/规范问题返回对应 Skill。
- 重复执行前读取当前文件、Git 和运行状态；不重复创建已存在制品或重复执行已生效副作用。
- 相同失败再次出现时停止机械重试，回到 \u0060autogo-investigate\u0060 或上层设计。
- 状态和文档由 Agent 自动维护，不要求用户执行 Harness CRUD 命令。
`

var planReview = model.Asset{
	ID:      "skills/autogo-plan-review/SKILL.md",
	Path:    "skills/autogo-plan-review/SKILL.md",
	Content: model.DecodeRawContent(planReviewContent),
	Mode:    model.ModeFile,
}
