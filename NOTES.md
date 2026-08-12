# NOTES

## 用户的世界

- AutoGo 是 Personal Agent Harness 安装工具，为 Codex 与 Claude Code 安装共同的工程治理合同、Skills 和参考样例。
- 用户把一次获授权的项目变更视为一个可重复委派的循环：从请求进入，到实现、验证、对账、提交和整个 Objective 完成。
- 用户保留产品语义、授权边界和重大真实副作用的最终决定；Agent 负责事实发现、可逆执行、验证、恢复和文档维护。
- 用户偏好事件触发，不为普通工程工作增加日程或无意义 checkpoint。

## 常用渠道与事实来源

- 用户请求与 Human Gate：当前 Agent 对话。
- 项目规则：根目录和受影响路径上的 `AGENTS.md`；Claude Code 使用对应 `CLAUDE.md` 投影。
- 上层进度：项目根 `PROGRESS.md`。
- 可恢复执行结构：`docs/plans/PLAN-<编号>.md`。
- 行为与验收：Spec；架构决策：Decision；Review 结论：Review；环境与部署：Operation / Deployment record；交付历史：Journal。
- 当前工程事实：Git、代码、测试、运行环境、部署状态和外部依赖。
- 最终交付：对话中的 brief，并链接到相关资产。

## 规范术语

- **Objective**：一次用户变更请求的完整结果；整个 workflow run 的完成边界。
- **Plan**：Objective 下可独立恢复、验证和提交的交付增量；Standard 中必须有正式文件。
- **Phase Item**：Plan 内可一次领取、执行和勾选的原子任务。
- **Fast**：明确、局部、可逆、可验全部成立的压缩路由。
- **Standard**：Fast 任一条件为否或未知时的持久化路由。
- **Evidence**：支撑当前结论的可复核事实，不等同于历史记录或文档自述。
- **Reconcile**：发现不一致后修订真实 owner、闭环修复并重新验证。
- **Human Gate**：尚未授权或只有用户能决定的边界。
- **Push right**：在 Human Gate 前完成所有安全准备，只让用户做一次靠后的决定。
- **Brief**：面向用户的短摘要，链接资产，不直接投递原始草稿或日志。
- **Waiting**：等待批准、权限、凭证、外部事件或真实 Blocker 的可恢复状态。
- **Cancelled**：用户明确取消后的终态，不等同于失败或完成。

## 已确认的工作方式

- workflow 只由明确授权的状态修改触发；只读请求不会隐式升级为修复。
- Fast / Standard 由 Agent 根据当前 Evidence 自主判断，不为路由本身询问用户。
- Fast 可以升级 Standard；Standard 不降回 Fast。
- Standard 不使用 R0–R3，直接从实际风险信号选择控制。
- Standard 必须使用语义分支、Objective、正式 Plan、Plan Review、Change Review、Evidence、Reconcile 和必要 Human Gate。
- Standard 的最小 Plan 在 Intake 后立即创建，并在执行第一条 Phase Item 前通过 Plan Review。
- Spec、Design、TDD、E2E、Deploy 等能力的具体触发由 Skills 体系负责。
- Review `FAIL` 进入 Reconcile 修复，不自动回滚；真实状态受损或继续会扩大影响时才止损或恢复。
- Evidence 随结论 owner 保存；Plan 与 `PROGRESS.md` 不保存 Evidence、Blocker、Human Gate 或执行日志。
- Human Gate push right，并提供推荐、依据、影响、权衡、风险、可逆性、精确动作和资产链接。
- 每个 Plan 完成后更新 Progress 并创建原子 Commit；run 自动继续到整个 Objective 完成。
- merge、rebase、push、PR 和共享历史改写需要额外明确授权。
- `Waiting` 保持 Objective `正在处理`；`Cancelled` 记录取消事实后从活动 Progress 移除，跨会话恢复有价值时再写 Journal。
- 并行或委派由执行 Agent 判断，主 Agent 始终拥有最终集成与验证责任。
- Spec/Design 只在行为合同或架构需要跨实现长期维护时创建；已有 owner 优先更新或引用，局部变更不制造文档。
- Scenario、Journal、Session Review 与 Harness Evolution 同样按实际复用、恢复或演进价值调用，不是固定 Commit 门禁。

## 当前实施边界

- `AGENTS.md` 负责全局合同，Skills 负责局部能力；安装后的 Skill 不检查 Harness 安装或元流程完整性。
- AutoGo 的共同规范资源生成一致的 Codex `AGENTS.md` 与 Claude Code `CLAUDE.md`，不能手工维护两套分叉正文。
- 项目变更交付 workflow 见 `workflows/project-change-delivery.md`；Spec/Design 的按需使用边界见 `workflows/spec-design-lifecycle.md`。
