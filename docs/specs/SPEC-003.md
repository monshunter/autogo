# SPEC-003：真实 UI E2E 能力路由与验收合同

父 Plan：[PLAN-007：建立真实 UI E2E 能力路由与验收闭环](../plans/PLAN-007.md)

## 背景与目标

当前 Harness 要求真实浏览器 E2E 使用稳定 `SCN-*`，但没有定义 Agent 如何识别前端验收需要真实 UI、如何在浏览器控制与桌面 UI 控制能力之间选择，也没有阻止显式要求某一工具时被静默替代。目标是建立一套 Agent-neutral、能力优先且失败关闭的合同，使 Agent 能自主完成真实 UI 验收闭环，同时保留用户的显式工具约束。

## 范围

- 前端功能验收、页面或组件交互、视觉、响应式、浏览器兼容、真实用户旅程和截图取证的 E2E 路由。
- 根据目标界面、URL、登录态、浏览器上下文、桌面或跨应用步骤选择当前 Agent 可用能力。
- 对显式工具约束、能力可用性、权限、认证、环境和 Evidence 的失败关闭行为。
- 场景运行失败后的调查、最小修复和同一 `SCN-*` 重验闭环。

## 非目标

- 不要求每次同时调用浏览器控制和桌面 UI 控制能力。
- 不为某个 Agent 硬编码插件目录、安装方式或工具调用名；`Chrome`、`Browser`、`Computer Use` 只作为能力实例。
- 不自动安装插件、修改个人全局 Harness、扩大系统权限或绕过登录与网站授权。
- 不把单元测试、集成测试、静态截图或 mock 结果升级为真实 E2E PASS。

## 术语

- **浏览器控制能力**：能在真实浏览器中导航、点击、输入、读取渲染状态、截图，并在需要时检查 console、page error、network 或 DOM 的专用能力。
- **外部浏览器上下文**：用户指定浏览器，或依赖现有标签页、登录态、浏览器 profile、扩展与本机站点授权的上下文。
- **桌面 UI 控制能力**：能操作本机应用、系统对话框、文件选择器或跨应用流程的视觉交互能力。
- **显式工具约束**：用户直接指定 `Chrome`、`Browser`、`Computer Use` 或其他等价能力；它属于验收语义，不是可忽略偏好。

## 行为合同

1. 当请求包含前端开发验收、页面/组件交互、视觉或响应式变化、真实用户旅程、浏览器兼容、真实截图，或单元与集成测试不足以证明用户结果时，Agent 必须路由真实 UI E2E；只涉及代码、API 或文档且无 UI 结果时不得机械调用 UI 能力。
2. Agent 在运行前从当前可用 Skills、plugins、tools 与环境事实解析交互能力，不假设某个产品专属插件必然存在。用户显式指定的工具是硬约束；不可用、未授权或无法连接时返回 `BLOCKED` 和精确恢复条件，不得静默替换。
3. 未指定工具时按最小充分能力选择：纯 Web 交互优先专用浏览器控制；依赖现有登录标签页或 browser profile 时选择外部浏览器控制；本地 Web 使用当前 Agent 推荐的隔离浏览器能力；只有桌面应用、系统对话框、文件选择器或跨应用步骤才增加桌面 UI 控制。场景同时跨越 Web 与非浏览器 UI 时才组合两类能力，并明确各自负责的步骤。
4. 运行前必须预检目标 URL 或应用、环境、revision、测试数据、登录态、网站或应用授权、所需权限与可用能力。缺少必需条件时场景保持未完成并返回 `BLOCKED`；不得以低层测试或静态页面观察代替真实链路。
5. 当前 Evidence 必须记录 `SCN-*`、实际选择的能力及原因、显式约束是否满足、revision、环境、URL 或应用、viewport、关键步骤、截图或录像引用、console/page/network 异常、API 或后台状态、清理结果和未验证项。敏感信息不得进入 Evidence。
6. 应用行为失败返回 `FAIL`，保留证据并路由 Investigation / Implement；修复后必须用同一 `SCN-*` 重跑。只有当前真实场景 PASS 才能更新 Spec AC 与 Plan Item。能力、权限、认证或环境不足返回 `BLOCKED`，不伪造闭环。

## 安全与 Human Gate

- 生产环境、敏感账号、权限扩大、Secret、支付、公开提交或其他不可撤回动作继续遵循根 Human Gate。
- 使用已登录个人浏览器或桌面应用时，只操作当前验收需要的最小范围；网站、应用或系统授权缺失时等待用户批准，不自行绕过。
- Harness 可以报告推荐安装或授权步骤，但不得自行修改用户个人全局插件和权限配置。

## 兼容边界

- Codex 可以把 `Browser`、`Chrome` 与 `Computer Use` 映射到上述能力角色；其他 Agent 使用自身等价能力。跨 Agent 合同只验证选择语义、失败边界和 Evidence，不要求同名工具。
- 已有不涉及 UI 的 `SCN-*` 无需补写浏览器或桌面能力；新建或实质更新的真实 UI Scenario 才必须声明交互上下文和显式约束。
- 历史 E2E Evidence 不回填新字段；当前交付只约束后续真实 UI 验收。

## 验收标准

- [x] AC-001：`autogo-e2e-run` 的发现描述能自主匹配前端功能、交互、视觉、响应式和真实用户旅程验收。
- [x] AC-002：显式工具约束不可被静默替代；缺少对应能力、授权或连接时结果为 `BLOCKED`。
- [x] AC-003：纯 Web、外部浏览器上下文、桌面/跨应用和混合场景使用最小充分且 Agent-neutral 的能力选择规则。
- [x] AC-004：Scenario 与 E2E Skill 在运行前预检交互上下文、环境、认证、权限和能力，并禁止以低层测试冒充真实 UI E2E。
- [x] AC-005：Evidence 覆盖实际能力、revision、URL/应用、viewport、视觉与 console/page/network、API/后台、清理；失败修复后重跑同一 `SCN-*`。
- [x] AC-006：严格 Harness 校验、资源测试和 Codex / Claude Code 隔离安装验收能机械阻止上述核心语义漂移。

## 验收证据

| 验收项 | 当前 Evidence |
|---|---|
| AC-001～AC-003 | `autogo-e2e-run` 的 frontmatter、输入、步骤、完成与失败边界已统一；资源语义测试和安装后内容断言 PASS |
| AC-004～AC-005 | Scenario 参考样例、workspace 与 Change Review consumer 已同步；严格校验要求交互能力和显式约束 marker，`go test -count=1 ./internal/resources` PASS |
| AC-006 | `make acceptance` PASS；Codex / Claude Code 均安装 68 个资源，两边严格 Harness 校验均为 `0 errors, 0 warnings` |

完整门禁 `make format-check`、`make test`、`make race`、`make vet`、`make cross-build`、`make acceptance` 与 `git diff --check` 当前均 PASS。
