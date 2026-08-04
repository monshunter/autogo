package templates

import "autogo/internal/resources/model"

var documentsPlanContent = `---
id: PLAN-{{ID}}
kind: plan
title: "{{TITLE}}"
status: draft
related_work: null
created_at: {{DATE}}
updated_at: {{DATE}}
---

# {{TITLE}}

## 目标与范围

## 前置条件

## 受影响组件与文件

## 执行步骤

## 验证

## 风险、Human Gate 与回滚

## Checklist
`

var documentsPlan = model.Asset{
	ID:      "templates/documents/plan.md.tmpl",
	Path:    "templates/documents/plan.md.tmpl",
	Content: model.DecodeRawContent(documentsPlanContent),
	Mode:    model.ModeFile,
}
