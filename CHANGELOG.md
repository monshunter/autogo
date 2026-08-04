# Changelog

## 0.1.1 — 2026-08-04

Native-Agent-First corrective release for the v0.1 line.

### Breaking corrections

- Removed the project-root `./harness` and `harness.cmd` runtime.
- Removed user-facing Work, Doc, Component and Progress CRUD commands.
- Removed mandatory `WORKGRAPH.yaml`, `PROGRESS.md` and `.harness/` runtime state from fresh installations.
- Removed the assumption that every task must be registered in a global state machine.
- Changed docs workspaces and component `AGENTS.md` from eager installation to Agent-driven lazy creation.

### Added or revised

- Established the native Agent as the only control plane.
- Added Intent-Driven, Agent-Decided/Tool-Assisted and Progressive Formalization principles.
- Revised all 20 Skills so they autonomously maintain necessary artifacts and never ask users to perform Harness CRUD.
- Reframed `harness-init` as post-install project discovery and minimal initialization.
- Kept `/continue` and `/evo` as Agent Skills rather than shell commands.
- Added installer-only lifecycle with safe managed blocks, hashes, backups, conflict candidates and uninstall.
- Added safe migration of identifiable v0.1.0 runtime files while preserving project state and evidence.
- Added three optional standard-library helpers: index building, AGENTS resolution and structural validation.
- Standardized canonical Skill Front Matter and added lightweight `.claude/skills` adapters, `/continue` and `/evo` manual aliases, plus a `CLAUDE.md` governance bridge.
- Added Windows PowerShell uninstall support and conservative detection of legacy `.harness/manifest.json` ownership.

## 0.1.0 — 2026-08-04

Initial architecture prototype. It demonstrated governance trees, risk workflows, Skills, docs workspaces and structured progress, but incorrectly exposed a project runtime and CRUD-oriented second control plane. Superseded by 0.1.1.
