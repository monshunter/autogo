---
name: autogo-env-manage
description: "Discover and safely manage the project's test and run environments; use when implementation, investigation, E2E or deployment requires operating Docker, Kubernetes, databases and external dependencies, or when these environments are abnormal."
---
# autogo-env-manage
## Objective
Discover and safely manage the project's run, test and dependency environments, keeping state transparent, operations reversible and cleanup controlled.
## Inputs and Discovery
- The project's real README/Makefile/Taskfile/compose/manifests/scripts
- The current route; Fast reads the environment operations from user authorization and the lightweight objective, Standard reads from Progress, the current Objective, Plan and the caller's formal artifacts
- The target environment, current state, data retention and risk requirements

## Outputs and Persistent Artifacts
- The environment state, executed actions and results
- Ports, versions, dependency health and anomalies
- Cleanup/recovery records and next steps
- Fast's current environment Evidence, or the environment Evidence, blockers and next steps written into the corresponding artifacts by Standard

## Side Effects and Human Gate
Environment operations change the run state, but that fact alone does not decide Standard. Behavior-unchanged prepare/start/stop/restart/redeploy that are clear, localized, reversible and verifiable use Fast; reset/delete/drop/prune, and unauthorized production, shared environment, permission, Secret, destructive or irreversible boundaries route by their own risk and satisfy the Human Gate when needed.

## Execution Steps
1. Confirm the current route; Fast confirms the specific environment operation from user authorization and the lightweight objective, Standard confirms from Progress, the current upper-level Plan and the caller's artifacts
2. First discover the project's real entry points; do not guess commands from experience
3. Distinguish read-only inspect/status, behavior-unchanged prepare/start/stop/restart/redeploy, and actions such as reset/delete/drop/prune that change data, topology, dependencies or security boundaries; do not automatically escalate to Standard because this Skill was invoked
4. Record the current state and impact scope before changes
5. Prefer the project's existing scripts and isolated environments
6. Run a health check after each action; Fast keeps the current Evidence and returns to the root contract for close-out, Standard writes the Evidence/next steps into the caller's artifacts
7. For destructive actions, complete inspect, Diff/Dry-run, backup and recovery preparation before the Human Gate; write the wait reason and precise recovery conditions into the single fact owner such as Operation, not into the Plan or Progress

## Verification and Completion
- Target services are healthy with the correct version/configuration
- No other projects or shared environments are harmed by mistake
- Temporary resources are cleaned up per agreement or explicitly preserved
- The environment results are consistent with the caller's internal objective, and environment details are not written into Progress; Fast created or required no Objective, Plan, Review or Standard environment artifacts

## Failure, Retry and Idempotency
Stop destructive operations when the state is unclear; when Fast discovers changes in product behavior, data, cross-boundary topology, dependencies, security or recovery conditions, preserve the Evidence and return to the root contract to escalate to Standard; a repeated startup failure goes to autogo-investigate.
- Before repeating execution, read the current files, Git and run state; do not recreate artifacts that already exist or re-execute side effects that have already taken effect.
- When the same failure recurs, stop mechanical retries and return to `autogo-investigate` or the higher-level design.
- State and documentation are maintained by the Agent automatically; users are not required to run Harness CRUD commands.
