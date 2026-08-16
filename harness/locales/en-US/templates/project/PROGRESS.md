# Project Progress

> The single top-level progress view for the whole project root. `autogo -i` creates it only when the file is missing; afterward it is maintained by the main Agent, and reinstalls do not overwrite it.

## Usage Rules

- Each Objective uses one block separated by `---`, containing `ID`, `Objective`, `Status` and a nested `Plans` Checklist.
- Objective status may only be one of: `Not Started`, `In Progress`, `Completed`.
- When accepting a new objective, append an Objective block and list the Plans required to complete it at the same time; do not create future placeholder items.
- Each Plan contains a name and a path; `[ ]` means not completed, `[x]` means completed.
- Before starting to work on any uncompleted Plan, change the owning Objective to `In Progress`; only check a Plan off as `[x]` after it meets its own completion conditions and passes current verification.
- When none of the Plans has been started, the Objective uses `Not Started`; once work has started and un-checked Plans remain, it uses `In Progress`; once all Plans are checked off, it uses `Completed`.
- Immediately re-summarize the owning Objective after adding, splitting or adjusting Plans. Apart from that, this file records no Plan-internal content.

## Format Example

> The following content only demonstrates the format and does not represent the project's real progress.

---
ID: OBJ-001
Objective: Complete the example feature
Status: In Progress
Plans:
- [x] [PLAN-001: Complete the base implementation](docs/plans/PLAN-001.md)
- [ ] [PLAN-002: Complete verification and close-out](docs/plans/PLAN-002.md)
---

## Objectives
