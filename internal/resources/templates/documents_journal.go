package templates

import "autogo/internal/resources/model"

var documentsJournalContent = `---
id: JOURNAL-{{ID}}
kind: journal
title: "{{TITLE}}"
status: draft
related_work: null
created_at: {{DATE}}
updated_at: {{DATE}}
---

# {{TITLE}}

## 本次实际完成

## Evidence

## 偏离计划与原因

## 未完成与 Blockers

## 下一恢复点
`

var documentsJournal = model.Asset{
	ID:      "templates/documents/journal.md.tmpl",
	Path:    "templates/documents/journal.md.tmpl",
	Content: model.DecodeRawContent(documentsJournalContent),
	Mode:    model.ModeFile,
}
