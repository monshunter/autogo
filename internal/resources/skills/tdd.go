package skills

import "autogo/internal/resources/model"

var tddContent = `---
name: autogo-tdd
description: "用失败测试、最小实现和安全重构交付可测试行为；在新增行为、修复可复现 Bug 或保护重构时使用。"
metadata:
  harness-version: "{{AUTOGO_VERSION}}"
  harness-type: "strategy"
  risk-ceiling: "R2"
  group: "implementation"
  native-agent-first: "true"
---
# autogo-tdd
## 目标
通过失败测试、最小实现和安全重构建立可执行行为契约，降低 Agent 自我确认偏差。
## 触发条件
- 新增或修改可自动测试的行为
- 修复可复现 Bug
- 重构需要保护现有行为

## 输入与发现
- Progress 中当前父 Plan、子 Spec、Plan Item 和 AC ID
- 行为验收、现有测试框架和最小复现

## 输出与持久制品
- 先失败后通过的测试 Evidence
- 最小实现和必要重构
- 未覆盖风险说明
- 仅在 Red/Green Evidence 完整后更新的 Spec AC、Plan Item 和 Progress Checkpoint

## 副作用与 Human Gate
修改测试和实现文件；不越过部署 Human Gate。

## 执行步骤
1. 从 Progress 和父 Plan 确认当前子 Spec、Plan Item 与 AC ID，不处理未领取 Spec
2. 编写或定位最小失败测试并确认失败原因正确，记录 Red Evidence
3. 实现最小代码使测试通过，记录 Green Evidence
4. 在测试保护下重构重复和坏味道
5. 运行相关测试集，必要时扩大回归范围
6. Red/Green 与回归验证成立后，才勾选对应 Plan Item/Spec AC 并回写 Progress Next Action
7. 不为难以测试的副作用伪造 TDD；保持未勾选并改用契约、集成或 E2E

## 验证与完成
- 测试在修复前确实能暴露目标问题
- 通过不是由删除断言、跳过测试或错误 Mock 造成
- 测试关注行为而非无价值实现细节
- Checklist 勾选能追溯到当前 Spec AC 和 Red/Green Evidence

## 失败、重试与幂等
无法构造可信单测时明确原因并升级为集成/E2E 验证。
- 重复执行前读取当前文件、Git 和运行状态；不重复创建已存在制品或重复执行已生效副作用。
- 相同失败再次出现时停止机械重试，回到 \u0060autogo-investigate\u0060 或上层设计。
- 状态和文档由 Agent 自动维护，不要求用户执行 Harness CRUD 命令。
`

var tdd = model.Asset{
	ID:      "skills/autogo-tdd/SKILL.md",
	Path:    "skills/autogo-tdd/SKILL.md",
	Content: model.DecodeRawContent(tddContent),
	Mode:    model.ModeFile,
}
