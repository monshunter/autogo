---
name: autogo-plan-write
description: "Create or update the required single-file Phase Checklist for a Standard Objective; use at Intake, when starting a new Plan, or after a material adjustment."
---
# autogo-plan-write
## Objective
Create or update a concise formal Plan for the current upper-level Plan in Progress, decomposing the Objective into sequentially executed Phases and atomic Items, without turning the Plan into an implementation write-up or a second control system.
## Inputs and Discovery
- Current Objective and Plan in Progress
- Approved Objective, relevant Spec/Design, and current code facts
- Scope, non-goals, and necessary ordering

## Outputs and Persistent Artifacts
- A single `PLAN-<number>.md` that serves as both the Plan and the Checklist
- A brief Objective and scope
- A task list organized by `Phase N`
- Atomic Items using `N.M` numbering with `[ ]` / `[x]` status
- Necessary Spec / AC links and the updated index
- An explicit next routing into autogo-plan-review

## Side Effects and Human Gate
Modifies the formal Plan and index; updates the Objective status in Progress only when actual execution begins, and does not implement code directly.

## Execution Steps
1. Read the current Objective from Progress; when Standard has no Plan yet, create and register one immediately — a formal Plan cannot be treated as optional
2. First confirm the current Objective, scope, and code facts to avoid decomposing tasks against an outdated architecture
3. Divide into ordered Phases by small objectives that can advance independently; each Phase expresses only one clear unit of work
4. Within each Phase, split out atomic Items that can be picked up and completed in one pass; an Item describes the task to be done, not file operations, coding style, or execution logs
5. Use `## Phase N: Title` and `- [ ] N.M task`; when all Items in a Phase are complete, the Phase is naturally complete, without adding separate status fields
6. When a formal Spec already exists, keep a short link under the corresponding Phase; do not create a sub-Spec status table or duplicate acceptance body text
7. New Items stay unchecked; only mark them `[x]` after the corresponding task is actually complete
8. Update the formal Plan and index, summarize the owning Objective as `In Progress`, then enter autogo-plan-review; do not execute the first Item before the Review passes

## Verification and Completion
- The Plan contains only the Objective, scope, and Phase Checklist, with no separate Checklist file
- Each Phase is a small objective with a clear boundary, not a vague container
- Each Item is an atomic task that can be picked up, executed, and checked off in one pass
- Items describe results or tasks without expanding implementation details
- The Plan contains no execution process, verification records, or extra status fields
- The plan does not exceed the approved scope
- A newly created or materially adjusted Plan explicitly awaits Plan Review and will not go straight into implementation

## Failure, Retry and Idempotency
Return to autogo-change-intake when the Objective or scope is unclear; return to autogo-spec-write when behavior must be clarified first; return to autogo-solution-design when a design decision is needed.
- Read the current Plan before re-running; do not re-create the same Phases or Items.
- Status and documents are maintained automatically by the Agent; the user is not required to run Harness CRUD commands.
