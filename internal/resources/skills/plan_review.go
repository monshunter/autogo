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
- Plan、Spec、Design、当前代码事实和风险工作流

## 输出与持久制品
- PASS / PASS_WITH_NOTES / FAIL / BLOCKED
- 遗漏步骤、错误依赖、验证不足和范围扩张发现
- 修订建议与下一路由

## 副作用与 Human Gate
默认只读；只可写 Review 记录。

## 执行步骤
1. 检查每步与上层目标的追溯关系
2. 检查真实文件/组件/命令入口是否存在
3. 检查契约、数据、测试、文档、部署和回滚覆盖
4. 检查并行写入边界和 Human Gate
5. 只记录发现，不隐式修改 Plan

## 验证与完成
- 计划可由另一 Agent 按步骤执行
- 关键失败点有恢复方案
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
