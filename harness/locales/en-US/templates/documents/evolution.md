# EVO-001: Evolve from variable templates to complete reference examples

> This is a Harness evolution proposal example. It shows how a proposal should cite facts, explain risks, and replay verification; it does not automatically grant implementation authorization.

Status: proposal

## Evidence and Occurrences

- 16 templates contain YAML Front Matter or placeholder variables.
- Several English templates contain whole Chinese headings.
- The lifecycle validator decides whether a template is valid by searching for machine fields.

## Root Cause

The owner of the templates is unclear: the content was designed as script input but is actually read by the Agent. The result is neither a real rendering entry point nor sufficiently complete reference content.

## Proposal

Change all templates to complete English examples at fixed paths, and remove document Front Matter and interpolation variables. Machine validation only verifies the fixed files, key semantic structures, and resource integrity.

## Affected Rules, Skills, and Templates

- The docs document contract and root lifecycle description;
- `autogo-plan-write`, `autogo-spec-write`, `autogo-doc-index`;
- All reference files under `.autogo/templates/`;
- The resource manifest, install tests, and acceptance.

## Risks and Approval

The main risk is that old tools still expect Front Matter fields. Before implementing, search all consumers and migrate relationships that still have business value into the body text. If any external consumer cannot be confirmed, stop deleting the corresponding contract.

## Complexity Changes

Remove the variable dictionary, rendering assumptions, and bilingual empty shells; the only new cost is maintaining meaningful example content. Overall concepts and runtime dependencies decrease.

## Verification and Historical Replay

- Run an update against an old install Manifest and confirm the old template paths can be safely retired.
- Run installs on fresh Codex and Claude Code projects.
- Run the existing resource pack, installer, and structure validation tests.

## Rollback

If a current consumer that must depend on structured fields is discovered, restore the previous resource paths and validation rules, keep the audit evidence from this round, and redesign a minimal machine contract.
