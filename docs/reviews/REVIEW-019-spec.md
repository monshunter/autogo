# REVIEW-019：真实 UI E2E 能力路由 Spec Review

## 审查对象

- Objective：`OBJ-007`
- 父 Plan：[PLAN-007](../plans/PLAN-007.md)
- Spec：[SPEC-003](../specs/SPEC-003.md)
- revision：`docs/specs/SPEC-003.md` 初始版本

## 审查范围

审查真实 UI E2E 的触发信号、能力角色、显式约束、失败关闭、证据要求、安全边界和跨 Agent 兼容性是否一致、完整且可机械验证。

## 结论

PASS

## 发现

- 合同用浏览器控制、外部浏览器上下文和桌面 UI 控制三个能力角色表达共同语义，`Chrome`、`Browser`、`Computer Use` 仅为实例，不形成 Codex-only 依赖。
- 显式工具约束优先于自主选择；不可用时 `BLOCKED`，避免静默 fallback 改变用户要求。
- 未指定工具时使用最小充分能力，只有真实跨 Web 与非浏览器 UI 的场景才组合能力，不要求机械调用全部插件。
- 预检、Evidence 与失败重验字段足以区分应用失败、能力或环境阻塞和真实 PASS。
- 非目标与 Human Gate 明确禁止自动安装插件、扩大权限、泄露敏感信息或用低层测试替代真实 E2E。
- AC-001 至 AC-006 均可由 Skill 内容、Scenario 参考、结构校验、资源测试和隔离安装验收独立验证。

## 下一路由

进入 `autogo-change-implement`，按通过 Review 的 `PLAN-007` 逐项修订发行合同与机械门禁。
