---
name: autogo-change-implement
description: "Implement code, configuration, migration, tests and necessary documentation within the approved scope; use when Fast admission holds, the Standard Plan Review has passed and there is a claimable Phase Item, or a Change Review FAIL requires Reconcile."
---
# autogo-change-implement
## Objective
Implement code, configuration, Migration and necessary documentation changes within the approved scope. Fast uses a clear lightweight objective; Standard executes only the current Phase Item that has passed Plan Review.
## Inputs and Discovery
- The current route: a Fast lightweight objective, or the Standard Objective, formal Plan and passed Plan Review
- Standard's incomplete Phase Items, related Spec/Design and Change Review findings
- The current code, related project instructions, test entry points and environment state

## Outputs and Persistent Artifacts
- Minimal sufficient implementation and related tests
- A description of the actual changes, the reasons for deviation from the Plan and new findings
- A reviewable Diff and localized verification Evidence
- Spec acceptance items and Phase Items updated in Standard only after the task is actually completed; Fast does not create or update Progress/Plan
- Standard writes to Spec or other fact owners when necessary; Journal is invoked only for cross-session recovery or when explicitly requested by the user

## Side Effects and Human Gate
May modify project files and execute commands permitted by the current risk; production, deletion, permissions and irreversible actions are subject to the Human Gate.

## Execution Steps
1. Confirm the current route; Fast reads the lightweight objective and admission Evidence, Standard locks one incomplete Phase Item from Progress, the formal Plan and Plan Review
2. Confirm the workspace and Diff to avoid overwriting unrelated modifications
3. Standard claims only one incomplete Phase Item at a time; Fast implements only the confirmed minimal scope; prefer TDD, or first establish reproducible verification
4. Modify in small steps, keeping each step runnable or recoverable
5. Modify only the currently approved scope; escalate to Standard immediately when Fast conditions fail, re-run Intake when the Standard objective or authorized scope changes, and update and re-run Plan Review when the Plan changes materially
6. Update contracts, Migration, consumers, tests and documentation in sync
7. Run verification proportionate to the real failure modes; check off the corresponding Phase Item only after the Standard task is actually completed, and update related AC per the Spec rules
8. Do not write to the Plan during implementation; put necessary records into the corresponding fact owner, and update Progress only when an upper-level Plan starts or completes
9. After Fast completes, reconcile against the root contract; after the current delivery increment of Standard completes, enter autogo-change-review; when Review `FAIL`s, fix and re-review

## Verification and Completion
- The Diff corresponds one-to-one with the objective and has no unrelated changes
- Affected tests pass or failures are accurately recorded
- Standard's checked-off Phase Items all match the current actual results; incomplete items stay unchecked
- Fast created no Objective, Plan or Review; Standard's Progress and formal artifacts are consistent with the facts
- No incomplete work is written as complete
- No Human Gate for production, destructive, permission, Secret, billing or irreversible side effects has been crossed

## Failure, Retry and Idempotency
Ordinary failures enter Reconcile and are not automatically rolled back; stop-loss or recovery applies only when real state is damaged or continuing would expand the impact. Retry the same failure only when a new operation can produce new Evidence; otherwise go to autogo-investigate.
- Before repeating execution, read the current files, Git and run state; do not recreate artifacts that already exist or re-execute side effects that have already taken effect.
- When the same failure recurs, stop mechanical retries and return to `autogo-investigate` or the higher-level design.
- State and documentation are maintained by the Agent automatically; users are not required to run Harness CRUD commands.
