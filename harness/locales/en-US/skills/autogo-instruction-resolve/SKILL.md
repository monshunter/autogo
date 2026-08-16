---
name: autogo-instruction-resolve
description: "Resolves the complete instruction inheritance chain for one or more affected files or directories from the project root to the nearest semantic component; use when starting a task, resuming work, when the scope of impact changes, or before writing when the applicable {{INSTRUCTIONS_FILE}} rules must be confirmed."
---
# autogo-instruction-resolve

## Objective

Resolve the project instruction files that must be loaded, in root-to-local order, based on the real affected paths, avoiding missed local constraints or loading irrelevant rules.

## Inputs and Discovery

- Project root directory
- One or more affected files or directories, including new file paths that do not exist yet
- The current Agent's `{{INSTRUCTIONS_FILE}}` filename

## Outputs and Persistent Artifacts

- The list of effective instruction files, sorted root-to-local and de-duplicated
- Optional JSON: the instruction chain for each input path and the merged list of effective rules

No persistent artifacts are created.

## Side Effects and Human Gate

Read-only on the filesystem throughout; does not modify project state and needs no Human Gate.

## Execution Steps

1. Confirm the project root and the real affected paths; do not substitute directory guesses for scope-of-impact judgment.
2. Prefer running the Skill's bundled script:

   ```bash
   python3 {{AGENT_DIR}}/skills/autogo-instruction-resolve/scripts/resolve_agents.py --root . path/to/file path/to/directory
   ```

   Add `--json` when a machine-readable result is needed.
3. Read all instruction files in the output order; root rules load first, and nearer component rules supplement or narrow them within their scope.
4. Re-resolve after paths change; do not keep the instruction chain derived from the old paths.

## Verification and Completion

- Every input path is inside the project root
- The output contains only `{{INSTRUCTIONS_FILE}}` files that actually exist
- The order is from the project root to the nearest local component, with duplicate files removed
- New file paths inherit rules from their parent directory

## Failure, Retry and Idempotency

Fail explicitly, without returning partial truth, when the root instruction file is missing or a path escapes the project root. When a dotted directory might be misjudged as a file, the caller explicitly passes the parent directory. The same root, paths, and file state must produce the same result.
