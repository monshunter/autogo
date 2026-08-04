package templates

import "autogo/internal/resources/model"

var documentsOperationContent = `---
id: OPS-{{ID}}
kind: operation
title: "{{TITLE}}"
status: draft
related_work: null
created_at: {{DATE}}
updated_at: {{DATE}}
---

# {{TITLE}}

## 目标环境与范围

## Preflight

## Diff / Dry-run

## Backup / Rollback

## Human Gate

## Execution

## Health / Smoke / Observation

## Evidence
`

var documentsOperation = model.Asset{
	ID:      "templates/documents/operation.md.tmpl",
	Path:    "templates/documents/operation.md.tmpl",
	Content: model.DecodeRawContent(documentsOperationContent),
	Mode:    model.ModeFile,
}
