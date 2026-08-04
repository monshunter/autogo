package guides

import "autogo/internal/resources/model"

var readmeContent = `# Personal Agent Harness

本目录为原生 Agent 提供工程原则、Skill、工作流参考、模板和可选确定性辅助脚本。

## 关键边界

- 所选原生 Agent 是唯一控制面；
- 不安装项目根 \u0060./harness\u0060，不要求用户执行 Work/Doc/Component CRUD；
- Skills 根据上下文自动维护必要的文档和进度；
- \u0060{{AGENT_DIR}}/internal/\u0060 只提供可选机械辅助，不负责策略和编排；
- \u0060PROGRESS.md\u0060、\u0060WORKGRAPH.yaml\u0060 和 docs 子工作区均按风险懒创建。

## 入口

- 工程治理：项目根 \u0060{{INSTRUCTIONS_FILE}}\u0060 的 Harness 托管区块；
- 规范 Skills：\u0060{{AGENT_DIR}}/skills/autogo-<name>/SKILL.md\u0060；
- 风险工作流：\u0060{{AGENT_DIR}}/workflows/RISK-WORKFLOWS.md\u0060；
- Skill 图谱：项目根 \u0060{{INSTRUCTIONS_FILE}}\u0060 的“标准运行循环与 Skill 路由”章节；
- 模板：\u0060{{AGENT_DIR}}/templates/\u0060；
- 内部辅助：\u0060{{AGENT_DIR}}/internal/\u0060。
`

var readme = model.Asset{
	ID:      "README.md",
	Path:    "README.md",
	Content: model.DecodeRawContent(readmeContent),
	Mode:    model.ModeFile,
}
