---
name: autogo-harness-evolve
description: "Propose a controlled Harness Evolution Proposal based on repeated evidence, and verify and apply it after authorization; use when the user explicitly invokes it, a process defect recurs, a single high-severity incident occurs, or rule conflicts, Skill overlap and deterministic automation opportunities appear."
---
# autogo-harness-evolve
## Objective
Evolve the Harness in a controlled way with Proposal, complexity budget, regression and rollback, based on repeated failures and retrospective evidence; do not directly modify governance by default.
## Inputs and Discovery
- User feedback, Bug Report, historical Evidence and clear retrospective conclusions
- The existing project instructions, Skills, templates and resources bundled inside Skills
- The self-protection kernel and user objectives

## Outputs and Persistent Artifacts
- Observation / Candidate / Evolution Proposal
- Root cause, minimal change, impact surface, risk, verification, rollback and complexity Delta
- Application results after approval and historical scenario replay

## Side Effects and Human Gate
Without project write authorization, only report the Observation or Proposal in conversation and do not write files. Persist the Proposal only after obtaining the corresponding docs write authorization; Apply may modify Harness files, but the governance core must be approved by the user.

## Execution Steps
1. Aggregate the repeated evidence and distinguish occasional problems from systemic defects
2. Prefer deleting rules, merging Skills, reducing state or converting to deterministic checks
3. Form a minimal Proposal listing the added/removed rules and changes in user involvement
4. Protect truthfulness, risk, Human Gate, Evidence, irreversible rules and the evolution approval itself
5. Request user approval for root governance, risk model and personal global Harness changes
6. After approval, apply in small steps and run the tests or scenario replays that directly correspond to the real failure modes of this change; do not install Harness self-check capabilities into the target project
7. On failure, roll back and record; after success, Promote

## Verification and Completion
- The Proposal has repeated evidence or a high-severity justification
- The net complexity change is visible and conforms to Occam's razor
- No second control plane or user CRUD is established
- Regression passes and can be rolled back

## Failure, Retry and Idempotency
Downgrade to Observation when evidence is insufficient; do not Apply what cannot be verified; roll back when a new rule triggers a bigger conflict.
- Before repeating execution, read the current files, Git and run state; do not recreate artifacts that already exist or re-execute side effects that have already taken effect.
- When the same failure recurs, stop mechanical retries and return to `autogo-investigate` or the higher-level design.
- State and documentation are maintained by the Agent automatically; users are not required to run Harness CRUD commands.
