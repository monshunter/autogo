package skills

import "autogo/internal/resources/model"

var e2eRunContent = `---
name: autogo-e2e-run
description: "运行真实用户或系统端到端场景并收集 Evidence；在跨组件、浏览器交互或核心验收需要时使用。"
metadata:
  harness-version: "{{AUTOGO_VERSION}}"
  harness-type: "executor"
  risk-ceiling: "R3"
  group: "verification"
  native-agent-first: "true"
---
# autogo-e2e-run
## 目标
按真实用户或系统场景运行端到端验证，收集 Evidence，并对失败完成调查—修复—重验闭环。
## 触发条件
- R2/R3 核心场景、跨组件或浏览器交互
- 单元/集成测试不足以证明用户价值
- 部署前后 Smoke/E2E

## 输入与发现
- 验收场景、目标环境、测试数据和环境入口
- Progress 中当前父 Plan、子 Spec、待验证 AC/Plan Items 和 Next Action
- 相关 Spec、Plan、风险与恢复要求

## 输出与持久制品
- 场景级 PASS/FAIL/BLOCKED 结果
- 命令、日志、截图/录像引用和关键观察
- 失败根因候选、清理结果和下一路由
- 仅在场景通过后更新的 Spec AC、Plan Checklist 和 Progress Evidence

## 副作用与 Human Gate
可操作测试环境和浏览器；生产环境或破坏性清理按 R3 门禁。

## 执行步骤
1. 从 Progress 确认当前子 Spec、父 Plan 和待验证 AC/Plan Items
2. 选择最小但覆盖核心风险的场景
3. 通过 autogo-env-manage 准备隔离环境和测试数据
4. 确认起始状态，运行场景并记录时间/版本/输入
5. 验证用户可见结果和后台状态
6. PASS 后才勾选对应 AC/Plan Items；FAIL/BLOCKED 保持未完成并记录 Evidence
7. 失败时保留 Evidence，转 autogo-investigate，不盲目重复
8. 测试结束清理临时资源，更新 Scenario/Index 和 Progress Next Action

## 验证与完成
- 场景可复现且与验收标准对应
- Evidence 足以区分应用失败和环境失败
- 未使用伪造截图或仅凭 UI 表象宣称通过
- Spec AC、Plan Items 和 Progress 结论与场景结果一致

## 失败、重试与幂等
环境不可信时 BLOCKED；失败转 autogo-investigate/implement 后必须重新运行。
- 重复执行前读取当前文件、Git 和运行状态；不重复创建已存在制品或重复执行已生效副作用。
- 相同失败再次出现时停止机械重试，回到 \u0060autogo-investigate\u0060 或上层设计。
- 状态和文档由 Agent 自动维护，不要求用户执行 Harness CRUD 命令。
`

var e2eRun = model.Asset{
	ID:      "skills/autogo-e2e-run/SKILL.md",
	Path:    "skills/autogo-e2e-run/SKILL.md",
	Content: model.DecodeRawContent(e2eRunContent),
	Mode:    model.ModeFile,
}
