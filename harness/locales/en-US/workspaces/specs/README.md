# Specs Workspace

## Purpose

Store behavior and quality contracts that can be reviewed and accepted.

## Artifacts and Naming

- Formal artifacts use `SPEC-<number>.md` or a stable domain filename already used by the project, and record stable AC IDs.
- Identity, status, and supersession relationships follow the project's existing document conventions; keep the structure minimal when there is no existing convention.
- Only create or update when a behavior contract needs to exist across implementations over the long term; do not create duplicate Specs when existing code, tests, or contracts are sufficient.

## Lifecycle and Archiving

Follow the project's existing lifecycle; superseded content keeps a pointer to the new owner instead of being bulk-migrated into a unified format.

## Owning Skills

`autogo-spec-write`, `autogo-spec-review`.

## INDEX Maintenance

The Agent keeps `INDEX.md` in sync after creating, updating, or archiving a Spec.
