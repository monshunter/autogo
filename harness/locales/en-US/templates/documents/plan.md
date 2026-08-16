# PLAN-001: Plan for the English complete reference template overhaul

> This is a complete Plan example. When creating a real Plan, rewrite it based on the current Objective, Spec, and code facts; do not copy the example tasks.

## Objective and Scope

Change `.autogo/templates/` from variable-driven empty-shell templates to English reference examples the Agent can directly understand, and keep resource publishing and install results in sync.

The scope does not include modifying business project documents, nor adding a general-purpose document generator.

## Phase 1: Fixed reference example contract

Linked: [SPEC-001](../specs/SPEC-001.md) / AC-001, AC-002

- [ ] 1.1 Clarify the boundaries of fixed filenames, direct reading, and English content
- [ ] 1.2 Make every reference example a complete-content English instance with consistent relationships

## Phase 2: Align resource publishing and migration

Linked: [SPEC-002](../specs/SPEC-002.md) / AC-003

- [ ] 2.1 Make resource publishing, Agent reading, and structure validation use the same fixed-path contract
- [ ] 2.2 Complete the safe migration from old template paths to fixed paths

## Phase 3: Confirm install results

Linked: [SPEC-002](../specs/SPEC-002.md) / AC-004

- [ ] 3.1 Confirm that Codex and Claude Code receive identical English reference examples
- [ ] 3.2 Confirm that repeated installs leave no old resources behind and do not overwrite project-owned content
