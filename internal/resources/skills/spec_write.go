package skills

import "autogo/internal/resources/model"

var specWriteContent = `---
name: autogo-spec-write
description: "创建或更新可验收的行为规范、边界和非目标；在新行为、产品语义或公共契约需要明确时使用。"
metadata:
  harness-version: "{{AUTOGO_VERSION}}"
  harness-type: "writer"
  risk-ceiling: "R2"
  group: "spec"
  native-agent-first: "true"
---
# autogo-spec-write
## 目标
在 \u0060PROGRESS.md\u0060 当前父 Plan 下创建或更新一个可独立验收的子 Spec，描述外部行为、边界、约束和验收标准，不把实现方案伪装成需求。
## 触发条件
- 新行为、产品语义或公共契约需要明确
- 已有 Spec 与批准需求不一致
- R2/R3 任务缺少可验收规范

## 输入与发现
- Progress 中当前 Objective、父 Plan、当前子 Spec 和依赖
- 用户目标、业务约束、现有行为和相关事实源
- autogo-change-intake 结果和调查证据
- 既有 Spec、契约、术语和非目标

## 输出与持久制品
- 声明 \u0060parent_plan\u0060 的新建或更新 Spec
- 明确的范围、非目标、术语、行为、异常和验收标准
- 带稳定 AC ID 的验收 Checklist 和 Evidence 占位
- 假设、开放问题和需用户决定项
- 自动更新的 docs 工作区 README/INDEX 与 Progress Stage/Next Action

## 副作用与 Human Gate
修改 docs；不得改变代码或在未批准情况下改变产品语义。

## 执行步骤
1. 从 Progress 读取当前父 Plan 和已领取子 Spec；无父 Plan 时返回 autogo-change-intake，不创建孤立 Spec
2. 搜索并复用父 Plan 已管理的 Spec，避免重复事实源
3. 首次需要时懒创建 docs/specs/ 及 README、INDEX
4. 写入 \u0060parent_plan\u0060，从目标、用户、场景、边界和非目标开始
5. 定义正常流程、异常流程、数据/权限/兼容性约束
6. 为每条验收标准分配稳定 AC ID，并初始化未勾选的验收 Checklist；未获得 Evidence 前不得打勾
7. 标记事实、假设和开放决策；不在 Spec 中展开低层实现
8. 更新父 Plan 的子 Spec 清单、索引和 Progress Stage/Next Action，再路由 autogo-spec-review

## 验证与完成
- 每个需求有可验证验收标准
- Spec 只属于一个父 Plan，且 Plan 与 Progress 均包含该 Spec
- 不与其他权威契约冲突；冲突已显式对账
- 范围和非目标足以阻止隐式扩张
- 未为 R0/R1 小改动创建无价值 Spec

## 失败、重试与幂等
产品语义不明确时提供推荐解释和影响，将当前 Spec 在 Progress 标记 blocked 并停在最小 Human Gate。
- 重复执行前读取当前文件、Git 和运行状态；不重复创建已存在制品或重复执行已生效副作用。
- 相同失败再次出现时停止机械重试，回到 \u0060autogo-investigate\u0060 或上层设计。
- 状态和文档由 Agent 自动维护，不要求用户执行 Harness CRUD 命令。
`

var specWrite = model.Asset{
	ID:      "skills/autogo-spec-write/SKILL.md",
	Path:    "skills/autogo-spec-write/SKILL.md",
	Content: model.DecodeRawContent(specWriteContent),
	Mode:    model.ModeFile,
}
