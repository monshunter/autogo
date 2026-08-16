---
name: autogo-work-continue
description: "Resume the same run from Git, code, tests, environment and the artifacts the current route allows; use when the user asks to continue, autogo-work-continue is invoked explicitly, the session or Worktree switches, or the recorded state may have drifted from the actual code; do not bind a new independent Fast request to Standard because of historical Plans."
---
# autogo-work-continue
## Objective
Restore the true state of the same run from Git, code, tests, environment and the artifacts the current route allows, pick the unfinished work and keep progressing; historical summaries cannot override current facts, and historical Standard Plans cannot decide the route of a new request.
## Inputs and Discovery
- Git branch, Worktree, Diff, untracked files and recent commits
- Root and affected-component project instructions
- The current route; Fast uses the user's authorization and a lightweight objective, Standard uses `PROGRESS.md`, formal Plans and fact owners
- Fact owners such as Spec, Design, Review, Operation, Deployment record, Decision and Journal
- Current tests, environment and run results

## Outputs and Persistent Artifacts
- The restored true state and a description of the differences
- Fast's lightweight recovery context, or Standard's reconciled Progress, formal Plans and the corresponding fact owners
- The next Skill that was selected and actually executed
- A precise conclusion of Completed, Waiting, Cancelled or continuing Running

## Side Effects and Human Gate
Only restores the originally authorized scope; production, destructive, permission, Secret, billing or irreversible side effects remain subject to the original Human Gate, and "continue" does not widen the authorization.

## Execution Steps
1. Confirm the project root, branch, Worktree, current Diff, untracked files, recent Commit and dirty owner
2. Load the project instruction tree according to the actually affected paths and confirm that the objective and authorized scope still match the original run; an independent new result returns to the root contract to start a new run
3. Re-check the code, tests, environment and external dependencies; Fast only reads the user's lightweight objective and the necessary facts, Standard reads Progress, formal Plans and all relevant fact owners
4. Correct stale records with current facts; when Standard's records are missing or corrupted, rebuild the minimal true Objective/Plan state, and Fast does not create, restore or require Objective, Plan, Review and Standard trace
5. If Standard is Waiting, first check the precise recovery conditions in the unique fact owner; while the conditions are unmet, keep the Objective `In Progress` and do not check off the Plan
6. For the current unfinished Plan, Standard confirms the most recent Plan Review and the Spec/Design decision matrix; before resuming, re-check Target identity, Git Diff and active uniqueness, and route to autogo-plan-review first when newly created or substantially adjusted and not yet passed
7. Fast picks the minimal safe action within the lightweight objective, verifies it and returns to the root contract for close-out; Standard picks the next unchecked Phase Item or a Reconcile fix item and continues, checking off only when the task is actually complete and Evidence holds
8. After a Standard Plan passes Change Review and satisfies the close-out conditions, invoke autogo-change-close; continue immediately when a next Plan exists
9. Do not exit until the Objective is Completed, the user Cancelled, Waiting, the user explicitly stops, or continuing would exceed the authorized scope

## Verification and Completion
- Repeated invocation does not re-create tasks, commits or side effects
- The current conclusion is based on the actual code and the current tests
- Not forcibly bound to a wrong next step by stale Progress
- A new independent Fast request was not escalated to Standard because of historical Objectives, Plans or deployment records
- The Objective, formal Plan, Review, tests, environment and Git state are consistent
- The exit reason is clear and the state has been reconciled

## Failure, Retry and Idempotency
When the records are invalid, rebuild the minimal state from the actual repository and the current route; when Fast finds the admission conditions no longer hold, keep the Evidence and return to the root contract to escalate to Standard; when the same error repeats, retry only if a new action can produce new Evidence, otherwise turn to autogo-investigate or Rally.
- Before repeating execution, read the current files, Git and runtime state; do not re-create artifacts that already exist or re-execute side effects that already took effect.
- When the same failure appears again, stop mechanical retries and return to `autogo-investigate` or the higher-level design.
- State and documents are maintained automatically by the Agent; users are not asked to run Harness CRUD commands.
