# Personal Agent Harness

本目录是一次性安装给原生 Agent 的完整 Harness，包含工程原则、全部 Skill、工作流、模板和可选确定性辅助脚本。

## 关键边界

- 所选原生 Agent 是唯一控制面；
- 不存在简洁/完整模式切换，安装后始终使用这一套完整能力；
- 不安装项目根 `./harness`，不要求用户执行 Work/Doc/Component CRUD；
- Skills 根据上下文自动维护必要的文档和进度；
- `{{AGENT_DIR}}/internal/` 只提供可选机械辅助，不负责策略和编排；
- 标准 docs 子工作区及其 README/INDEX 一次性初始化；`PROGRESS.md`、`WORKGRAPH.yaml` 和具体任务制品仍按真实工作创建。

## 入口

- 工程治理：项目根 `{{INSTRUCTIONS_FILE}}` 的 Harness 托管区块；
- 规范 Skills：`{{AGENT_DIR}}/skills/autogo-<name>/SKILL.md`；
- 风险工作流：`{{AGENT_DIR}}/workflows/RISK-WORKFLOWS.md`；
- Skill 图谱：项目根 `{{INSTRUCTIONS_FILE}}` 的“标准运行循环与 Skill 路由”章节；
- 模板：`{{AGENT_DIR}}/templates/`；
- 内部辅助：`{{AGENT_DIR}}/internal/`。
