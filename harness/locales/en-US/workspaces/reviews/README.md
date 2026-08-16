# Reviews Workspace

## Purpose

Store traceable review findings and conclusions about Specs, Designs, Plans, code, or delivery results.

## Artifacts and Naming

- Reviews use `REVIEW-<number>.md` or a filename that stably points to the reviewed subject.
- Must record the reviewed artifact ID, revision, findings, evidence, and conclusion; conclusions use `PASS`, `PASS_WITH_NOTES`, `FAIL`, `BLOCKED`.
- Every Standard Plan completes a Plan Review before its first Item, and a Change Review after implementation and targeted verification; Reviews check only the correctness, risks, and Evidence of the current task, not the Harness itself.

## Lifecycle and Archiving

`FAIL` returns to the corresponding owner and enters Reconcile; re-review after fixing and verification, and do not automatically roll back on ordinary failures. `BLOCKED` enters Investigation, or enters Waiting when authorization, credentials, permissions, or external conditions are lacking. Preserve historical findings and their disposition results.

## Owning Skills

`autogo-spec-review`, `autogo-design-review`, `autogo-plan-review`, `autogo-change-review`.

## INDEX Maintenance

The Agent keeps `INDEX.md` in sync after a Review is created, updated, or closed.
