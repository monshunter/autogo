# Personal Agent Harness

This directory holds the non-Skill Harness resources that AutoGo installs into the project. Skills only go into the chosen native Agent's standard discovery directory; complete reference examples, manifests, and instructions are kept together in the project's `.autogo/`.

## Key Boundaries

- The chosen native Agent is the single control plane;
- The root directories of Codex's `.agents/` and Claude Code's `.claude/` each contain only a `skills/` directory; AutoGo does not add other structure to the Agent's native directories;
- There is no concise/full mode toggle; this complete set of capabilities is always used after installation;
- The project-root `./harness` is not installed, and users are not required to perform Work/Doc/Component CRUD;
- Skills automatically maintain the necessary documentation and progress based on context;
- Each Skill independently owns its own `scripts/`, `references/`, or `assets/` and must not depend on a shared `internal/` helper directory;
- `.autogo/` does not enable persistent backups or conflict directories; installation failures rely on transactional rollback; the chosen Agent's root governance file and other AutoGo-managed files are overwritten whole-file per resource pack on every install, while docs managed blocks only replace the block body and preserve project content outside the block;
- The project-root globally unique `PROGRESS.md`, like the standard docs sub-workspace README/INDEX, is initialized only when missing; existing seeds belong to the project and are not overwritten by repeated installs, and the installer does not generate `WORKGRAPH.yaml` or corresponding templates;
- The install transaction is responsible for the structural validation of resources and on-disk results; installed Skills do not check the Harness itself, fixed copy, or process completeness.

## Entry Points

- Engineering governance: the project-root `AGENTS.md` or `CLAUDE.md`, fully managed by AutoGo;
- Codex Skills: `.agents/skills/autogo-<name>/`;
- Claude Code Skills: `.claude/skills/autogo-<name>/`;
- Global change loop: the project-root Agent instruction file's Fast / Standard, inner engineering loop, and the compact Standard Skill graph;
- Skill discovery and triggering: only the frontmatter `name` and `description` are read; the body is loaded only after a match and is responsible for the execution contract, while the root graph only maintains fixed gates, capability grouping, and failure routing, without replicating each Skill's granular trigger conditions;
- Real UI E2E: `autogo-e2e-run` selects the current Agent's browser or desktop UI control capability based on the scenario and explicit tool constraints; it fails closed when capability, permissions, authentication, or environment are insufficient, and does not automatically install plugins;
- Complete reference examples: `.autogo/templates/`;
- Install manifest: `.autogo/manifests/`;
- Skill-bundled resources: the `scripts/`, `references/`, `examples/`, or `assets/` inside the corresponding Skill directory.
