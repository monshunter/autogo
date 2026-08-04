package templates

import "autogo/internal/resources/model"

var componentInstructionsContent = `---
kind: component-agent-contract
scope: {{SCOPE}}
parent: {{PARENT_INSTRUCTIONS}}
version: 1
last_reviewed: {{DATE}}
---

# {{COMPONENT_NAME}} Agent 契约

> 仅记录相对父级项目指令的领域增量；不得复制父级通用规则。

## 1. 组件职责

## 2. 边界与非目标

## 3. 本地事实源

## 4. 不得破坏的不变量

## 5. 允许与禁止的依赖方向

## 6. 构建、运行与测试入口

## 7. 本地风险升级规则

## 8. 完成标准

## 9. 与其他组件的契约
`

var componentInstructions = model.Asset{
	ID:      "templates/component/{{INSTRUCTIONS_FILE}}.tmpl",
	Path:    "templates/component/{{INSTRUCTIONS_FILE}}.tmpl",
	Content: model.DecodeRawContent(componentInstructionsContent),
	Mode:    model.ModeFile,
}
