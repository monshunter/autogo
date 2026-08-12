# REVIEW-020：真实 UI E2E 能力路由 Change Review

## 审查对象

- Objective：`OBJ-007`
- 父 Plan：[PLAN-007](../plans/PLAN-007.md)
- 行为合同：[SPEC-003](../specs/SPEC-003.md)
- revision：当前未提交 Diff

## 审查范围

审查 E2E Skill、Change Review consumer、Scenario 参考与 workspace、产品文档、严格结构校验、资源测试和 Codex / Claude Code 隔离安装投影是否共同满足 `SPEC-003`，并检查是否错误要求每次同时使用 Chrome 与 Computer Use，或允许显式工具静默 fallback。

## 结论

PASS

## Contract decision 对账

Plan Review 的 `CREATE` 正确。`SPEC-003` 唯一父 Plan 为 `PLAN-007`，并拥有真实 UI 验收触发、能力角色、显式工具约束、失败关闭、Evidence 与兼容边界；没有借用其他 Plan 的 Spec。

## 发现

- `autogo-e2e-run` frontmatter 已覆盖前端功能、交互、视觉、响应式、真实用户旅程以及浏览器/桌面 UI，能够在 Skill 加载前参与自主匹配。
- 正文先解析当前 Agent 能力和显式工具约束，再按纯 Web、外部浏览器上下文、桌面/跨应用或混合场景选择最小充分能力；没有把 Codex 插件名变成 Claude Code 的硬依赖，也没有要求机械调用两类能力。
- 用户指定 Chrome、Browser、Computer Use 或等价能力时不可替代；能力、连接、权限、认证或环境不足返回 `BLOCKED` 和恢复条件，不会以单元/集成测试或静态截图伪造真实 E2E PASS。
- Scenario 保存稳定需求与交互约束，当前 Evidence 保存实际能力、选择原因、revision、URL/应用、viewport、console/page/network、API/后台和清理；Change Review 会检查二者一致性。
- 当前变更修订的是 Harness 合同与安装资源，不是前端产品功能，因此不创建虚假的浏览器 `SCN-*`；Codex / Claude Code 隔离安装和真实严格 validator 是本次运行验证 owner。
- 根合同已经通过 Skill frontmatter `description` 动态选择 E2E 等局部能力，本次无需复制选择规则到根 graph。
- 未修改用户个人全局 Harness，未安装插件，未扩大权限，也未执行 merge、rebase、push 或 PR。

## 验证

- `go test -count=1 ./internal/resources`：PASS
- `make format-check`：PASS
- `make test`：PASS
- `make race`：PASS
- `make vet`：PASS
- `make cross-build`：PASS
- `make acceptance`：PASS；Codex / Claude Code 均安装 68 个资源，严格 Harness 校验均为 `0 errors, 0 warnings`
- `git diff --check`：PASS

## 剩余风险与边界

- Native-Agent-First Harness 通过 Skill 发现描述和执行合同约束运行时选择，机械门禁能验证安装后的合同存在与一致性，但不能把未来每次模型决策转换为确定性调度器；具体项目仍以真实 `SCN-*` Evidence 判断是否执行正确。
- 本次没有使用个人已登录浏览器或桌面应用，也没有验证任何特定插件的账号可用性；这些条件必须在具体 E2E Scenario 运行前预检。

## 下一路由

执行 autogo-session-review；若无新的可复用 Harness 演进，写入当前 Standard delivery Journal，运行 strict trace 后关闭 `PLAN-007`。
