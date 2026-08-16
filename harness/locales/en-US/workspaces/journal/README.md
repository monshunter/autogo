# Journal Workspace

## Purpose

Save key decisions, outstanding items, and recovery context when there is genuine cross-session recovery value.

## Artifacts and Naming

- Journal entries are named by date or a stable work unit by default, and only reference Objectives, Plans, Specs, or Bugs that actually exist; do not backfill Commit hashes.
- Common entries are cross-session `handoff`, `cancel` records that need long-term retention, or work summaries explicitly requested by the user; ordinary Commits do not require a Journal entry.
- Record only verifiable facts; do not copy large log passages or fabricate verification that never ran.

## Lifecycle and Archiving

The Journal is an append-only historical record; when correcting, preserve the original conclusion and the reason for the revision.

## Owning Skills

`autogo-work-journal` is the only write owner; `autogo-work-continue` reads the recovery context when a Journal exists.

## INDEX Maintenance

The Agent keeps `INDEX.md` in sync after a Journal entry is added or corrected.
