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
- Progress 中的父 Plan、待审子 Spec、上游目标、现有契约和项目事实
- 相关组件项目指令和风险级别

## 输出与持久制品
- PASS / PASS_WITH_NOTES / FAIL / BLOCKED
- 按严重度排序的发现、证据、影响和修复建议
- 绑定父 Plan/子 Spec 的 Review 结论、未解决决策点和建议下一路由
- 已回写的 Progress Stage、阻塞或 Next Action；Review PASS 不等于该 Spec 已交付 verified

## 副作用与 Human Gate
默认只读被审 Spec；只可写 Review 记录、索引和 Progress 结论。

## 执行步骤
1. 从 Progress 确认待审 Spec 属于当前父 Plan，且审查对象与当前版本一致
2. 确认审查范围和权威事实源
3. 逐项检查目标、边界、术语、行为、异常、兼容性和验收
4. 检查是否混入不必要实现细节或过度设计
5. 检查每条验收标准有稳定 AC ID 且能被独立验证
6. 只记录发现，不在审查中隐式修改 Spec
7. 将 Verdict 和下一阶段回写 Progress；PASS 只批准规范内容，不勾选交付验收项

## 验证与完成
- 每条 FAIL 有具体证据和可执行修复方向
- 结论与发现严重度一致
- Review、Spec、父 Plan 和 Progress 指向同一当前子 Spec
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
