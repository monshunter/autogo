---
name: autogo-harness-init
description: "Makes the installed full Harness understand the real project and, as needed, creates project facts, component rules, and real task status; use when a project is used for the first time, its structure or way of working changes significantly, or the local rules and templates needed for the current task are missing."
---
# autogo-harness-init
## Objective
After the external installer has placed the complete generic Harness and docs workspace skeleton, the native Agent understands the real project and, as needed, initializes the project-specific fact entry points, semantic component rules, and real task status.
## Inputs and Discovery
- Project README, directory, build files, tests, deployments, and the current user objective
- Installed root project instructions, Skills, and templates
- Existing project documentation and local constraints

## Outputs and Persistent Artifacts
- Update, as needed, the project-owned fact context in the root `{{INSTRUCTIONS_FILE}}` (may reference `.autogo/templates/project/project-context.md`)
- Project fact map and actual command entry points
- Component `{{INSTRUCTIONS_FILE}}` files only where necessary
- The concrete docs artifacts and index updates needed by the current task
- A minimal `PROGRESS.md` matching the current real objective, containing one Objective and the Plans needed to complete it

## Side Effects and Human Gate
May create project governance and docs files; must not modify business code, deployments, or data.

## Execution Steps
1. After locating the project root, first read and reconcile the single global `PROGRESS.md` initialized at install time, and register Objective → Plans for the current real objective; do not pre-create future placeholder tasks
2. Then read the project facts; do not mechanically generate files after scanning
3. Read the complete reference examples and combine them with the real project facts to update the project-owned context in the root project instructions; do not copy sample facts or rewrite the installer-managed governance blocks
4. Identify independent semantic components and their special constraints
5. Create local project instructions only when real incremental rules exist
6. Reuse the initialized docs workspace; create only the concrete artifacts the current task truly needs and update the index
7. Do not create a root ./harness, Runtime, Work CRUD, or duplicate task status files
8. Verify this initialization with the current project's build, test, or documentation entry points; do not inspect the Harness's own installed content or fixed copy
9. Record in the corresponding artifacts the initialization assumptions, the current Plan's internal next steps, and the project semantics that still need user confirmation

## Verification and Completion
- Repeated execution is idempotent and does not duplicate parent rules
- No placeholder tasks or fabricated project facts
- Newly created component rules correspond to real boundaries
- Current work can be resumed from Progress to the Objective and the current Plan
- The user does not need to learn any Harness commands

## Failure, Retry and Idempotency
When component boundaries cannot be determined, keep inheriting the root rules and do not fabricate local constraints.
- Before repeating, read the current files, Git, and runtime state; do not re-create existing artifacts or re-execute side effects that are already in effect.
- When the same failure recurs, stop mechanical retries and return to `autogo-investigate` or the higher-level design.
- Status and documents are maintained automatically by the Agent; the user is not required to run Harness CRUD commands.
