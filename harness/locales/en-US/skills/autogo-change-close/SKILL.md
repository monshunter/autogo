---
name: autogo-change-close
description: "Reconcile the actual results, Review, Progress and Git of the Standard Plan, and close and commit once the gates hold; use when preparing to complete the current Plan; Fast does not invoke this Skill."
---
# autogo-change-close
## Objective
Verify the formal Plan against current Evidence, close the completed work and create an atomic Commit when it can be safely isolated; do not check the Harness installation, Skill wording or fixed meta-process artifacts.

## Inputs and Discovery
- The current Objective, status and Plans Checklist in Progress
- The current Plan, Diff, tests, run results and Change Review
- The Spec, Design, Scenario, Operation, Deployment record or Journal actually required by the task
- Remaining issues, out-of-scope findings and the Git working tree

## Outputs and Persistent Artifacts
- An accurate conclusion on whether the current Plan meets the close conditions
- The reconciled Plan, Progress and related fact owners
- A single engineering-intent Commit when it can be safely isolated
- The next incomplete Plan, or the accurate Completed, Waiting, Cancelled status

## Side Effects and Human Gate
Modifies the Plan, Progress and necessary fact owners, and may create a Commit; must not rewrite shared history, push, publish or perform out-of-scope actions without confirmation.

## Execution Steps
1. Lock the current Plan from Progress and check each Phase Item, formal artifact, implementation, test, environment and Git one by one
2. Confirm that the Change Review, E2E or post-deployment verification actually required by the task has passed; on failure return to the corresponding owner for Reconcile
3. Check off only the Phase Items that are complete and have current Evidence; do not write execution logs into the Plan
4. Only after all Phase Items are complete, check off the current Plan as `[x]` in Progress and re-summarize the Objective
5. Journal, Session Review or Harness Evolution is handled by the corresponding Skill only when the current task genuinely has recovery, retrospective or evolution value; it is not a precondition for closing
6. Check the Diff against the authorized scope; create an atomic Commit when it can be safely isolated, without mixing in unrelated changes
7. When the current Objective still has incomplete Plans, immediately select the next one and run Plan Review; do not misreport a single Plan completion as Objective completion
8. After all Plans are complete, summarize the Objective as `Completed` and deliver the Completed brief
9. When a Human Gate or a real Blocker exists, do not check off the current Plan and keep the Objective as `In Progress`; write the wait reason and recovery conditions into the fact owner that produced the wait, and write a handoff Journal when cross-session recovery has value
10. When the user explicitly cancels, record existing assets, incomplete facts and cleanup status, then remove the Objective from active Progress; write a cancel Journal when the cancellation context needs long-term preservation

## Verification and Completion
- The Plan, Progress, Git and current Evidence are consistent; no incomplete work is marked as complete
- The Review, tests and run verification required by the current task hold
- The Harness's own integrity, fixed Skill wording and non-essential process artifacts do not constitute close conditions
- The Commit keeps a single engineering intent, or clearly states why it cannot be safely committed

## Failure, Retry and Idempotency
Insufficient acceptance returns to the corresponding Implement, Review, E2E or deployment owner for Reconcile; when a consistent state cannot be restored, enter `Waiting` and do not force a close.
- Before repeating execution, read the current files, Git and run state; do not recreate artifacts that already exist or re-execute side effects that have already taken effect.
- When the same failure recurs, stop mechanical retries and return to `autogo-investigate` or the higher-level design.
- State and documentation are maintained by the Agent automatically; users are not required to run Harness CRUD commands.
