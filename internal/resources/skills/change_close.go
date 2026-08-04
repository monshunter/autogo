package skills

import "autogo/internal/resources/model"

var changeCloseContent = `---
name: autogo-change-close
description: "对账验收、Evidence、进度、Journal 和 Commit，形成可恢复检查点；在变更准备完成或收口时使用。"
metadata:
  harness-version: "{{AUTOGO_VERSION}}"
  harness-type: "lifecycle"
  risk-ceiling: "R3"
  group: "lifecycle"
  native-agent-first: "true"
---
# autogo-change-close
## 目标
关闭 Progress 中当前子 Spec，按子项汇总父 Plan 和 Objective，再选择下一 ready Spec 继续；形成可恢复工程检查点，Commit 是结果而不是替代验证。
## 触发条件
- 实现和所需验证完成
- 任务因取消或明确阻塞需要收口
- 准备提交或交付

## 输入与发现
- Progress 中当前 Objective、父 Plan、子 Spec、依赖、Stage 和 Next Action
- 验收标准、Plan Checklist、Diff、测试/运行 Evidence
- Spec/Design/Plan/Review/Journal
- 剩余问题和范围外发现

## 输出与持久制品
- 当前 Spec 完成/阻塞/取消的准确结论
- 已汇总的父 Plan/Objective 与已更新的 Progress、Journal、Index 和文档状态
- 有意义的 Commit（用户/项目策略允许时）
- 下一 ready Spec，或全部完成、阻塞、Human Gate、风险升级的退出原因

## 副作用与 Human Gate
修改状态和文档，可创建 Commit；不得未经确认重写共享历史或对外发布。

## 执行步骤
1. 从 Progress 锁定当前子 Spec 和父 Plan，逐项核对 Spec AC、Plan Checklist 与 Evidence
2. 对账 Spec、Design、Plan、实现、测试、文档和运行状态；未验证项保持未勾选
3. 只有全部 AC 和相关 Plan Items 有当前 Evidence 时将 Spec 标记 verified；阻塞/取消必须记录理由
4. 根据全部子 Spec 和 Plan-level Checklist 汇总父 Plan；只有未取消子 Spec 全部 verified 才将 Plan 标记 closed
5. 根据全部 Plan 汇总 Objective，并同步 Progress、可选 Workgraph、Journal、Index 和文档状态
6. 记录剩余问题，不把计划内容写成已完成
7. 创建单一工程意图的 Commit，避免混入无关改动
8. 判断是否需要 autogo-bug-report 或 autogo-session-review
9. 将依赖已满足的 queued Spec 转为 ready，从 Progress 选择下一 ready Spec 并继续对应 Skill；若没有则记录明确退出原因
10. 向用户汇报结果、证据、下一项或未完成项

## 验证与完成
- 没有无 Evidence 的 done
- 状态记录与 Git/测试/运行事实一致
- Spec → Plan → Objective 的状态严格由子项汇总，不主观跳级
- Close 后已继续下一 ready Spec，或有明确且已持久化的退出原因
- Commit 可作为恢复检查点
- 范围外发现未被悄悄吞掉或扩张

## 失败、重试与幂等
验收不足返回对应 Implement/Review/E2E；无法恢复一致状态时 BLOCKED 而非强行 Close。
- 重复执行前读取当前文件、Git 和运行状态；不重复创建已存在制品或重复执行已生效副作用。
- 相同失败再次出现时停止机械重试，回到 \u0060autogo-investigate\u0060 或上层设计。
- 状态和文档由 Agent 自动维护，不要求用户执行 Harness CRUD 命令。
`

var changeClose = model.Asset{
	ID:      "skills/autogo-change-close/SKILL.md",
	Path:    "skills/autogo-change-close/SKILL.md",
	Content: model.DecodeRawContent(changeCloseContent),
	Mode:    model.ModeFile,
}
