package skills

import "autogo/internal/resources/model"

var planWriteContent = `---
name: autogo-plan-write
description: "把目标和设计转换为当前代码库可执行、可验证、可恢复的步骤；在复杂或跨阶段变更前使用。"
metadata:
  harness-version: "{{AUTOGO_VERSION}}"
  harness-type: "writer"
  risk-ceiling: "R3"
  group: "plan"
  native-agent-first: "true"
---
# autogo-plan-write
## 目标
把已批准目标和设计转换为当前代码库可执行、可验证、可恢复的变更计划。
## 触发条件
- 任务跨多个文件、组件或阶段
- R2/R3 需要明确顺序、迁移或回滚
- 一次会话难以安全完成

## 输入与发现
- Spec、Design/ADR、当前代码和测试入口
- 风险、依赖、环境、部署和 Human Gate

## 输出与持久制品
- 按顺序的实施步骤与受影响路径
- 每步的预期结果、验证、失败处理和回滚
- 并行边界、依赖、Checkpoint 和 Done When
- 当现有 PROGRESS 已启用或当前工作确需跨阶段协调时，自动更新当前焦点和下一步

## 副作用与 Human Gate
修改 Plan 和必要 Progress；不直接实现代码。

## 执行步骤
1. 先确认当前代码事实，避免按过期架构计划
2. 从验收标准反向拆解最小步骤
3. 为每步标注输入、修改范围、验证和回滚
4. 先处理契约、Migration 和高风险前置条件
5. 只在写入边界独立时并行
6. 详细实现 Checklist 放 Plan，不把全局 Progress 变成文件级清单
7. 更新索引并进入 autogo-plan-review

## 验证与完成
- 每个步骤都能产生可观察结果
- 顺序和依赖无循环
- 测试、迁移、文档、部署和回滚没有断链
- 计划没有超出批准范围

## 失败、重试与幂等
设计不足时回 autogo-solution-design；事实不足时 autogo-investigate；范围不清时 autogo-change-intake。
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
