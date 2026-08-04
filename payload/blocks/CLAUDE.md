# Personal Agent Harness compatibility bridge

- 项目根 `AGENTS.md` 是 Harness 治理规范源；开始工作前先读取其 Harness 托管区块。
- 修改任何路径时，继续读取从项目根到受影响语义组件之间存在的局部 `AGENTS.md`。
- Claude 项目技能位于 `.claude/skills/`；包装通过 `${CLAUDE_PROJECT_DIR}` 委托到 `.agents/skills/<name>/SKILL.md`，后者是唯一工作流事实源。
- `/continue` 和 `/evo` 分别由 `continue`、`evo` 手动别名委托到 `work-continue`、`harness-evolve`，别名不得复制流程。
- 不建立独立任务控制面，不要求用户运行 Harness CRUD 命令。
