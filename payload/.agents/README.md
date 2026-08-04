# Personal Agent Harness

本目录为原生 Agent 提供工程原则、Skill、工作流参考、模板和可选确定性辅助脚本。

## 关键边界

- Codex、Claude Code 等原生 Agent 是唯一控制面；
- 不安装项目根 `./harness`，不要求用户执行 Work/Doc/Component CRUD；
- Skills 根据上下文自动维护必要的文档和进度；
- `.agents/internal/` 只提供可选机械辅助，不负责策略和编排；
- `PROGRESS.md`、`WORKGRAPH.yaml` 和 docs 子工作区均按风险懒创建。

## 入口

- 工程治理：项目根 `AGENTS.md` 的 Harness 托管区块；
- 规范 Skills：`.agents/skills/<name>/SKILL.md`；
- Claude 适配：`.claude/skills/<name>/SKILL.md` 通过项目根路径委托到规范 Skill，并提供 `continue`、`evo` 手动别名；
- 风险工作流：`.agents/workflows/RISK-WORKFLOWS.md`；
- Skill 图谱：`.agents/workflows/SKILL-GRAPH.md`；
- 模板：`.agents/templates/`；
- 内部辅助：`.agents/internal/`。
