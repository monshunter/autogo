---
name: autogo-deploy
description: "Complete preflight, deployment, health verification and necessary recovery per the current route; use when releasing or redeploying to local, test, staging or production environments, and for recovery after a deployment failure; invoking this Skill does not automatically enter Standard."
---
# autogo-deploy
## Objective
Deploy components under a clear objective, approval, verification and rollback, and judge success by service health and scenario verification rather than by command exit codes.
## Inputs and Discovery
- The current route; Fast reads the deployment task from user authorization and the lightweight objective, Standard reads from Progress, the current Objective, Plan and Phase Checklist
- The approved version/Diff, target environment and deployment entry point
- Preflight, backup, rollback, health check and Smoke/E2E plans

## Outputs and Persistent Artifacts
- The deployment record, version and environment
- Health check, Smoke/E2E and observation Evidence
- Failed rollback results and remaining risks
- The Spec AC, Phase Items and deployment record written back by Standard; the current Evidence and root contract close-out entry point for Fast

## Side Effects and Human Gate
Deployment changes the target run state, but that fact alone does not decide Standard. Any deployment that only applies an approved image or configuration, does not change product-defined behavior, and is clear, localized, reversible and verifiable uses Fast; unauthorized production actions, and data, permission, Secret, destructive, irreversible and public-release boundaries route by their own risk and satisfy the Human Gate when needed.

## Execution Steps
1. Confirm the current route; Fast confirms the deployment task from user authorization and the lightweight objective, Standard confirms from Progress, the current upper-level Plan and Phase Checklist, and confirms the Human Gate from the formal artifacts
2. Confirm the target environment, version, configuration and change scope; a behavior-unchanged deployment does not escalate to Standard because of environment name or run state changes; when an independent risk fails Fast admission, return to the root contract for re-routing
3. Execute preflight, Diff/Dry-run, capacity and dependency checks
4. Establish backups and rollback points for the irreversible parts
5. Complete all safe preparation and write back the waiting state before the Human Gate
6. Execute the deployment after obtaining the necessary approval
7. Verify health, metrics, logs and core scenarios
8. On failure, immediately stop the spread and enter Reconcile; when real state is damaged or continuing would expand the impact, execute the prepared rollback, compensation or isolation; otherwise preserve the scene, investigate, fix and re-verify
9. Only complete the deployment after post-deployment verification passes; Fast returns to the root contract for reconciliation, and only Standard checks off the corresponding Phase Items and updates AC per the Spec rules; do not write deployment details into the Plan or Progress

## Verification and Completion
- The actually running version matches the target
- Health checks and core scenarios pass
- No new serious alerts or data anomalies
- The recovery path is usable; boundaries requiring persistent audit are fully recorded
- Fast created or required no Objective, Plan, Review or Standard deployment artifacts; Standard's deployment state is consistent with the Spec AC and Phase Checklist, and Progress checks off the corresponding item only after the whole upper-level Plan completes

## Failure, Retry and Idempotency
A deployment command that succeeds but fails health is still treated as a failure; ordinary failures are not automatically rolled back, and recovery is executed only when stop-loss or recovery conditions hold. When Fast discovers changes in product behavior, data, cross-boundary topology, dependencies, security or recovery conditions, preserve the Evidence and return to the root contract to escalate to Standard; when a rollback fails, escalate immediately and preserve the scene.
- Before repeating execution, read the current files, Git and run state; do not recreate artifacts that already exist or re-execute side effects that have already taken effect.
- When the same failure recurs, stop mechanical retries and return to `autogo-investigate` or the higher-level design.
- State and documentation are maintained by the Agent automatically; users are not required to run Harness CRUD commands.
