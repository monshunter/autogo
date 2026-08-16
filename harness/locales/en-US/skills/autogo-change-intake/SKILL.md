---
name: autogo-change-intake
description: "Establish or adjust the Objective, formal Plan and execution boundary for an authorized change already judged as Standard; use on first write, a new independent delivery, a material change to the objective or scope, or when re-routing is needed after recovery; pure answers, Review-only, Diagnose-only and unauthorized investigation do not trigger it, and Fast does not invoke this Skill."
---
# autogo-change-intake
## Objective
Establish a recoverable entry point for an authorized change that the root contract has already judged as Standard: reconcile one Objective, immediately create at least one formal Plan, and route to Plan Review before the first Phase Item executes.
## Inputs and Discovery
- The user objective, constraints, non-goals and success criteria
- The project instruction chain of the root and all affected components
- The Objective blocks, the Objective three-state and the embedded Plans Checklist in `PROGRESS.md`
- The existing code, tests, run state and related formal artifacts

## Outputs and Persistent Artifacts
- The created or reconciled Objective, authorized scope, non-goals, success criteria and system invariants
- A Plans Checklist with names and paths in `PROGRESS.md`
- At least one formal `PLAN-<number>.md` using a Phase Checklist
- The necessary risk control directions, localized Skill paths, verification scope and Human Gate
- The fact owners and localized capability entry points required by the current task; the first Phase Item is not executed before Review passes

## Side Effects and Human Gate
May create or update necessary documentation and progress; must not execute production, deletion, permission or irreversible side effects during the Intake phase.

## Execution Steps
1. Confirm that the request has write authorization and has entered Standard; otherwise return to the root contract, and do not implicitly upgrade read-only requests or Fast
2. Read the project instructions, Git, working tree, `PROGRESS.md`, code, tests, environment and related formal artifacts; confirm or establish an independent semantic branch
3. Clarify the Objective, authorized scope, non-goals, success criteria and necessary system invariants with current facts; prepare a Human Gate brief when they cannot be inferred and would change product semantics or have major side effects
4. When an incomplete Objective exists for the same result, reconcile and reuse it; create a new Objective only for an independent delivery result
5. Confirm from the current code, tests and formal artifacts which fact owners the task needs to update; do not mechanically create a Spec, Design or other documents for formal completeness
6. Immediately create at least one formal Plan and write the name and path link into Progress; do not pre-create future placeholder Plans
7. Invoke autogo-plan-write to write the current Plan as objective, scope and an ordered Phase Checklist; unknown implementation must not be prefilled as fact
8. Select the necessary localized capabilities such as Investigation, Spec, Design, TDD, E2E, Deploy from the actual risk signals, without duplicating their trigger details
9. Summarize the Objective as `In Progress` and invoke autogo-plan-review before the first Phase Item
10. When Plan Review `FAIL`s, revise the corresponding owner and re-review; return to the execution Skill only after `PASS` or a continuable `PASS_WITH_NOTES`
11. Re-run Intake when the objective, scope or success criteria change; update the Plan and re-run Plan Review when only Phase, ordering or acceptance coverage is affected

## Verification and Completion
- The request indeed has write authorization and the Standard route holds
- The success criteria can be verified by current tests or run results
- Each Plan is embedded in exactly one Objective, and the Objective status is strictly summarized from its Plans Checklist
- The current Objective has at least one formal Plan, and Plan Review has passed before execution
- The fact owners actually required by the task are confirmed; no valueless artifacts are created for process completeness
- All affected component instructions are loaded
- No Objective, Plan or Review is created for read-only requests or Fast

## Failure, Retry and Idempotency
Route to autogo-investigate first when facts are insufficient; when multiple reasonable interpretations of product semantics exist, complete the safe preparation first, then submit a decision-ready Human Gate brief.
- Before repeating execution, read the current files, Git and run state; do not recreate artifacts that already exist or re-execute side effects that have already taken effect.
- When the same failure recurs, stop mechanical retries and return to `autogo-investigate` or the higher-level design.
- State and documentation are maintained by the Agent automatically; users are not required to run Harness CRUD commands.
