# SPEC-001: English complete reference template specification

> This is a complete Spec example. A real Spec must start from the user's objective and current system behavior; it must not copy the project facts in this example.

## Background and Objective

The current templates mix English and Chinese, Front Matter, and placeholder variables, and cannot by themselves explain what a qualified document should contain. The objective is to let the Agent directly understand document structure and quality requirements through static reference files.

## Users and Scenario

The primary user is a project maintainer who has already installed the Harness. They only need to state the objective in natural language; the Agent reads the reference examples and project facts and creates the real document, without requiring the user to perform document CRUD or fill in variables.

## Scope

- 16 templates change to complete English reference examples at fixed paths.
- A Spec only keeps the behavior contracts that need long-term maintenance across implementations; local implementation is owned directly by code and tests.
- Update the resource manifest, validation, tests, and install acceptance in sync.

## Non-goals

- Do not implement a general-purpose template renderer.
- Do not require every project to copy the example sections verbatim.
- Do not change the Front Matter that Skills themselves need for Agent discovery.

## Behavior Specification

1. The Agent can open any reference file directly and understand the document's objective, content depth, and completion conditions.
2. Reference files use English headings, descriptions, and table headers; existing stable identifiers may keep their original names.
3. Reference files contain no variables to be replaced, empty sections, or fields that only hold up when a script runs.
4. The installer distributes reference files as-is and does not rewrite file content based on the Agent type.

## Exceptions and Boundaries

- When the resource pack structure is invalid or post-install results are inconsistent, the install must fail and roll back this run's writes.
- AutoGo-managed files are overwritten by the current resources; content outside the managed blocks and project seed content remain unchanged.
- Unknown project facts must be marked as needing confirmation and cannot be replaced with example facts.

## Constraints and Compatibility

Codex and Claude Code install the same `.autogo/templates/`. The Host Adapter only affects the Agent-native Skill directory and root governance filename, not the reference example paths.

## Acceptance Criteria

- [ ] AC-001: The template directory contains no `.tmpl` files or double-brace placeholders.
- [ ] AC-002: Every Markdown reference file has complete English content, with no empty sections.
- [ ] AC-003: The Objective/Plan relationships in Progress are traceable, and the Spec does not copy implementation or process status.
- [ ] AC-004: Resource validation, Go tests, and black-box install acceptance all pass.

## Acceptance Evidence

| Acceptance Item | Status | Required Evidence |
|---|---|---|
| AC-001 | To be verified | Path and content search results |
| AC-002 | To be verified | Per-file structure check results |
| AC-003 | To be verified | Review of the Objective/Plan relationships in Progress and the Spec content |
| AC-004 | To be verified | Actual commands, exit codes, and install artifacts |

## Assumptions and Open Questions

The current assumption is that no external tool depends on the old template Front Matter. If the search or acceptance finds a real consumer, confirm the compatibility strategy first, then close the corresponding acceptance item.
