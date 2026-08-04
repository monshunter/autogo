package blocks

import "autogo/internal/resources/model"

var docsReadmeContent = `# Agent-managed project knowledge

本目录由项目与 Agent 共同维护，用于保存长期有效的 Spec、设计、决策、计划、复盘和运行知识。

- 子工作区只在首次需要时创建；
- 每个子工作区自带 \u0060README.md\u0060 和 \u0060INDEX.md\u0060；
- 用户通过自然语言提出目标，无需运行文档 CRUD 命令；
- Agent 根据风险和任务上下文自动创建、更新、索引和归档制品；
- 父 Plan 管理子 Spec；二者与根 \u0060PROGRESS.md\u0060 保持一致，Checklist 只按 Evidence 更新；
- 模板由 AutoGo 随所选 Agent Harness 安装，并由 Agent 根据已安装资源索引定位。
`

var docsReadme = model.Block{
	ID:      "block:docs-readme",
	Path:    "docs/README.md",
	Name:    "DOCS-README",
	Content: model.DecodeRawContent(docsReadmeContent),
}
