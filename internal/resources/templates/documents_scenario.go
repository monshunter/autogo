package templates

import "autogo/internal/resources/model"

var documentsScenarioContent = `---
id: SCENARIO-{{ID}}
kind: scenario
title: "{{TITLE}}"
status: draft
related_work: null
created_at: {{DATE}}
updated_at: {{DATE}}
---

# {{TITLE}}

## 用户/系统目标

## 前置状态

## Steps

## Expected Results

## Evidence

## Cleanup
`

var documentsScenario = model.Asset{
	ID:      "templates/documents/scenario.md.tmpl",
	Path:    "templates/documents/scenario.md.tmpl",
	Content: model.DecodeRawContent(documentsScenarioContent),
	Mode:    model.ModeFile,
}
