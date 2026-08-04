package templates

import "autogo/internal/resources/model"

var projectPROGRESSContent = `# Project Progress

> Agent-maintained project view. Users express goals in natural language; do not require manual task CRUD.

## Current Focus

- Objective:
- Workstream:
- Change:
- Status:
- Risk:
- Next Action:
- Last Reconciled:

## Objectives and Workstreams

- [ ] OBJ-001 ...
  - [ ] WS-001 ...
    - [>] CHG-001 ...

## Cross-task Dependencies

- \u0060CHG-...\u0060 depends on \u0060CHG-...\u0060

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
