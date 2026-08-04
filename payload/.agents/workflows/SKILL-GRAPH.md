# Skill Graph

```mermaid
flowchart TD
  U[用户目标] --> H{需要项目最小初始化?}
  H -->|是| HI[harness-init] --> I[change-intake]
  H -->|否| I
  C[/continue] --> WC[work-continue]
  WC --> I
  I --> Q{需要调查?}
  Q -->|是| INV[investigate]
  Q -->|否| S{需要 Spec?}
  INV --> S
  S -->|是| SW[spec-write] --> SR[spec-review]
  SR -->|FAIL| SW
  SR --> D{需要设计?}
  S -->|否| D
  D -->|是| SD[solution-design] --> DR[design-review]
  DR -->|FAIL| SD
  DR --> P{需要 Plan?}
  D -->|否| P
  P -->|是| PW[plan-write] --> PR[plan-review]
  PR -->|FAIL| PW
  PR --> IM[change-implement / tdd]
  P -->|否| IM
  IM --> CR[change-review]
  CR -->|FAIL| IM
  CR --> V{需要 E2E/部署?}
  V -->|E2E| E[e2e-run]
  E -->|FAIL| INV
  E --> G{部署?}
  V -->|否| CL[change-close]
  G -->|否| CL
  G -->|是| DEP[deploy]
  DEP --> CL
  CL --> K{可复用知识?}
  K -->|Bug| B[bug-report]
  K -->|Harness 经验| SRV[session-review]
  K -->|否| DONE[完成]
  B --> DONE
  SRV --> EVO[harness-evolve /evo]
```

`env-manage` 是调查、实现、E2E 和部署可调用的旁路能力；它不拥有项目控制权。Review Skill 默认只读；失败显式返回对应写入 Skill。
