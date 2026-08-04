package templates

import "autogo/internal/resources/model"

var projectWORKGRAPHContent = `# Optional: create only for R3, multi-agent, multi-worktree, or genuinely complex DAGs.
# Agent-maintained; never a user-facing CRUD interface.
version: 1
project:
  id: "{{PROJECT_ID}}"
  phase: "{{PHASE}}"
focus: []
items:
  OBJ-001:
    kind: objective
    title: "{{OBJECTIVE}}"
    parent: null
    status: in_progress
    priority: P0
    risk: R2
    depends_on: []
    evidence: []
  PLAN-001:
    kind: plan
    title: "{{PLAN_TITLE}}"
    parent: OBJ-001
    status: in_progress
    priority: P0
    risk: R2
    depends_on: []
    evidence: []
  SPEC-001:
    kind: spec
    title: "{{SPEC_TITLE}}"
    parent: PLAN-001
    status: ready
    priority: P0
    risk: R2
    depends_on: []
    evidence: []
`

var projectWORKGRAPH = model.Asset{
	ID:      "templates/project/WORKGRAPH.yaml.tmpl",
	Path:    "templates/project/WORKGRAPH.yaml.tmpl",
	Content: model.DecodeRawContent(projectWORKGRAPHContent),
	Mode:    model.ModeFile,
}
