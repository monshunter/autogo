package skills

import "autogo/internal/resources/model"

var specReviewContent = `---
name: autogo-spec-review
description: "只读审查 Spec 的一致性、完备性和可测试性；在规范进入设计或实现前使用。"
metadata:
  harness-version: "{{AUTOGO_VERSION}}"
  harness-type: "reviewer"
  risk-ceiling: "R2"
  group: "spec"
  native-agent-first: "true"
---
# autogo-spec-review
## 目标
以只读方式审查 Spec 的一致性、完备性、可测试性、简洁性和事实依据。
## 触发条件
- Spec 新建或发生实质变化
- 实现前需要确认规范质量
- 发现规范—实现漂移

## 输入与发现
- 待审 Spec、上游目标、现有契约和项目事实
- 相关组件项目指令和风险级别

## 输出与持久制品
- PASS / PASS_WITH_NOTES / FAIL / BLOCKED
- 按严重度排序的发现、证据、影响和修复建议
- 未解决决策点和建议下一路由

## 副作用与 Human Gate
默认只读；只可写 Review 记录和索引。

## 执行步骤
1. 确认审查范围和权威事实源
2. 逐项检查目标、边界、术语、行为、异常、兼容性和验收
3. 检查是否混入不必要实现细节或过度设计
4. 检查验收标准是否可独立验证
5. 只记录发现，不在审查中隐式修改 Spec

## 验证与完成
- 每条 FAIL 有具体证据和可执行修复方向
- 结论与发现严重度一致
- 没有因作者身份而降低审查标准

## 失败、重试与幂等
事实不足时 BLOCKED 并路由 autogo-investigate；需要修复时返回 autogo-spec-write。
- 重复执行前读取当前文件、Git 和运行状态；不重复创建已存在制品或重复执行已生效副作用。
- 相同失败再次出现时停止机械重试，回到 \u0060autogo-investigate\u0060 或上层设计。
- 状态和文档由 Agent 自动维护，不要求用户执行 Harness CRUD 命令。
`

var specReview = model.Asset{
	ID:      "skills/autogo-spec-review/SKILL.md",
	Path:    "skills/autogo-spec-review/SKILL.md",
	Content: model.DecodeRawContent(specReviewContent),
	Mode:    model.ModeFile,
}
