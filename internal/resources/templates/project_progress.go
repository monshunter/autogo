package templates

import "autogo/internal/resources/model"

var projectPROGRESSContent = `# Project Progress

> Agent-maintained lifecycle source. Every Harness work cycle starts by reconciling this file and ends by writing back actual state, Evidence, and the next ready Spec. Users express goals in natural language; do not require manual task CRUD.

## Current Focus

- Objective:
- Plan:
- Spec:
- Stage:
- Status:
- Risk:
- Next Action:
- Last Reconciled:

## Objectives, Plans, and Child Specs

- [>] OBJ-001 ...
  - [>] PLAN-001 ...
    - [x] SPEC-001 ...
    - [>] SPEC-002 ...
    - [ ] SPEC-003 ...

Status marks: \u0060[ ] queued/ready\u0060, \u0060[>] in_progress\u0060, \u0060[x] verified/closed\u0060, \u0060[!] blocked\u0060, \u0060[-] cancelled/superseded\u0060.

## Plan / Spec Registry

| Plan | Plan Artifact | Child Spec | Delivery Status | Depends On | Spec Artifact | Next Action |
|---|---|---|---|---|---|---|
| PLAN-001 | docs/plans/PLAN-001.md | SPEC-001 | verified | - | docs/specs/SPEC-001.md | - |
| PLAN-001 | docs/plans/PLAN-001.md | SPEC-002 | in_progress | SPEC-001 | docs/specs/SPEC-002.md | ... |

## Cross-Spec Dependencies

- \u0060SPEC-...\u0060 depends on \u0060SPEC-...\u0060

## Blockers / Human Gates

## Recent Evidence

## Deferred or Out-of-scope Findings
`

var projectPROGRESS = model.Asset{
	ID:      "templates/project/PROGRESS.md.tmpl",
	Path:    "templates/project/PROGRESS.md.tmpl",
	Content: model.DecodeRawContent(projectPROGRESSContent),
	Mode:    model.ModeFile,
}
