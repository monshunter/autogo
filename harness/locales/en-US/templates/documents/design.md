# DESIGN-001: Design of directly readable Harness reference materials

> This is a complete design document example. A real design should keep the same problem coverage, but the content must come from current project evidence.

## Context and Objective

The direct consumer of `.autogo/templates/` is the Agent. The objective is to let the Agent understand the content depth, boundaries, and evidence expression of this document type by reading a single file.

## Known Facts and Assumptions

- The installer can distribute static files as-is and does not need a template renderer.
- The Agent can create new documents based on the complete examples and current project facts.
- The Host Adapter still handles install path mapping but does not participate in composing reference file content.

## Approach and Trade-offs

Adopt "fixed filenames + complete English examples." This gives up the convenience of script-driven batch filling but reduces three kinds of complexity: the rendering protocol, the variable dictionary, and empty-shell documents.

## Components and Responsibilities

| Component | Responsibility |
|---|---|
| `harness/locales/en-US/templates/` | Holds directly readable English reference examples |
| `harness/pack.json` | Declares fixed resource paths, types, and permissions |
| Installer | Distributes resources as-is and maintains the install lifecycle |
| Agent Skill | Reads examples and project facts, creates real documents |

## Contract, Data, and State

Reference files do not define a runtime data model. The root `PROGRESS.md` only maintains the Objective tri-state and the embedded Plans Checklist; the formal Plan only maintains the Phase Checklist, and the Spec is responsible for behavior and acceptance definitions.

## Failure and Recovery

- When the resource pack structure is invalid, the installer rejects the install before writing anything.
- AutoGo-managed files are overwritten by the current resources; the transaction rolls back when post-install verification fails.
- When content review fails, only the corresponding example is fixed; no new generation layer is introduced.

## Security, Observability, and Cost

Examples must not contain credentials, real user data, or unverifiable production information. Verification output should report the specific files and missing structures instead of giving only a vague PASS.

## Migration, Deployment, and Rollback

Old `.tmpl` paths are safely retired as historical managed resources; new resources install to fixed paths. On rollback, the previous version of the resource pack and Manifest can be restored without modifying the project's own documents.

## Verification Plan

1. Validate the resource pack paths, registration relationships, and file counts.
2. Check that the template directory has no Front Matter, placeholders, or `.tmpl` suffixes.
3. Run the Go unit tests and installer targeted tests.
4. Complete Codex, Claude Code, and co-existence install acceptance from `temp/`.
