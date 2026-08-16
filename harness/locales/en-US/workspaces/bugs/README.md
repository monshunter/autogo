# Bugs Workspace

## Purpose

Store reproducible defects, impact, root cause, fix boundaries, regression evidence, and recovery results.

## Artifacts and Naming

- Bugs use `BUG-<number>.md` and record stable reproduction conditions and actual Evidence.
- Routine proactive maintenance does not require creating a Bug; do not manufacture placeholder records for the sake of process completeness.

## Lifecycle and Archiving

Use `open → investigating → fixed → verified/closed`; false positives and duplicates preserve an associated note.

## Owning Skills

`autogo-bug-report`, `autogo-investigate`, `autogo-tdd`.

## INDEX Maintenance

The Agent keeps `INDEX.md` in sync after Bug status changes.
