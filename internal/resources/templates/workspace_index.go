package templates

import "autogo/internal/resources/model"

var workspaceINDEXContent = `# {{WORKSPACE_NAME}} Index

<!-- AGENT-HARNESS:BEGIN INDEX -->
| ID | 标题 | 类型 | 状态 | Updated | 文件 |
|---|---|---|---|---|---|
<!-- AGENT-HARNESS:END INDEX -->
`

var workspaceINDEX = model.Asset{
	ID:      "templates/workspace/INDEX.md.tmpl",
	Path:    "templates/workspace/INDEX.md.tmpl",
	Content: model.DecodeRawContent(workspaceINDEXContent),
	Mode:    model.ModeFile,
}
