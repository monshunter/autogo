# Scenarios Workspace

## Purpose

Store real E2E scenario contracts, prerequisites, steps, expected results, and references to current evidence.

## Artifacts and Naming

- Scenario documents use `SCN-<number>.md` or a stable scenario ID already used by the project, and link the corresponding Spec AC.
- Each Scenario states roles and user outcomes, environment/fixture/prerequisite state, repeatable steps, UI/API/backend expectations, cleanup and recovery, automation entry points, and references to the latest Evidence.
- Real UI Scenarios must also declare the target URL or app, login context, explicit tool constraints, and whether browser control, an external browser context, desktop UI control, or a combination of capabilities is needed; the capabilities actually used and the reasons for the choice belong to the current Evidence.
- Logs, screenshots, and recordings are stored in the project artifact directory; this document keeps only summaries and references.

## Lifecycle and Archiving

Use `draft → ready → verified → retired/archive`; do not wrap mocks or code tests as real E2E.

## Owning Skills

`autogo-e2e-run`, `autogo-env-manage`. Maintain stable Scenarios when repeated runs or cross-session handoffs are valuable; one-off local verification can run directly from the current acceptance objective. Explicit tool constraints must not be silently replaced; when required capabilities, permissions, authentication, or the environment are insufficient, keep the item unfinished and mark it `BLOCKED`.

## INDEX Maintenance

The Agent keeps `INDEX.md` in sync after a scenario contract or verification status changes.
