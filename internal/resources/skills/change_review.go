package skills

import "autogo/internal/resources/model"

var changeReviewContent = `---
name: autogo-change-review
description: "以新鲜上下文只读审查整个变更的正确性、兼容性、测试和范围；在实现完成或提交部署前使用。"
metadata:
  harness-version: "{{AUTOGO_VERSION}}"
  harness-type: "reviewer"
  risk-ceiling: "R3"
  group: "verification"
  native-agent-first: "true"
---
# autogo-change-review
## 目标
以新鲜上下文只读审查整个变更与 Spec/Design/Plan 的一致性、完备性、正确性和风险。
## 触发条件
- 实现完成并通过局部验证
- 修复 Review 发现后重新审查
- 提交或部署前

## 输入与发现
- 完整 Diff、相关规范、设计、计划、测试和运行 Evidence
- 所有受影响组件项目指令

## 输出与持久制品
- PASS / PASS_WITH_NOTES / FAIL / BLOCKED
- 按严重度排序的 correctness、安全、兼容、测试和范围发现
- 缺失 Evidence 和下一修复路由

## 副作用与 Human Gate
默认只读；可写 Review 文档和 Progress 结论。

## 执行步骤
1. 先阅读目标和验收，再审 Diff
2. 检查所有 producer/consumer、接口、数据和状态链路
3. 检查异常、并发、安全、资源和兼容性
4. 检查测试是否真正覆盖变更与回归风险
5. 检查无关改动、过度设计和文档漂移
6. 只记录发现；修复显式返回 autogo-change-implement

## 验证与完成
- 每条发现有位置、证据、影响和建议
- 结论不依赖作者自述
- R2/R3 尽量使用新上下文或独立 Reviewer

## 失败、重试与幂等
无法验证时 BLOCKED，不以“看起来正确”代替 Evidence。
- 重复执行前读取当前文件、Git 和运行状态；不重复创建已存在制品或重复执行已生效副作用。
- 相同失败再次出现时停止机械重试，回到 \u0060autogo-investigate\u0060 或上层设计。
- 状态和文档由 Agent 自动维护，不要求用户执行 Harness CRUD 命令。
`

var changeReview = model.Asset{
	ID:      "skills/autogo-change-review/SKILL.md",
	Path:    "skills/autogo-change-review/SKILL.md",
	Content: model.DecodeRawContent(changeReviewContent),
	Mode:    model.ModeFile,
}
