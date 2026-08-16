# Plans Workspace

## Purpose

Store single-file Plan Checklists organized by Phase under Standard Objectives, letting the Agent pick the next unfinished task and continue working after Plan Review passes.

## Artifacts and Naming

- Formal artifacts use `PLAN-<number>.md`; the Plan and the Checklist are not split into two files.
- The body first states a short objective and scope, then organizes tasks using `## Phase N: Title`.
- A Phase represents a small goal with clear boundaries; within a Phase, use `- [ ] N.M task` to represent atomic Items that can be picked up and completed in one go.
- An Item states the task to complete without expanding implementation process, verification records, or extra state.
- When a Spec needs to be linked, keep a short link under the corresponding Phase; do not build a sub-Spec status table.

## Lifecycle and Archiving

Create at least one formal Plan immediately after Standard Intake. After a Plan is newly created, or its objective, scope, Phases, ordering, or acceptance coverage undergoes a substantive change, it must pass Plan Review before the first Item. New Items use `[ ]`; change them to `[x]` only after the task is actually completed and current Evidence holds. After all Phase Items are completed and pass Change Review and the required verification, check off the corresponding parent Plan in Progress; archive historical Plans as the project requires, without adding a separate set of status fields.

## Owning Skills

`autogo-plan-write`, `autogo-plan-review`, `autogo-change-close`.

## INDEX Maintenance

The Agent keeps `INDEX.md` in sync after a Plan is created, renamed, or archived.
