---
name: autogo-session-review
description: "Use for a retrospective on complex work, repeated failures, frequent manual intervention, or obvious process waste; use when a reusable improvement signal appears or the user explicitly asks for a retrospective; ordinary Plan/Commit does not invoke it by default."
---
# autogo-session-review
## Objective
When there is genuine improvement value, run a retrospective on decisions, friction, and recovery; prioritize finding burdens that can be removed, merged, or automated; do not turn the retrospective into a fixed ritual for every delivery.

## Inputs and Discovery
- This round's Objective, actual path, Diff, failures, recovery, and user feedback
- Relevant Review, Bug, Operation, or runtime Evidence
- The repeated patterns, complexity, or explicit user requests that triggered the retrospective

## Outputs and Persistent Artifacts
- What worked, problems, candidate root causes, and minimal improvement suggestions
- An `EVO-*` document and Index when there is sufficient reuse value; otherwise return only a verbal conclusion

## Side Effects and Human Gate
May modify retrospective/evolution documents; by default does not modify project instructions, Skills, or workflows. Modifying the user's personal global Harness requires a Human Gate.

## Execution Steps
1. State the specific signal that triggered this retrospective; do not start one automatically because of Standard, Close, or Commit
2. Compare the expected path with the actual path, distinguishing product, project, tool, Skill, and one-off issues
3. Use current Evidence to identify root causes and recurring costs, prioritizing removal, merging, or automation
4. Return product, test, or recovery defects to the corresponding owner for Reconcile; do not dress them up as Harness evolution
5. Create or update a unique `EVO-*` and sync the Index only when a reusable problem, clear benefit, and verifiable improvement exist
6. When evidence is insufficient or there is no reuse value, end directly: create no empty documents and do not block the current delivery

## Verification and Completion
- The retrospective is supported by a concrete trigger signal and Evidence
- Suggestions state benefits, costs, risks, and applicable scope
- Root governance was not bloated by a single one-off issue
- Session Review was not made a fixed prerequisite for Plan, Journal, or Commit

## Failure, Retry and Idempotency
Stop when evidence is insufficient; do not force out an Evolution. Before re-running, read the existing records and update the same issue's owner.
