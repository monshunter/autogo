package workflows

import "autogo/internal/resources/model"

var skillGraphContent = `# Skill Graph

\u0060\u0060\u0060mermaid
flowchart TD
  U[用户目标] --> H{需要项目最小初始化?}
  H -->|是| HI[autogo-harness-init] --> I[autogo-change-intake]
  H -->|否| I
  C[用户要求恢复或继续] --> WC[autogo-work-continue]
  WC --> I
  I --> Q{需要调查?}
  Q -->|是| INV[autogo-investigate]
  Q -->|否| S{需要 Spec?}
  INV --> S
  S -->|是| SW[autogo-spec-write] --> SR[autogo-spec-review]
  SR -->|FAIL| SW
  SR --> D{需要设计?}
  S -->|否| D
  D -->|是| SD[autogo-solution-design] --> DR[autogo-design-review]
  DR -->|FAIL| SD
  DR --> P{需要 Plan?}
  D -->|否| P
  P -->|是| PW[autogo-plan-write] --> PR[autogo-plan-review]
  PR -->|FAIL| PW
  PR --> IM[autogo-change-implement / autogo-tdd]
  P -->|否| IM
  IM --> CR[autogo-change-review]
  CR -->|FAIL| IM
  CR --> V{需要 E2E/部署?}
  V -->|E2E| E[autogo-e2e-run]
  E -->|FAIL| INV
  E --> G{部署?}
  V -->|否| CL[autogo-change-close]
  G -->|否| CL
  G -->|是| DEP[autogo-deploy]
  DEP --> CL
  CL --> K{可复用知识?}
  K -->|Bug| B[autogo-bug-report]
  K -->|Harness 经验| SRV[autogo-session-review]
  K -->|否| DONE[完成]
  B --> DONE
  SRV --> EVO[autogo-harness-evolve]
\u0060\u0060\u0060

\u0060autogo-env-manage\u0060 是调查、实现、E2E 和部署可调用的旁路能力；它不拥有项目控制权。Review Skill 默认只读；失败显式返回对应写入 Skill。
`

var skillGraph = model.Asset{
	ID:      "workflows/SKILL-GRAPH.md",
	Path:    "workflows/SKILL-GRAPH.md",
	Content: model.DecodeRawContent(skillGraphContent),
	Mode:    model.ModeFile,
}
