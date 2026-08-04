package templates

import "autogo/internal/resources/model"

var documentsReviewContent = `---
id: REVIEW-{{ID}}
kind: review
title: "{{TITLE}}"
status: draft
target_id: "{{TARGET_ID}}"
target_revision: "{{TARGET_REVISION}}"
parent_plan: PLAN-{{PLAN_ID}}
child_spec: SPEC-{{SPEC_ID}}
created_at: {{DATE}}
updated_at: {{DATE}}
---

# {{TITLE}}

## Scope

## Verdict

PASS / PASS_WITH_NOTES / FAIL / BLOCKED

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
