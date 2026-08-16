---
name: autogo-investigate
description: "Locates problems or establishes system facts through reproduction, evidence, and controlled experiments; use when facts or root causes are unknown, when the code is unfamiliar, on Bug, test, or environment failures, spec—implementation drift, recurring failures, or when only investigation is needed and changes have not yet been decided."
---
# autogo-investigate
## Objective
Establish a reviewable problem model, system facts, root-cause candidates, and verification paths before making changes, avoiding coding directly from symptoms or memory.
## Inputs and Discovery
- A user problem for independent read-only investigation, or an investigation Item in a Standard Objective / formal Plan
- User-observed symptoms, logs, errors, related code, and historical changes
- Spec facts and actual runtime state
- Read-only or low-side-effect checks that can be executed safely

## Outputs and Persistent Artifacts
- Confirmed facts, assumptions, ruled-out items, and uncertainties
- The root cause or root-cause candidates ranked by probability
- Minimal reproduction, scope of impact, and recommended next steps
- Spec/Design/Plan supplements or Human Gates that are needed
- The conversational conclusion of an independent read-only investigation, or the investigation conclusion, waiting conditions, and next Skill written to the corresponding fact owner

## Side Effects and Human Gate
Read-only by default. Independent Diagnose-only or unauthorized investigations must not modify the project; environment operations executed to reproduce for an authorized change must be reversible and comply with autogo-env-manage constraints.

## Execution Steps
1. Confirm the invocation mode: independent read-only investigation locks onto the user problem directly; Standard investigation locks onto the current Item from Progress, the formal Plan, the related Spec, or the Review
2. Clarify the problem boundary and the criteria for success
3. Build a data-flow, state, and dependency map from the entry point to the failure point
4. Prefer reproduction; when it cannot be reproduced, collect minimal evidence
5. Rule out candidates one by one with controlled experiments; do not change multiple variables at the same time
6. After locating the root cause, assess impact, risk, the fix, and regression verification
7. Independent read-only investigation delivers findings in the conversation only; Standard writes facts, Evidence, and next steps to the corresponding fact owner, and the Plan only updates whether the task is complete
8. When investigation finds a fix opportunity, check whether write authorization already exists; if not, deliver the findings; if authorized and within the current Objective, return to Reconcile or the corresponding writing Skill; for an independent new result, redo Intake

## Verification and Completion
- Conclusions point to code, logs, commands, or experiments
- Facts and inferences are clearly separated
- The conditions under which it was or was not reproduced are recorded
- The suggested fix targets the root cause rather than only the symptoms
- The current internal investigation item's status and next steps are reconciled with Evidence

## Failure, Retry and Idempotency
When evidence conflicts, keep the conflict and design a new discriminating experiment; when it cannot be reproduced safely, state the uncertainty and recovery conditions without guessing.
- Before repeating, read the current files, Git, and runtime state; do not re-create existing artifacts or re-execute side effects that are already in effect.
- When the same failure recurs, stop mechanical retries and return to `autogo-investigate` or the higher-level design.
- Status and documents are maintained automatically by the Agent; the user is not required to run Harness CRUD commands.
