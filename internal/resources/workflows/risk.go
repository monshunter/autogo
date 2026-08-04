package workflows

import "autogo/internal/resources/model"

var riskContent = `# R0–R3 风险驱动工作流

风险取以下维度的最高级：影响范围、可逆性、数据/持久状态、外部副作用、公共契约、安全权限、持续成本、不确定性、验证能力。

| 风险 | 典型任务 | 默认流程 | 默认持久化 | Human Gate |
|---|---|---|---|---|
| R0 | 只读分析、格式、注释、非行为文档 | Progress → Intake → Act → Basic Verify → Write Back / Next | 最小 Plan/Spec Progress 条目；通常无独立文档 | 通常无 |
| R1 | 单组件、可逆、契约内局部变更 | Progress → Intake → Light Plan → Implement/TDD → Targeted Verify → Review → Write Back / Next | Plan/Spec Progress；Agent Todo/轻量 Plan | 产品语义明确时无 |
| R2 | 新行为、跨组件、公共契约、依赖、状态或环境变化 | Progress → Intake → Spec → Design(按需) → Plan → Implement → Independent Review → Integration/E2E → Write Back / Next | Plan 管理子 Spec；必要正式 docs | 关键产品语义、公共契约或外部操作 |
| R3 | 生产、删除、不可逆 Migration、Secret、权限、计费、公开发布 | R2 + Preflight → Diff/Dry-run → Backup/Rollback → Human Gate → Execute → Post-check → Observe/Audit | R2 + 必要时可选 Workgraph | 副作用前必须 |

## 渐进式形式化

1. 安装阶段不预建任务；首次真实工作由 Agent 创建最小 \u0060PROGRESS.md\u0060；
2. 每个工作循环从 Progress 领取父 Plan 下的一个 ready Spec，退出前回写 Evidence、状态和 Next Action；
3. R0/R1 可以只保留 Progress 中的轻量 Plan/Spec，不因为存在模板就强制创建长篇制品；
4. R2/R3 按需创建正式 Plan/Spec/Design/Review，但保持 Plan → Spec 父子引用；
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
