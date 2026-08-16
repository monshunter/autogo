---
name: autogo-bug-report
description: "Record bug symptoms, root causes, fixes, verification and prevention with reuse value; use after fixing a major, recurring or cross-session issue, or when a fix exposes a Harness/process defect."
---
# autogo-bug-report
## Objective
Record bug symptoms, root causes, fixes, verification and preventive measures that have reuse value, rather than documenting every minor error.
## Inputs and Discovery
- Symptoms, timeline, minimal reproduction, root cause evidence
- Fix Diff, tests and run results

## Outputs and Persistent Artifacts
- Bug Report, impact scope, root cause and contributing factors
- Fix and verification Evidence
- Prevention, monitoring and Evolution Candidate

## Side Effects and Human Gate
Modifies docs and the index; does not directly change governance rules.

## Execution Steps
1. Use the initialized `docs/bugs/`, preserving the project's own README/INDEX content
2. Record user-visible symptoms and actual impact
3. Distinguish the root cause, trigger conditions and contributing factors
4. Link the fix, tests, Commit and run evidence
5. Propose minimal preventive measures, avoiding generalized rules
6. Update the index; systemic Harness issues go to autogo-session-review or autogo-harness-evolve

## Verification and Completion
- The root cause is evidenced, not replaced by vague "occasional" wording
- Preventive measures correspond to the root cause and are verifiable
- Do not create duplicate reports of the same issue

## Failure, Retry and Idempotency
Mark as investigation when the root cause is not confirmed; do not fabricate conclusions.
- Before repeating execution, read the current files, Git and run state; do not recreate artifacts that already exist or re-execute side effects that have already taken effect.
- When the same failure recurs, stop mechanical retries and return to `autogo-investigate` or the higher-level design.
- State and documentation are maintained by the Agent automatically; users are not required to run Harness CRUD commands.
