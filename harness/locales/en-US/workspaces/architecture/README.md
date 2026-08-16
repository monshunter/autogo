# Architecture Workspace

## Purpose

Store system designs, component boundaries, contracts, state, failure recovery, and migration designs that satisfy the Spec.

## Artifacts and Naming

- Design documents use `DESIGN-<number>.md` or a stable domain-specific filename.
- Identity, status, and supersession relationships follow the project's existing document conventions; keep the structure minimal when there is no existing convention.
- Only store architecture facts that are cross-component or require long-term maintenance; do not solidify one-off explorations here.

## Lifecycle and Archiving

Only create or update when the design requires long-term maintenance; old documents preserve supersession relationships per the project's existing lifecycle, and are not bulk-converted into a unified format.

## Owning Skills

`autogo-solution-design`, `autogo-design-review`.

## INDEX Maintenance

The Agent keeps `INDEX.md` in sync after design status changes.
