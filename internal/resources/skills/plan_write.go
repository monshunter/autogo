package skills

import "autogo/internal/resources/model"

var planWriteContent = `---
name: autogo-plan-write
description: "维护管理子 Spec 的父 Plan，并把目标和设计转换为可执行、可验证、可恢复的步骤；在任务拆解或复杂变更前使用。"
metadata:
  harness-version: "{{AUTOGO_VERSION}}"
  harness-type: "writer"
  risk-ceiling: "R3"
  group: "plan"
  native-agent-first: "true"
---
# autogo-plan-write
## 目标
维护 Progress 中管理一个或多个子 Spec 的父 Plan，把已批准目标、Spec 和设计转换为当前代码库可执行、可验证、可恢复的实施步骤。
## 触发条件
- 任务跨多个文件、组件或阶段
- R2/R3 需要明确顺序、迁移或回滚
- 一次会话难以安全完成

## 输入与发现
- Progress 中当前 Objective、父 Plan、全部子 Spec、依赖和状态
- 已批准 Spec、Design/ADR、当前代码和测试入口
- 风险、依赖、环境、部署和 Human Gate

## 输出与持久制品
- 显式 \u0060managed_specs\u0060、子 Spec 依赖和执行顺序
- 按顺序的实施步骤与受影响路径，每项映射到 Child Spec / Acceptance ID
- 每步的预期结果、验证、失败处理和回滚
- 并行边界、依赖、Checkpoint 和 Done When
- 已更新的 Progress 当前焦点、父子状态和下一 ready Spec

## 副作用与 Human Gate
修改父 Plan 和 Progress；不直接实现代码。

## 执行步骤
1. 从 Progress 读取或复用当前父 Plan，核对它管理的全部子 Spec；无父 Plan 时返回 autogo-change-intake
2. 先确认当前代码事实，避免按过期架构计划
3. 将每个子 Spec 和跨 Spec 依赖登记到 \u0060managed_specs\u0060 与 Plan 子 Spec 表
4. 从子 Spec 验收标准反向拆解最小步骤；每个 Plan Item 标注 Child Spec / Acceptance ID
5. 为每步标注输入、修改范围、预期结果、验证、失败处理和回滚
6. 先处理契约、Migration 和高风险前置条件，只在写入边界独立时并行
7. 详细实施 Checklist 放 Plan，不把 Progress 变成文件级清单；没有 Evidence 前保持未勾选
8. 更新索引和 Progress Stage/Next Action，再进入 autogo-plan-review

## 验证与完成
- 每个步骤都能产生可观察结果
- 每个 Plan Item 追溯到一个受管子 Spec 和具体 AC ID；非行为性步骤明确标注 Plan-level
- 父 Plan 中的受管 Spec 集合与 Progress 一致
- 顺序和依赖无循环
- 测试、迁移、文档、部署和回滚没有断链
- 计划没有超出批准范围

## 失败、重试与幂等
设计不足时回 autogo-solution-design；事实不足时 autogo-investigate；范围或 Plan/Spec 父子关系不清时 autogo-change-intake。
- 重复执行前读取当前文件、Git 和运行状态；不重复创建已存在制品或重复执行已生效副作用。
- 相同失败再次出现时停止机械重试，回到 \u0060autogo-investigate\u0060 或上层设计。
- 状态和文档由 Agent 自动维护，不要求用户执行 Harness CRUD 命令。
`

var planWrite = model.Asset{
	ID:      "skills/autogo-plan-write/SKILL.md",
	Path:    "skills/autogo-plan-write/SKILL.md",
	Content: model.DecodeRawContent(planWriteContent),
	Mode:    model.ModeFile,
}
