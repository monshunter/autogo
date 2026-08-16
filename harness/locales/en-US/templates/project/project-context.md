## AutoGo Project Context Reference Example

> This is an example of a "project context with concrete facts", not a standard answer for the Agent to copy into other projects. Real initialization must re-gather facts from the target project's README, code, tests, configuration and run results.

### 1. Project Mission and Current Phase

- Project mission: safely install an Agent-neutral Harness into Codex or Claude Code projects so that native Agents discover Skills directly and complete a closed work loop through project-local governance and documentation.
- Current phase: the external Harness resource pack and the Go installer are in place; the install layout, reference materials and the long-term upgrade contract are being converged.
- Current top priority: ensure that install, update, uninstall, conflict protection and real black-box acceptance all use the same current semantics.

### 2. Core Users, Scenarios and Non-goals

- Core users: project maintainers who want to use the full Harness in an existing codebase without learning extra task CRUD.
- Core scenario: install `autogo` from the repository root, then run a Codex default install or an explicit Claude Code install for an existing or new project.
- Current non-goals: not a long-running task control plane, not a replacement for native Agents, no Windows support, and no uploading of project documentation to external services.

### 3. Directory and Semantic Component Map

| Path | Component Responsibility | Local Fact Source | Build/Test Entry Point | Local Project Instructions |
|---|---|---|---|---|
| `cmd/autogo/` | CLI process entry | `main.go` | `go test ./...` | inherits root rules |
| `internal/cli/` | argument parsing and command routing | `cli.go`, `cli_test.go` | `go test ./internal/cli` | inherits root rules |
| `internal/install/` | install transaction, Manifest, upgrade and conflicts | Go source and install tests | `go test ./internal/install` | may add local contracts per risk |
| `internal/resources/` | external resource pack loading and integrity validation | `harness/pack.json` | `go test ./internal/resources` | inherits root rules |
| `harness/` | Skills, workflows, reference examples and resource manifest | current file content and `pack.json` registration | `make resource-check` | inherits root rules |
| `temp/` | black-box install acceptance artifacts | acceptance run results | `make acceptance` | does not keep source copies |

### 4. Build, Test, Run and Deployment Entry Points

- Install dependency: Go toolchain; install and update themselves do not depend on Python.
- Local run: `go run ./cmd/autogo --help`.
- Unit tests: `go test ./...`.
- Race and static checks: `go test -race ./...`, `go vet ./...`.
- Black-box acceptance: `make acceptance`, which builds and installs from the repository root, enters `temp/` and invokes the binary through `PATH`.
- Pre-release checks: run `make format-check`, `make test`, `make race`, `make vet`, `make cross-build`, `make acceptance` and `git diff --check` separately.

### 5. Project Invariants That Must Not Be Broken

1. The default Agent is Codex; Claude Code is selected through an explicit argument.
2. The Agent-native directory only holds `skills/`; other Harness resources go into `.autogo/`.
3. Local modifications, the project docs seed and unrelated services must be preserved.
4. Fail closed when the resource pack path, structure or locale is invalid.
5. Real E2E must use the installed binary and resource pack from `temp/`; it must not sneak-read repository resources.

### 6. External Dependencies, Environment and Sensitive Boundaries

- `AUTOGO_HOME` and `BINDIR` can redirect install locations; tests must use isolated directories.
- Do not write credentials into resources, logs, the Manifest or test fixtures.
- push, merge, release and destructive history rewrites remain human gates.

### 7. Project-Specific Completion Criteria

- Changes must have current test results proportional to the risk.
- Harness body changes must pass resource structure validation and install acceptance.
- When changing the install lifecycle, success, failure, repeated execution, conflicts and recovery must be covered.
- Unrun cross-platform or runtime verification must be explicitly marked as unverified.
