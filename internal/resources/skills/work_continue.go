package skills

import "autogo/internal/resources/model"

var workContinueContent = `---
name: autogo-work-continue
description: "从 Git、代码、测试和持久制品恢复真实状态并继续工作；在用户要求继续、显式调用 autogo-work-continue 或会话中断后使用。"
metadata:
  harness-version: "{{AUTOGO_VERSION}}"
  harness-type: "orchestrator"
  risk-ceiling: "R3"
  group: "work"
  native-agent-first: "true"
---
# autogo-work-continue
## 目标
以 \u0060PROGRESS.md\u0060 为生命周期入口，从当前仓库和持久制品恢复真实状态，自动领取父 Plan 下一个 ready Spec 并持续推进。
## 触发条件
- 用户显式调用 autogo-work-continue 或要求继续上次工作
- 会话、Agent、终端或 Worktree 切换
- 记录状态可能与实际代码漂移

## 输入与发现
- Git 分支、Worktree、Diff、未跟踪文件和最近提交
- 根与受影响组件项目指令
- 必需的 \u0060PROGRESS.md\u0060；缺失时从用户目标、Plan/Spec、Git 和 Evidence 重建最小状态
- 可选 WORKGRAPH、Spec、Design、Plan、Journal
- 当前测试、环境和运行结果

## 输出与持久制品
- 恢复后的真实状态与差异说明
- 自动修正的 Progress、Journal 或可选 Workgraph
- 被选择并实际执行的下一 Skill
- 完成、明确阻塞或 Human Gate 的退出原因

## 副作用与 Human Gate
可在当前风险允许范围内修改代码、文档和 Agent 维护的进度；R3 副作用前停止。

## 执行步骤
1. 确认项目根、分支、Worktree 和当前 Diff
2. 根据实际受影响路径加载项目指令树
3. 读取 Progress、可选 Workgraph 和关联制品；Progress 缺失或损坏时从当前事实重建 Objective → Plan → Spec
4. 重新检查代码、测试和环境，将历史记录与当前事实对账并回写陈旧状态
5. 从当前父 Plan 选择最高优先级、依赖已满足的一个 ready Spec；必要时重新 autogo-change-intake
6. 执行该 Spec 的最小 Skill 路径；只有 Evidence 成立时才更新 Spec 验收和 Plan Checklist
7. 当前 Spec 收口后回写 Progress 并汇总父 Plan，将依赖已满足的 queued Spec 转为 ready；存在下一 ready Spec 时立即继续
8. 直到全部完成、明确阻塞、风险升级、Human Gate 或用户要求停止才退出
9. 退出前写入 Progress 的最小可恢复 Checkpoint、Next Action 和 Last Reconciled

## 验证与完成
- 重复调用不重复创建任务、提交或副作用
- 当前结论以实际代码与当前测试为准
- 没有被旧 Progress 强行绑定到错误下一步
- 父 Plan、子 Spec、Checklist 和 Evidence 汇总一致
- 退出原因清晰且状态已对账

## 失败、重试与幂等
记录无效时以实际仓库重建最小 Plan/Spec 状态；同一错误重复时停止机械重试并转 autogo-investigate。
- 重复执行前读取当前文件、Git 和运行状态；不重复创建已存在制品或重复执行已生效副作用。
- 相同失败再次出现时停止机械重试，回到 \u0060autogo-investigate\u0060 或上层设计。
- 状态和文档由 Agent 自动维护，不要求用户执行 Harness CRUD 命令。
`

var workContinue = model.Asset{
	ID:      "skills/autogo-work-continue/SKILL.md",
	Path:    "skills/autogo-work-continue/SKILL.md",
	Content: model.DecodeRawContent(workContinueContent),
	Mode:    model.ModeFile,
}
