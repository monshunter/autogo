package templates

import "autogo/internal/resources/model"

var documentsEvolutionContent = `---
id: EVO-{{ID}}
kind: evolution
title: "{{TITLE}}"
status: draft
related_work: null
created_at: {{DATE}}
updated_at: {{DATE}}
---

# {{TITLE}}

## Evidence and Occurrences

## Root Cause

## Proposal

## Affected Rules / Skills / Templates

## Risk and Approval

## Complexity Delta

## Validation and Historical Replay

## Rollback
`

var documentsEvolution = model.Asset{
	ID:      "templates/documents/evolution.md.tmpl",
	Path:    "templates/documents/evolution.md.tmpl",
	Content: model.DecodeRawContent(documentsEvolutionContent),
	Mode:    model.ModeFile,
}
