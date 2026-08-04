package skills

import "autogo/internal/resources/model"

var changeImplementContent = `---
name: autogo-change-implement
description: "在批准范围内实施代码、配置、迁移、测试和必要文档；在目标与执行路径已经明确时使用。"
metadata:
  harness-version: "{{AUTOGO_VERSION}}"
  harness-type: "executor"
  risk-ceiling: "R3"
  group: "implementation"
  native-agent-first: "true"
---
# autogo-change-implement
## 目标
在已批准范围和计划内实施代码、配置、Migration 与必要文档变更，优先小步、可验证和可逆。
## 触发条件
- Intake/Plan 已给出可执行范围
- 低风险任务可直接从稳定层进入实现
- Review 发现需要修复

## 输入与发现
- Progress 中当前父 Plan、已领取子 Spec、对应 Plan Items 和 Next Action
- Spec/Design/Plan 或明确的轻量目标
- 当前代码、相关项目指令、测试入口和环境状态

## 输出与持久制品
- 最小充分实现与相关测试
- 实际变更说明、偏离 Plan 的原因和新发现
- 可复核 Diff 与局部验证 Evidence
- 仅在验证成立后更新的 Spec 验收项与 Plan Checklist
- 已回写的 Progress/Journal 状态和 Next Action

## 副作用与 Human Gate
可修改项目文件和执行当前风险允许的命令；生产、删除、权限和不可逆动作受 Human Gate。

## 执行步骤
1. 从 Progress 确认当前已领取 Spec、父 Plan 和该 Spec 尚未完成的 Plan Items
2. 确认工作区和 Diff，避免覆盖无关修改
3. 按依赖顺序选择一个未完成 Plan Item；优先按 TDD 或先建立可复现验证
4. 分小步修改，每步保持可运行或可恢复
5. 仅修改当前 Spec 的批准范围；发现范围变化时重新 Intake 并更新父 Plan/子 Spec
6. 同步更新契约、Migration、consumer、测试和文档
7. 运行该 Plan Item 规定的验证并记录 Evidence；验证成功后才勾选对应 Plan Item 和 Spec AC
8. 每个 Checkpoint 回写 Progress 的 Stage、Status、Evidence 和 Next Action
9. 当前 Spec 的实施项完成后进入独立 autogo-change-review；不得提前领取下一 Spec

## 验证与完成
- Diff 与目标一一对应且无无关改动
- 受影响测试通过或失败被准确记录
- 所有已勾选 Plan Items 与 Spec AC 都有当前 Evidence，未验证项保持未完成
- Progress 当前焦点、父 Plan 和子 Spec 与实际执行状态一致
- 没有把未完成工作写成完成
- 高风险副作用尚未越过 Human Gate

## 失败、重试与幂等
同一失败重复时停止机械重试并 autogo-investigate；发现上层假设错误时回对应 Spec/Design/Plan。
- 重复执行前读取当前文件、Git 和运行状态；不重复创建已存在制品或重复执行已生效副作用。
- 相同失败再次出现时停止机械重试，回到 \u0060autogo-investigate\u0060 或上层设计。
- 状态和文档由 Agent 自动维护，不要求用户执行 Harness CRUD 命令。
`

var changeImplement = model.Asset{
	ID:      "skills/autogo-change-implement/SKILL.md",
	Path:    "skills/autogo-change-implement/SKILL.md",
	Content: model.DecodeRawContent(changeImplementContent),
	Mode:    model.ModeFile,
}
