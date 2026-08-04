package skills

import "autogo/internal/resources/model"

var solutionDesignContent = `---
name: autogo-solution-design
description: "设计满足 Spec 的最小系统方案，覆盖组件、契约、状态、失败和回滚；在跨组件或从零建设时使用。"
metadata:
  harness-version: "{{AUTOGO_VERSION}}"
  harness-type: "writer"
  risk-ceiling: "R3"
  group: "design"
  native-agent-first: "true"
---
# autogo-solution-design
## 目标
将已批准行为规范转化为最小充分的系统组织方案，覆盖组件、契约、状态、失败、运维和回滚。
## 触发条件
- 从 0 到 1 系统建设
- R2/R3 跨组件、公共契约、持久状态或新基础设施
- 现有架构无法支撑已批准 Spec

## 输入与发现
- 已批准或足够稳定的 Spec
- 现有系统架构、代码边界、运行约束和生态能力
- 风险、成本、安全、兼容性和迁移要求

## 输出与持久制品
- Solution Design 与必要 ADR
- 系统上下文、组件职责、依赖方向、接口、数据和状态模型
- 失败恢复、安全、可观测、迁移、部署和回滚方案
- 关键权衡、假设和待验证风险

## 副作用与 Human Gate
修改设计文档；不得直接实施生产副作用。

## 执行步骤
1. 从目标、边界和系统不变量开始
2. 盘点项目已有能力和成熟生态，避免重复建设
3. 设计能力和流程，再落到组件职责和契约
4. 明确状态、并发、一致性、失败、恢复和观测
5. 定义迁移、兼容、部署和回滚
6. 只对关键不可逆取舍创建 ADR
7. 更新索引并进入 autogo-design-review

## 验证与完成
- 每个组件有单一清晰职责
- 没有双重事实源和循环依赖
- 方案满足 Spec 且复杂度最小充分
- 关键风险有验证和回滚路径

## 失败、重试与幂等
关键事实未知时回 autogo-investigate；关键产品语义未批准时回 autogo-spec-write。
- 重复执行前读取当前文件、Git 和运行状态；不重复创建已存在制品或重复执行已生效副作用。
- 相同失败再次出现时停止机械重试，回到 \u0060autogo-investigate\u0060 或上层设计。
- 状态和文档由 Agent 自动维护，不要求用户执行 Harness CRUD 命令。
`

var solutionDesign = model.Asset{
	ID:      "skills/autogo-solution-design/SKILL.md",
	Path:    "skills/autogo-solution-design/SKILL.md",
	Content: model.DecodeRawContent(solutionDesignContent),
	Mode:    model.ModeFile,
}
