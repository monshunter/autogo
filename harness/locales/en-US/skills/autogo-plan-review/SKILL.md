---
name: autogo-plan-review
description: "Read-only review of whether a Plan's Phases and Items are simple, ordered, atomic, and cover the Objective; use after a formal Plan is created or materially adjusted, before entering execution, or when granularity proves unsuitable during execution."
---
# autogo-plan-review
## Objective
Read-only review of whether the formal Plan is a simple, executable Phase Checklist that covers the current Objective and real risks.
## Inputs and Discovery
- Current Objective and Plan in Progress
- The Plan, relevant formal artifacts, current code facts, and approved scope

## Outputs and Persistent Artifacts
- PASS / PASS_WITH_NOTES / FAIL / BLOCKED
- Findings such as missing tasks, wrong ordering, overly coarse granularity, or implementation detail
- Revision suggestions, next routing, and the Review record

## Side Effects and Human Gate
Reads the Plan under review by default; may write only the Review record.

## Execution Steps
1. Check that the Plan is a single document whose body is the Objective, scope, and an ordered Phase Checklist
2. Check that each Phase expresses only one small objective with a clear boundary
3. Check that each Item can be picked up, executed, and checked off in one pass, and that implementation steps, file lists, or verification logs are not treated as tasks
4. Check that the Phase order is sound and covers the current approved Objective without scope expansion
5. Check that the Spec, Design, migration, E2E, or deployment work the task actually needs lands in an appropriate Phase; no fixed artifact matrix is required
6. Check that links to relevant formal artifacts are placed in the corresponding Phase without copying body text or status tables; boundaries that can be independently verified, committed, or deferred should be split into separate Plans
7. Check that the Plan does not introduce a separate Checklist, execution process, verification records, or extra status fields
8. Only record findings; do not implicitly modify the Plan. Write the Verdict and the next stage into the Review artifact
9. Only `PASS` or a continuable `PASS_WITH_NOTES` permits executing the first Item; after a material adjustment to the Objective, scope, Phases, order, or acceptance coverage, review again

## Verification and Completion
- Another Agent can continue directly from the next unchecked Item
- Phase and Item granularity is small and clear, with no vague stages or micro implementation steps
- All Items serve the Plan's Objective, and no status owner is duplicated
- A Review PASS does not mean the Checklist has been executed, nor does it update Progress
- Review conclusions constrain only the current Plan; the Harness itself is not mechanically reviewed through fixed copy or unrelated artifacts

## Failure, Retry and Idempotency
Plan issues return to autogo-plan-write and are re-reviewed after revision; upper-level Objective, design, or spec issues return to the corresponding Skill. `FAIL` does not close the Plan or trigger an ordinary rollback.
- Read the current Plan before re-reviewing; conclusions apply only to the current content.
- Status and documents are maintained automatically by the Agent; the user is not required to run Harness CRUD commands.
