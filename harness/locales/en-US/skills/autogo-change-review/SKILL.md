---
name: autogo-change-review
description: "Review the correctness, compatibility, tests and scope of a Standard change in a fresh context; use after the implementation or fix passes targeted verification and before commit or deployment; standalone Review-only may also use it, but the project state is fully read-only."
---
# autogo-change-review
## Objective
In a fresh context, review the whole change read-only against the Spec/Design/Plan for consistency, completeness, correctness and risk.
## Inputs and Discovery
- Standard reads the current Objective and Plan from Progress; the current Phase Item and related Spec are read from the formal artifacts
- standalone Review-only reads only the user-specified objects, scope and current Evidence
- The complete Diff of the current scope, related specifications, designs, plans, tests and run Evidence
- The project instructions of all affected components

## Outputs and Persistent Artifacts
- PASS / PASS_WITH_NOTES / FAIL / BLOCKED
- correctness, security, compatibility, test and scope findings ordered by severity
- Missing Evidence and the next fix route
- The conclusion and next route written into the Review artifact in Standard; standalone Review-only only reports to the user

## Side Effects and Human Gate
The reviewed object is always read-only. Standard may write Review documents, but not internal Progress details; for a standalone Review-only request such as "only review" or "do not modify", the project state is also fully read-only and no artifact is created or updated.

## Execution Steps
1. Standard confirms the current upper-level Plan from Progress, then locks the scope from the completed Phase Items and related Spec; standalone Review-only reviews directly per the user's scope
2. Read the objective and acceptance first, then review the Diff
3. Check all producer/consumer, interface, data and state chains
4. Check exceptions, concurrency, security, resources and compatibility
5. Check whether the Spec, Design, migration, Scenario or deployment record actually required by the task is consistent with the current Diff; do not require a fixed artifact matrix
6. Check whether the tests genuinely cover the current objective, completed Phase Items and regression risk; when a real UI or cross-component chain is required, check the actual interaction capability, environment and result Evidence
7. Check for unrelated changes, over-engineering, Scenario/Operation confusion and documentation drift
8. Record only the findings directly related to the correctness, risk and acceptance of the current change; do not check the Harness installation, fixed Skill wording or unrelated process artifacts. On failure, return to the corresponding owner for Reconcile, fix and verify, then re-review; do not automatically roll back on ordinary failures
9. Standard writes the Verdict, missing Evidence and next route into the Review; standalone Review-only only reports. The Plan is updated only for whether the task is complete; a PASS does not automatically check off the upper-level Plan in Progress

## Verification and Completion
- Every finding has a location, evidence, impact and suggestion
- Conclusions do not rely on the author's self-description
- The Review covers the actually affected formal artifacts, completed Phase Items and acceptance items
- Real UI E2E is not replaced by lower-level tests or static screenshots; Evidence covers the visible results, console/page/network and API/backend boundaries
- Cross-component, public contract, data, security or production risks prefer a new context or an independent Reviewer

## Failure, Retry and Idempotency
Enter `BLOCKED` and Investigation when verification is impossible; enter `Waiting` when authorization, credentials, permissions or external conditions are missing. Stop-loss or recovery applies only when real state is damaged or continuing would expand the impact.
- Before repeating execution, read the current files, Git and run state; do not recreate artifacts that already exist or re-execute side effects that have already taken effect.
- When the same failure recurs, stop mechanical retries and return to `autogo-investigate` or the higher-level design.
- State and documentation are maintained by the Agent automatically; users are not required to run Harness CRUD commands.
