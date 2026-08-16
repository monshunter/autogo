---
name: autogo-spec-write
description: "Create or update an acceptable, verifiable behavioral spec with boundaries and non-goals; use when new behavior, product semantics, public contracts, interfaces, data, or compatibility boundaries need to be made explicit, or when an existing Spec conflicts with the approved requirements."
---
# autogo-spec-write
## Objective
Create or update an independently acceptable Spec for the relevant Phase of the current formal Plan, describing external behavior, boundaries, constraints, and acceptance criteria, without disguising implementation approaches as requirements.
## Inputs and Discovery
- Current Objective and Plan in Progress
- The Phase Checklist of the current formal Plan and existing Spec links
- User Objective, business constraints, existing behavior, and relevant sources of facts
- autogo-change-intake results and investigation evidence
- Existing Specs, contracts, terminology, and non-goals
- Behavioral contracts the current task has confirmed must be preserved long-term

## Outputs and Persistent Artifacts
- A new or updated minimal long-term Spec; not created when the task does not need one
- Explicit scope, non-goals, terminology, behavior, exceptions, and acceptance criteria
- An acceptance Checklist with stable AC IDs and Evidence placeholders
- Assumptions, open questions, and items for the user to decide
- Short Spec links under the corresponding Plan Phase and the updated docs workspace index

## Side Effects and Human Gate
Modifies docs; must not change code or change product semantics without approval.

## Execution Steps
1. Confirm the current upper-level Plan from Progress, then read the corresponding formal Plan; when there is no upper-level Plan, return to autogo-change-intake and do not create an orphan Spec
2. First confirm whether the behavioral contract must outlive a single implementation; update or reference it when an accurate owner already exists, and stop without creating a Spec when the current code and tests already express the local change
3. Create a new Spec only when a new independent behavior boundary has no existing owner; do not fully duplicate a Spec for a new Plan, number, or format
4. Use the initialized `docs/specs/` or the project's existing authoritative path, preserve the project's own README/INDEX content, and update the index
5. Use the project's existing identity, status, and superseding conventions; do not introduce extra ones when the project has none
6. Define the normal flow, exception flow, and data/permissions/compatibility constraints
7. Assign a stable AC ID to every acceptance criterion and initialize an unchecked acceptance Checklist; do not check anything off before Evidence is obtained
8. Mark facts, assumptions, and open decisions; do not expand low-level implementation in the Spec
9. Add a short Spec link under the corresponding Plan Phase and update the index, then route to autogo-spec-review; do not write a Spec status table into the Plan or Progress

## Verification and Completion
- Every requirement has a verifiable acceptance criterion
- Each behavior boundary has a single clear fact owner, and Progress does not duplicate Spec content
- No low-value Specs were created just for process completeness
- No conflict with other authoritative contracts; conflicts have been explicitly reconciled
- Scope and non-goals are sufficient to prevent implicit expansion
- No worthless Specs were created for Fast or simple local changes within an existing contract

## Failure, Retry and Idempotency
When product semantics are unclear, provide a recommended interpretation and its impact, record the blockage in the Spec, Review, or Agent Todo, and stop at the smallest Human Gate; the Objective in Progress remains `In Progress`.
- Read the current files, Git, and runtime status before re-running; do not re-create existing artifacts or re-execute side effects that have already taken effect.
- When the same failure recurs, stop mechanical retries and return to `autogo-investigate` or the upper-level design.
- Status and documents are maintained automatically by the Agent; the user is not required to run Harness CRUD commands.
