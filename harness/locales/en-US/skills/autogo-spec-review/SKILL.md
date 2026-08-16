---
name: autogo-spec-review
description: "Read-only review of a Spec's consistency, completeness, and testability; use after a Spec is created or materially changed, before entering design or implementation, or when spec-implementation drift is found."
---
# autogo-spec-review
## Objective
Review the Spec's consistency, completeness, testability, conciseness, and factual grounding in a read-only manner.
## Inputs and Discovery
- Objective and Plan in Progress; the Spec under review, upstream Objective, existing contracts, and project facts are read from formal artifacts
- The real relationship between the current task and the Spec under review
- Relevant component project instructions and actual risk signals

## Outputs and Persistent Artifacts
- PASS / PASS_WITH_NOTES / FAIL / BLOCKED
- Findings, evidence, impact, and fix suggestions ordered by severity
- Review conclusions binding the current Spec to real behavior boundaries, unresolved decision points, and a suggested next routing
- Blockers or next steps written into the Review artifact; a Review PASS does not mean the Spec has been fully delivered

## Side Effects and Human Gate
Reads the Spec under review by default; may write only the Review record and index.

## Execution Steps
1. Confirm the current upper-level Plan from Progress, then confirm the Spec under review and its version from the corresponding Phase
2. Confirm the review scope and the authoritative source of facts, and check whether a duplicate Spec that an existing contract should own was mistakenly created
3. Check identity, status, and superseding relationships against the project's existing documentation conventions, then check the Objective, boundaries, terminology, behavior, exceptions, compatibility, and acceptance item by item
4. Check whether unnecessary implementation details or over-design have crept in
5. Check that every acceptance criterion has a stable AC ID and can be independently verified
6. Only record findings; do not implicitly modify the Spec during review
7. Write the Verdict and the next stage into the Review artifact; a PASS approves only the spec content, does not check off delivery acceptance items, and does not update Progress

## Verification and Completion
- Every FAIL has concrete evidence and an actionable fix direction
- Conclusions match the severity of the findings
- Review, Spec, and formal Plan point to the same review target
- Review standards were not lowered because of author identity

## Failure, Retry and Idempotency
When facts are insufficient, mark BLOCKED and route to autogo-investigate; when fixes are needed, return to autogo-spec-write.
- Read the current files, Git, and runtime status before re-running; do not re-create existing artifacts or re-execute side effects that have already taken effect.
- When the same failure recurs, stop mechanical retries and return to `autogo-investigate` or the upper-level design.
- Status and documents are maintained automatically by the Agent; the user is not required to run Harness CRUD commands.
