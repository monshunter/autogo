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
完成验收、对账、状态和知识闭环，形成可恢复工程检查点；Commit 是结果而不是替代验证。
## 触发条件
- 实现和所需验证完成
- 任务因取消或明确阻塞需要收口
- 准备提交或交付

## 输入与发现
- 验收标准、Diff、测试/运行 Evidence
- Spec/Design/Plan/Review/Progress/Journal
- 剩余问题和范围外发现

## 输出与持久制品
- 完成/阻塞/取消的准确结论
- 已更新的必要 Progress、Journal、Index 和文档状态
- 有意义的 Commit（用户/项目策略允许时）
- 剩余风险、后续候选和恢复点

## 副作用与 Human Gate
修改状态和文档，可创建 Commit；不得未经确认重写共享历史或对外发布。

## 执行步骤
1. 逐项核对验收标准和 Evidence
2. 对账 Spec、Design、Plan、实现、测试、文档和运行状态
3. 仅在 Progress 已启用或当前工作确需持久协调时更新；可选 Workgraph 存在时同步实际状态
4. 记录剩余问题，不把计划内容写成已完成
5. 创建单一工程意图的 Commit，避免混入无关改动
6. 判断是否需要 autogo-bug-report 或 autogo-session-review
7. 向用户汇报结果、证据和未完成项

## 验证与完成
- 没有无 Evidence 的 done
- 状态记录与 Git/测试/运行事实一致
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
