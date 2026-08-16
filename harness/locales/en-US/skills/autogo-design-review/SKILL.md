---
name: autogo-design-review
description: "Read-only review of a system design's boundaries, contracts, state, risks, and complexity; use after a Solution Design is created or substantively updated, or before architecture, data, contract, and infrastructure decisions enter implementation."
---
# autogo-design-review
## Objective
Read-only review of whether the Solution Design satisfies the Spec, has clear boundaries, and is verifiable, operable, and not over-designed.
## Inputs and Discovery
- The current Objective and Plan in Progress; the Design under review and its internal Spec are read from the formal artifacts
- Spec, Design, ADR, existing system facts, and risk constraints
- The real relationship between the current task and the Design under review

## Outputs and Persistent Artifacts
- PASS / PASS_WITH_NOTES / FAIL / BLOCKED
- Findings on boundaries, contracts, state, failures, security, cost, and complexity
- Items that must be fixed and suggested alternatives
- The Verdict and next steps written to the Review artifact

## Side Effects and Human Gate
Read-only on the Design under review by default; may only write the Review artifact and the index.

## Execution Steps
1. Confirm the current higher-level Plan from Progress, then bind the actual Design under review
2. Review backwards from the Spec acceptance criteria and system invariants, and check whether a duplicate architecture owner was wrongly created
3. Check document identity, status, and superseded relationships per the project's existing conventions, then check component responsibilities, dependency direction, and fact sources
4. Check API/event/data compatibility and migration
5. Check failure recovery, observability, security, cost, and rollback
6. Look for simpler ecosystem solutions or abstractions that can be removed
7. Only record findings; do not fix while reviewing
8. Write the Verdict, blockers, and next steps into the Review artifact, not into Progress

## Verification and Completion
- All key risks are covered
- The rationale for the recommended solution over the main alternatives is clear
- FAIL is traceable to the Spec, facts, or engineering principles
- The Review is consistent with the current formal Plan/Spec and the design version

## Failure, Retry and Idempotency
BLOCKED when facts are insufficient; design defects go back to autogo-solution-design; spec defects go back to autogo-spec-write.
- Before repeating, read the current files, Git, and runtime state; do not re-create existing artifacts or re-execute side effects that are already in effect.
- When the same failure recurs, stop mechanical retries and return to `autogo-investigate` or the higher-level design.
- Status and documents are maintained automatically by the Agent; the user is not required to run Harness CRUD commands.
