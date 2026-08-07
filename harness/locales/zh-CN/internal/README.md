# Optional deterministic helpers

这些脚本是 Skills 可调用的机械辅助，不是项目控制面，也不是用户日常入口。

- `build_index.py`：根据 Markdown Front Matter 更新 docs 工作区 `INDEX.md`；
- `resolve_agents.py`：列出一个或多个路径应加载的项目指令规则链；
- `validate_harness.py`：检查最小 Harness 结构、Progress 生命周期标记、Plan/Spec 模板关系、Skill 契约和遗留 v0.1 Runtime。

Agent 无法运行脚本时，应直接完成等价文件操作。脚本不得负责风险评估、任务拆解、Workflow 路由或完成判断。
