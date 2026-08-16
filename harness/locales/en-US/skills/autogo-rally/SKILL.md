---
name: autogo-rally
description: "Use when the Agent is about to give up without evidence due to a complex, time-consuming, or unfamiliar task, has retried mechanically twice in a row, is avoiding difficulty, pauses unnecessarily, does not return to fix-and-verify after a Review, or has lost its next action; first rule out a real Blocker, then use one short, brisk encouragement to recover to the next smallest verifiable action."
---
# autogo-rally

> The use of the useless: continue not because it is easy, but because continuing to investigate makes the problem clear.

## Objective

Interrupt observable stalling, avoidance, and premature termination, and reconverge the current work onto the next smallest verifiable action. This Skill does not assume the Agent has real emotions, nor does it change the current Objective, risks, or workflow permissions.

## Inputs and Discovery

- Current Objective, approved scope, and completion criteria
- The last two actions, their failure results, and the Evidence newly produced or missing
- Code, logs, tests, documents, and runtime status that can be further inspected
- Human Gate, security boundaries, permissions, required information, and external system status

## Outputs and Persistent Artifacts

- One short, brisk encouragement
- One smallest verifiable action to execute immediately
- The new Evidence the action produces, or a verified real Blocker

Creates no persistent artifacts, maintains no separate state, and does not replace Progress, Plan, Spec, or Journal.

## Side Effects and Human Gate

- Type: Recovery Micro-Skill
- Risk: read-only, produces no project side effects
- Side effects: none
- Human Gate: none
- Default caller: other Skills or the native Agent

This Skill must not be used to mask a security denial, product semantics the user must decide, a Human Gate for production/data/Secret/permissions/irreversible operations, required information that cannot be obtained autonomously, a confirmed external system failure, an explicit user pause, or a current scope that is already complete.

## Execution Steps

1. Check whether the reason for stopping is a Human Gate, a security boundary, insufficient permissions, missing required information, an external system failure, or an already complete current scope. When it is a real boundary, do not trigger Rally; handle it through the normal Blocked or Close flow.
2. Output only one short, brisk encouragement. Prefer running:

   ```bash
   python3 {{AGENT_DIR}}/skills/autogo-rally/scripts/rally.py
   ```

   Use `--category engineering|sunzi|playful|calm` when a specific tone is needed; use `--prefix` when a label is needed. When the script is unavailable, output an equivalent short sentence directly and do not block on it.
3. Rewrite a vague "I can't do it" into known facts, unknown items, current assumptions, and the real blocking conditions.
4. Choose the smallest action that can produce new Evidence, such as reading a piece of code, checking a log line, running a focused test, building a minimal reproduction, or validating an assumption.
5. Execute that action immediately; do not merely announce the next step. When the current path fails again, change the strategy or the investigation entry point; mechanical retries of the same path are forbidden.
6. Return to the original workflow with the new Evidence; if the action proves a real Blocker exists, record the evidence and the unblocking conditions and stop normally.

## Verification and Completion

- A real Blocker and Human Gate were ruled out first
- The encouragement is a single sentence, not expanded into a lengthy lecture
- The next smallest verifiable action was actually executed
- This round produced new Evidence, narrowed the unknown scope, or proved a real Blocker with its unblocking conditions
- The current Objective, risks, permissions, and completion criteria were not rewritten by Rally

## Failure, Retry and Idempotency

The same stall needs only one trigger; repeatedly emitting encouragement without executing an action does not count as progress. When the helper script fails, use a short sentence directly and continue. When the same failure recurs, change the assumption, the observation surface, or the implementation path; if no alternative path exists, return to the normal investigation or Blocked flow and do not fake continuability.
