# OP-001: Updating AutoGo Harness resources in a project

> This is an operation document example. Before real execution, you must re-confirm the target directory, version, permissions, and rollback point.

## Target Environment and Scope

The target is a local project with the AutoGo Harness already installed. The operation only updates the AutoGo-managed Skills, workflows, and reference materials; it does not modify business code or the project's own documents.

## Pre-execution Checks

1. Confirm the current directory is the target project root.
2. Check the Git working tree and identify the owner of local uncommitted changes.
3. Record the current `autogo` version and the contents of `.autogo/manifests/`.
4. Confirm the new resource pack is complete and passes checksum verification.

## Diff Preview

First run a dry-run to check the paths that will be added, updated, retired, and preserved. If business files or unknown paths appear, stop execution and investigate the Manifest ownership.

## Recovery Plan

The installer uses a transaction snapshot to roll back a failed run. Also record the current version number before execution; if behavior is abnormal after the update, reinstall the last known good version and keep the conflict report for diagnosis.

## Human Confirmation Point

By default, a local update needs no additional confirmation. If the operation will overwrite local changes, change a public interface, or trigger irreversible external impact, explicit user authorization must be obtained first.

## Execution

Run `autogo -i` for the target version. Do not manually delete `.autogo/` or the Agent-native Skill directories, and do not use `git reset` to clean up project changes.

## Health Checks and Observations

- The root governance block appears exactly once;
- The Agent-native directory contains only `skills/`;
- The reference files in `.autogo/templates/` are directly readable;
- Strict structure validation outputs `0 errors, 0 warnings`;
- Repeated installs produce no additional diff.

## Evidence Record

Record the commands, exit codes, key output, install Manifest summary, and final Git state. Checks that were not run must not be recorded as passed.
