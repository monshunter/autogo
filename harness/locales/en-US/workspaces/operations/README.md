# Operations Workspace

## Purpose

Store long-lived operational knowledge of environments, deployments, runtime, recovery, cleanup, and incident handling.

## Artifacts and Naming

- Operations use `OP-<number>.md` or a stable system/environment name.
- Must clearly state prerequisites, risks, verification, failure handling, rollback, and final state.

## Lifecycle and Archiving

Use `draft → review → active → superseded/archive`; obsolete commands must be explicitly marked.

## Owning Skills

`autogo-env-manage`, `autogo-deploy`, `autogo-investigate`.

## INDEX Maintenance

The Agent keeps `INDEX.md` in sync after an operation contract or the applicable environment changes.
