# `internal/install` component Agent contract

> This is a complete reference example of local project instructions. It only demonstrates how to record the domain increment relative to the root project instructions; a real component must rewrite it according to its own boundary, commands and risks, and must not copy this example's facts.

## 1. Component Responsibility

`internal/install` is responsible for installing validated Harness resources into the target project, maintaining the lifecycle of the Manifest, managed files and managed blocks, and rolling back this round's writes on failure.

It does not decide what tasks the Agent should execute, nor does it own the business project's documentation content.

## 2. Boundary and Non-goals

- Receives the loaded resource catalog and Host Adapter results; does not interpret Skill content on its own.
- Only modifies the exact paths declared by the Manifest and the managed blocks.
- Does not run project tests, deployments or data migrations.
- Does not treat `.autogo/` as a general backup directory for the business project.

## 3. Local Fact Sources

| Fact | Primary Location |
|---|---|
| Install transaction and write order | `internal/install/install.go` |
| Manifest schema and retired paths | `internal/install/manifest.go` |
| Agent path mapping | `internal/agent/` |
| Resource catalog | `harness/pack.json`, `internal/resources/` |
| Behavior verification | `internal/install/*_test.go`, `make acceptance` |

## 4. Invariants That Must Not Be Broken

1. AutoGo-managed files are overwritten according to the current resource pack on every install; content outside managed blocks and project seed content must not be overwritten.
2. Paths must stay within the target project; symlink escapes must be rejected.
3. Fail closed when the Manifest is corrupted or the owner does not match.
4. A failed install must not leave partial new state behind.
5. Once the docs seed is taken over by the project, repeated installs must not overwrite it.

## 5. Dependency Direction

`internal/install` may depend on `internal/resources`, `internal/agent` and the safe filesystem helper layer; resource loading and the Agent Adapter must not depend inversely on the install transaction.

The Harness body must stay in the external resource pack; re-embedding it into the installer's Go source is forbidden.

## 6. Build, Run and Test Entry Points

```bash
go test ./internal/install
go test ./...
go test -race ./...
make acceptance
```

Even when only resource bodies change, the install acceptance must still run, because path, overwrite and upgrade behavior belong to this component's contract.

## 7. Local Risk Escalation Rules

- When adding deletion or overwrite scope, first audit historical Manifests and rollback paths.
- Modifying the Manifest schema, public CLI behavior or irreversible cleanup policy requires explicit user authorization.
- When encountering dirty files of unknown origin, preserve the scene and do not bypass with stash, reset or overwrite.

## 8. Completion Criteria

- The target change has unit tests covering the corresponding failure modes.
- The current resource pack validation, Go tests and real install acceptance actually pass.
- dry-run, repeated install, overwrite and rollback semantics have not regressed.
- The final report distinguishes verified results from unrun scope.

## 9. Contracts with Other Components

- `internal/resources` provides a path-clean, registered catalog; the install layer still performs target path safety checks and in-transaction result verification.
- `internal/agent` only provides the mapping of Agent-native directories and root instruction file names.
- `internal/cli` is responsible for argument parsing and does not write project files directly, bypassing the install layer.
- `harness/pack.json` is the sole owner of the release resource manifest.
