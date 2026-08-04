package workflows

import "autogo/internal/resources/model"

var riskContent = `# R0–R3 风险驱动工作流

风险取以下维度的最高级：影响范围、可逆性、数据/持久状态、外部副作用、公共契约、安全权限、持续成本、不确定性、验证能力。

| 风险 | 典型任务 | 默认流程 | 默认持久化 | Human Gate |
|---|---|---|---|---|
| R0 | 只读分析、格式、注释、非行为文档 | Intake → Act → Basic Verify → Close | 无 | 通常无 |
| R1 | 单组件、可逆、契约内局部变更 | Intake → Light Plan → Implement/TDD → Targeted Verify → Review → Close | Agent Todo/轻量 Plan | 产品语义明确时无 |
| R2 | 新行为、跨组件、公共契约、依赖、状态或环境变化 | Intake → Investigate → Spec → Design(按需) → Plan → Implement → Independent Review → Integration/E2E → Close | 必要 docs；跨阶段/跨会话时使用 \u0060PROGRESS.md\u0060 | 关键产品语义、公共契约或外部操作 |
| R3 | 生产、删除、不可逆 Migration、Secret、权限、计费、公开发布 | R2 + Preflight → Diff/Dry-run → Backup/Rollback → Human Gate → Execute → Post-check → Observe/Audit | R2 + 必要时可选 Workgraph | 副作用前必须 |

## 渐进式形式化

1. 不因为存在模板就强制创建制品；
2. R0 不创建任务节点；
3. R1 优先使用原生 Agent Todo 和小型 Plan；
4. R2 中只有跨阶段、跨会话或需要全局视图的工作才建立 \u0060PROGRESS.md\u0060；
5. 只有多 Agent、多 Worktree、复杂 DAG 或 R3 长任务才考虑 \u0060WORKGRAPH.yaml\u0060；
6. 所有状态由 Agent 根据实际工作自动维护，用户不执行 CRUD。

## 风险升级

- 发现范围扩大、验证不足、数据影响、公共契约变化或不可逆副作用时立即升级；
- 紧急情况走最短安全路径，不降低风险；
- 无法判断时至少上调一级；
- 无法验证时不得宣称完成。
`

var risk = model.Asset{
	ID:      "workflows/RISK-WORKFLOWS.md",
	Path:    "workflows/RISK-WORKFLOWS.md",
	Content: model.DecodeRawContent(riskContent),
	Mode:    model.ModeFile,
}
