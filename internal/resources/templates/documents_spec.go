package templates

import "autogo/internal/resources/model"

var documentsSpecContent = `---
id: SPEC-{{ID}}
kind: spec
title: "{{TITLE}}"
status: draft
parent_plan: PLAN-{{PLAN_ID}}
created_at: {{DATE}}
updated_at: {{DATE}}
---

# {{TITLE}}

## 背景与目标

## 用户与场景

## 范围

## 非目标

## 行为规范

## 异常与边界

## 约束与兼容性

## 验收标准

- [ ] AC-001 ...

## 验收 Evidence

| Acceptance | Status | Evidence |
|---|---|---|
| AC-001 | pending | - |

## 假设与开放问题
`

var documentsSpec = model.Asset{
	ID:      "templates/documents/spec.md.tmpl",
	Path:    "templates/documents/spec.md.tmpl",
	Content: model.DecodeRawContent(documentsSpecContent),
	Mode:    model.ModeFile,
}
