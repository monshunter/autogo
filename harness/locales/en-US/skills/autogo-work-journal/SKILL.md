---
name: autogo-work-journal
description: "Save a short Journal for cross-session recovery, Waiting, Cancelled, or explicit user requests; use when the current facts need a long-term handoff; ordinary Fast/Standard Commits do not invoke it by default."
---
# autogo-work-journal
## Objective
Save minimal context only when the recovery value exceeds the maintenance cost, so that the next work session can continue; a Journal is not a mandatory credential for every delivery, nor a second Evidence ledger.

## Inputs and Discovery
- The current objective, and the Objective, Plan or related fact owners when they exist
- The current Diff, completed verification, key decisions and recovery entry points
- The reason for Waiting, Cancelled, a cross-session handoff, or an explicit user request to record

## Outputs and Persistent Artifacts
- One necessary `handoff`, `cancel` or user-requested record under `docs/journal/`
- Completed facts, unfinished facts, risks and the precise recovery method
- A synchronized and idempotent Journal `INDEX.md`

## Side Effects and Human Gate
Only modifies the Journal and the corresponding Index; does not create a Commit and does not change the conclusions of the Objective, Plan, Review or other fact owners.

## Execution Steps
1. First judge whether later recovery would become noticeably harder from the lack of current context; if Git, Plan, Review or Operation is already sufficient, stop and do not create a Journal
2. Lock the record type and the associated work unit, and read only the current true Diff, verification and state
3. Record the facts that already happened, unfinished items, risks and the next recovery point; do not copy raw logs and do not invent unverified conclusions
4. Synchronize `docs/journal/INDEX.md` through autogo-doc-index
5. On repeated execution, update the same work unit's record instead of appending the same content again, and do not backfill Commit hashes

## Verification and Completion
- The Journal's existence is justified by a real handoff need or user request, not mechanically triggered by the Fast/Standard route
- The content is sufficient for recovery and does not duplicate the full Evidence of other owners
- The Index is consistent with the body, and repeated updates produce no Diff

## Failure, Retry and Idempotency
Do not create speculative records when verifiable facts are missing; when the Journal cannot be updated safely, only block state changes that explicitly depend on that handoff record, and do not block unrelated Commits.
- Before repeating execution, read the current files, Git and runtime state, and do not re-create artifacts that already exist.
- When the same failure appears again, stop mechanical retries and return to the true owner.
