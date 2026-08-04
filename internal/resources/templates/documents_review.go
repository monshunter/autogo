package templates

import "autogo/internal/resources/model"

var documentsReviewContent = `---
id: REVIEW-{{ID}}
kind: review
title: "{{TITLE}}"
status: draft
related_work: null
created_at: {{DATE}}
updated_at: {{DATE}}
---

# {{TITLE}}

## Scope

## Verdict

## Findings

## Missing Evidence

## Required Follow-up
`

var documentsReview = model.Asset{
	ID:      "templates/documents/review.md.tmpl",
	Path:    "templates/documents/review.md.tmpl",
	Content: model.DecodeRawContent(documentsReviewContent),
	Mode:    model.ModeFile,
}
