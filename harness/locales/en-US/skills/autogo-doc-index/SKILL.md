---
name: autogo-doc-index
description: "Rebuilds the Agent-managed block of the docs workspace INDEX.md from document filenames and first-level headings; use when the index needs to be synced after authorized docs creation, update, move, or deletion, or when the user explicitly asks to update the document index; do not rebuild during read-only inspection of unauthorized changes."
---
# autogo-doc-index

## Objective

Rebuild the workspace index from the current docs files, updating only the Agent-managed block and preserving the project's existing content. This Skill is only responsible for the index projection; it does not decide whether a workspace or document should exist.

## Inputs and Discovery

- Project root directory
- One or more initialized docs workspaces, or `--all`
- Markdown filenames, first-level headings, and the existing `INDEX.md` in the workspace

## Outputs and Persistent Artifacts

- The updated `INDEX.md` Agent-managed block
- Command output for each processed workspace and the number of documents indexed

## Side Effects and Human Gate

Write only when the index update is the necessary close-out of an authorized docs change, or when the user has explicitly authorized updating the index. During read-only inspection of unauthorized changes, only report drift; do not run a rebuild. When writing, modify only the explicitly selected docs workspace index and must not create unauthorized workspaces or task-specific documents; no Human Gate is needed.

## Execution Steps

1. Confirm the project root, the affected documents, and the corresponding initialized workspaces.
2. Prefer running the Skill's bundled script:

   ```bash
   python3 {{AGENT_DIR}}/skills/autogo-doc-index/scripts/build_index.py --root . docs/specs
   ```

   Use `--all` when all existing workspaces need updating. Use `--create` only when creating a missing index is explicitly allowed.
3. When the script is unavailable, read the stable filenames and first-level headings directly and update the `<!-- AGENT-HARNESS:BEGIN INDEX -->` managed block equivalently.
4. Check the Diff to confirm the project's own content, the README, and the non-managed blocks were not overwritten.

## Verification and Completion

- Index entries correspond one-to-one with the current documents
- IDs, titles, and relative links come from the current filenames and first-level headings
- Repeated runs produce no additional Diff
- No workspaces or task documents outside the current scope were created

## Failure, Retry and Idempotency

Stop and explain which process should initialize first when a workspace or `INDEX.md` is missing; do not default to `--create`. When a document lacks a first-level heading, use the filename as the title. Repeated execution with the same input must produce the same managed block.
