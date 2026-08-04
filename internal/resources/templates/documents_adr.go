package templates

import "autogo/internal/resources/model"

var documentsAdrContent = `---
id: ADR-{{ID}}
kind: adr
title: "{{TITLE}}"
status: draft
related_work: null
created_at: {{DATE}}
updated_at: {{DATE}}
---

# {{TITLE}}

## Context

## Decision

## Alternatives

## Consequences

## Validation / Revisit Conditions
`

var documentsAdr = model.Asset{
	ID:      "templates/documents/adr.md.tmpl",
	Path:    "templates/documents/adr.md.tmpl",
	Content: model.DecodeRawContent(documentsAdrContent),
	Mode:    model.ModeFile,
}
