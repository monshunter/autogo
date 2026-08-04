package templates

import "autogo/internal/resources/model"

var documentsBugContent = `---
id: BUG-{{ID}}
kind: bug
title: "{{TITLE}}"
status: draft
related_work: null
created_at: {{DATE}}
updated_at: {{DATE}}
---

# {{TITLE}}

## 现象与影响

## 时间线与复现

## 根因与促成因素

## 修复

## 验证 Evidence

## 预防与 Evolution Candidate
`

var documentsBug = model.Asset{
	ID:      "templates/documents/bug.md.tmpl",
	Path:    "templates/documents/bug.md.tmpl",
	Content: model.DecodeRawContent(documentsBugContent),
	Mode:    model.ModeFile,
}
