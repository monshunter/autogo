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
从当前仓库和持久制品恢复真实状态，自动选择下一未阻塞动作并继续推进，而不是依赖对话记忆或要求用户切换任务状态。
## 触发条件
- 用户显式调用 autogo-work-continue 或要求继续上次工作
- 会话、Agent、终端或 Worktree 切换
- 记录状态可能与实际代码漂移

## 输入与发现
- Git 分支、Worktree、Diff、未跟踪文件和最近提交
- 根与受影响组件项目指令
- 可选 PROGRESS/WORKGRAPH、Spec、Design、Plan、Journal
- 当前测试、环境和运行结果

## 输出与持久制品
- 恢复后的真实状态与差异说明
- 自动修正的进度、Journal 或可选 Workgraph
- 被选择并实际执行的下一 Skill
- 完成、明确阻塞或 Human Gate 的退出原因

## 副作用与 Human Gate
可在当前风险允许范围内修改代码、文档和 Agent 维护的进度；R3 副作用前停止。

## 执行步骤
1. 确认项目根、分支、Worktree 和当前 Diff
2. 根据实际受影响路径加载项目指令树
3. 读取可用的 Progress/Workgraph 和关联制品；不存在时不强制创建
4. 重新检查代码、测试和环境，将历史记录与当前事实对账
5. 选择最高优先级、依赖已满足的工作；必要时重新 autogo-change-intake
6. 直接持续推进，直到完成、阻塞、风险升级或 Human Gate
7. 退出前写入最小可恢复 Checkpoint

## 验证与完成
- 重复调用不重复创建任务、提交或副作用
- 当前结论以实际代码与当前测试为准
- 没有被旧 Progress 强行绑定到错误下一步
- 退出原因清晰且状态已对账

## 失败、重试与幂等
记录无效时以实际仓库重建最小状态；同一错误重复时停止机械重试并转 autogo-investigate。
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
