# 2026-08-12 交付日志：真实 UI E2E 能力路由与验收闭环

记录类型：delivery

路由：Standard

Objective：`OBJ-007`

Plan：[PLAN-007](../plans/PLAN-007.md)

Session Review：NO_EVOLUTION

## 范围与 Diff 摘要

- 让 `autogo-e2e-run` 在 frontmatter 中自主匹配前端功能、页面/组件交互、视觉、响应式、真实用户旅程和浏览器/桌面 UI 验收。
- 建立显式工具硬约束、Agent-neutral 能力解析、纯 Web/外部浏览器/桌面/混合场景的最小充分选择和 fail-closed 边界。
- 将实际交互能力、选择原因、revision、URL/应用、viewport、console/page/network、API/后台与清理纳入当前 Evidence，并要求修复后重跑同一 `SCN-*`。
- 同步 Change Review、Scenario 参考、workspace、README、产品 Spec、严格校验、资源测试和 Codex / Claude Code 隔离安装验收。

## 关键决定

- 用户显式指定 Chrome、Browser、Computer Use 或等价能力时不得静默替换；能力、权限、认证或连接不足返回 `BLOCKED`。
- 未指定工具时只使用最小充分能力；只有真实跨越 Web 与非浏览器 UI 的场景才组合浏览器控制和桌面 UI 控制。
- 共同 Harness 使用能力角色表达语义，不把 Codex 的插件名固化为 Claude Code 依赖；具体 Agent 在运行时映射自身可用能力。
- 根 graph 已按 Skill `description` 路由局部能力，本次不复制 E2E 选择规则；用户个人全局 Harness 和插件安装不在范围内。

## 实际验证

- `go test -count=1 ./internal/resources`、`make format-check`、`make test`、`make race`、`make vet`、`make cross-build`：PASS。
- `make acceptance`：PASS；Codex / Claude Code 均安装 68 个资源，安装后的语义断言通过。
- 隔离安装后的 Codex / Claude Code 严格 Harness 校验均为 `0 errors, 0 warnings`。
- `git diff --check`：PASS。

## 未验证项与边界

- 本次验证的是 Harness 合同和安装投影，不是具体前端项目，因此没有创建虚假的浏览器 Scenario，也没有操作个人登录态或桌面应用。
- Native-Agent-First 的未来运行选择仍需由具体项目的真实 `SCN-*` Evidence 验收；机械门禁只证明发行合同存在且两种 Agent 投影一致。
- 未修改用户个人全局 Harness，未自动安装插件，未执行 merge、rebase、push 或 PR。

## Session Review

- 计划路径与实际路径一致；先建立 Spec 和 Review，再修改发行合同、consumer 与机械门禁，未发生实现返工。
- 定向测试首次失败来自语法检查生成未登记 `__pycache__`；移除本次生成物并改用不写 `.pyc` 的 AST 检查后，资源测试通过。该问题属于一次性工具副作用，不需要演进 Harness。
- 现有 `description` 路由、Scenario owner、Change Review consumer、安装 acceptance 和 strict close 已覆盖本次需求，没有发现新的可复用流程缺口。
- 结果：`NO_EVOLUTION`。

## 恢复方式

若提交前门禁失败，从 [REVIEW-020](../reviews/REVIEW-020-change.md) 的 Evidence 和 [SPEC-003](../specs/SPEC-003.md) 的 AC 对账失败 owner，修复后重跑对应门禁与 strict delivery trace；不要绕过显式工具或真实 UI Evidence 边界。

## 预期 Commit subject

`feat(harness): route real UI E2E capabilities`
