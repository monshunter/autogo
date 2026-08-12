# PLAN-007：建立真实 UI E2E 能力路由与验收闭环

## 目标与范围

让 Harness 在前端功能验收、页面交互、视觉与响应式验证等场景中自主识别真实 UI E2E 的必要性，并根据显式工具约束、目标界面、登录上下文和当前可用能力选择浏览器控制或桌面 UI 控制能力，完成运行、取证、失败修复与同场景重验闭环。

范围包括行为合同、E2E 与 Change Review Skills、Scenario 参考样例和 workspace、产品文档、结构校验、资源测试与 Codex / Claude Code 隔离安装验收；不修改用户个人全局 Harness，不自动安装插件，不把特定 Agent 的插件名固化为跨 Agent 依赖，也不执行 merge、rebase、push 或 PR。

## Phase 1：建立真实 UI 验收合同

关联：[SPEC-003：真实 UI E2E 能力路由与验收合同](../specs/SPEC-003.md) / AC-001 至 AC-006

- [x] 1.1 明确触发信号、选择优先级、显式约束和失败关闭边界
- [x] 1.2 完成行为合同的一致性与可测试性审查

## Phase 2：修订能力路由与证据 owner

- [x] 2.1 使场景执行与 Change Review 使用同一能力选择和闭环语义
- [x] 2.2 使 Scenario、workspace 与产品文档保存一致的需求和证据边界

## Phase 3：建立机械回归门禁

- [x] 3.1 更新严格结构校验、资源测试和隔离安装验收
- [x] 3.2 验证 Codex 与 Claude Code 安装投影具备等价的 Agent-neutral 合同

## Phase 4：验证与收口

- [x] 4.1 运行定向与完整门禁并 Reconcile 不一致
- [x] 4.2 完成 Change Review、Session Review、Journal、Progress 与 Git 提交前对账
