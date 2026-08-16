# 2026-08-08 Work Handoff: English reference template overhaul

> This is a Journal example for when cross-session recovery has value. An ordinary Commit does not need a Journal; a real record only keeps the minimal context of what has already happened and can be re-verified.

Record type: handoff

Objective: `OBJ-001`

Plan: [PLAN-001](../plans/PLAN-001.md)

## Completed Facts

- Audited the template directory, resource manifest, and install invocation chain.
- Confirmed that the templates are read directly by the Agent and that no document renderer must be kept.
- Changed the template content to complete English examples at fixed paths.

## Current Evidence

| Evidence | Result |
|---|---|
| Template path search | Managed reference files located |
| Variable search | Old placeholders located |
| Consumer search | Resource manifest, tests, and acceptance located |

## Incomplete Facts and Risks

- All automated verification still needs to be completed.
- If the install migration tests find that historical paths cannot be safely retired, compatibility handling needs to be added.

## Next Recovery Point

Start with the resource manifest update, then run `go test ./...` and `make acceptance`.

The Journal does not backfill Commit hashes; actual association is determined by querying Git history.
