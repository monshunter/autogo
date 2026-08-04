package templates

import "autogo/internal/resources/model"

var workspaceREADMEContent = `# {{WORKSPACE_NAME}}

## 目的

## 允许保存的制品

## 文件命名与最小元数据

## 生命周期：draft → review → approved/active → superseded/archive

## 负责的 Skills

## INDEX 维护

\u0060INDEX.md\u0060 由 Agent 自动维护；可直接编辑托管区块，或调用 \u0060{{AGENT_DIR}}/internal/build_index.py\u0060。用户无需运行命令。
`

var workspaceREADME = model.Asset{
	ID:      "templates/workspace/README.md.tmpl",
	Path:    "templates/workspace/README.md.tmpl",
	Content: model.DecodeRawContent(workspaceREADMEContent),
	Mode:    model.ModeFile,
}
