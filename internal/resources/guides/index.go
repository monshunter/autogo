package guides

import "autogo/internal/resources/model"

var indexContent = `# Skill Index

- [\u0060autogo-change-intake\u0060](skills/autogo-change-intake/SKILL.md)
- [\u0060autogo-work-continue\u0060](skills/autogo-work-continue/SKILL.md)
- [\u0060autogo-investigate\u0060](skills/autogo-investigate/SKILL.md)
- [\u0060autogo-spec-write\u0060](skills/autogo-spec-write/SKILL.md)
- [\u0060autogo-spec-review\u0060](skills/autogo-spec-review/SKILL.md)
- [\u0060autogo-solution-design\u0060](skills/autogo-solution-design/SKILL.md)
- [\u0060autogo-design-review\u0060](skills/autogo-design-review/SKILL.md)
- [\u0060autogo-plan-write\u0060](skills/autogo-plan-write/SKILL.md)
- [\u0060autogo-plan-review\u0060](skills/autogo-plan-review/SKILL.md)
- [\u0060autogo-change-implement\u0060](skills/autogo-change-implement/SKILL.md)
- [\u0060autogo-tdd\u0060](skills/autogo-tdd/SKILL.md)
- [\u0060autogo-change-review\u0060](skills/autogo-change-review/SKILL.md)
- [\u0060autogo-e2e-run\u0060](skills/autogo-e2e-run/SKILL.md)
- [\u0060autogo-env-manage\u0060](skills/autogo-env-manage/SKILL.md)
- [\u0060autogo-deploy\u0060](skills/autogo-deploy/SKILL.md)
- [\u0060autogo-change-close\u0060](skills/autogo-change-close/SKILL.md)
- [\u0060autogo-bug-report\u0060](skills/autogo-bug-report/SKILL.md)
- [\u0060autogo-session-review\u0060](skills/autogo-session-review/SKILL.md)
- [\u0060autogo-harness-init\u0060](skills/autogo-harness-init/SKILL.md)
- [\u0060autogo-harness-evolve\u0060](skills/autogo-harness-evolve/SKILL.md)
`

var index = model.Asset{
	ID:      "INDEX.md",
	Path:    "INDEX.md",
	Content: model.DecodeRawContent(indexContent),
	Mode:    model.ModeFile,
}
