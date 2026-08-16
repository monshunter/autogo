# docs-scope Agent Contract

This directory holds persistent, reviewable, version-controlled project knowledge. The installer creates the full standard workspace skeleton; the Agent creates concrete artifacts based on real work and does not pre-fabricate task content.

## Rules

1. The standard docs sub-workspaces and their `README.md` and `INDEX.md` are initialized by the installer when missing; existing content belongs to the project, and repeated installs must not overwrite it. New non-standard workspaces must originate from real domain boundaries and be created directly by the Agent based on project facts.
2. `README.md` describes the purpose, permitted artifacts, naming, lifecycle, responsible Skill, and archival rules; `INDEX.md` only serves as a dynamic index and does not repeat the body text.
3. Documentation expresses relationships primarily through stable file names, top-level headings, and in-body links, without requiring uniform Front Matter, identity fields, or status models; follow the project's existing conventions rather than formalizing for its own sake.
4. Spec, Design, ADR, Plan, Review, Bug, Scenario, Operation, Journal, and Evolution each keep their own responsibility boundaries; a Plan only owns the current decision and change, not long-term Spec/Design; Scenario defines reusable real scenarios, Operation/Review stores the current revision's Evidence, and Journal only stores delivery and recovery summaries.
5. Review documents record only findings and conclusions by default and do not implicitly modify the reviewed object during the review.
6. Outdated Spec/Design keeps its superseding relationship in the project's existing way; do not silently delete historical decisions, and do not batch-migrate them for a uniform format.
7. The index is updated automatically by the Agent; it can be edited directly or by invoking `autogo-doc-index` and its bundled scripts. Users must not be asked to maintain it manually.
8. Large logs, screenshots, recordings, and binary artifacts are not placed directly in docs; documents only keep references and summaries.
9. Document conclusions must distinguish facts, assumptions, suggestions, and Evidence.
10. When the current component has a more specific `{{INSTRUCTIONS_FILE}}`, the related documents also follow its domain rules.
11. The root `PROGRESS.md` only tracks the Objective's three states and the embedded Plans Checklist. A formal Plan is a single-file Checklist organized by Phase; a Phase is a small goal, an Item is an atomic task, and these lower-level tasks are not written into Progress.
12. Plans and Checklists are not split apart. When Spec/Design needs to be referenced, keep only a short link in the corresponding Phase; a Plan does not store implementation process, verification records, or extra state. An Item may be checked off only after it is actually completed. A Standard formal Plan must pass Plan Review before the first Item after it is created or substantively adjusted.
13. A Review must be bound to the reviewed artifact's ID and revision and use `PASS`, `PASS_WITH_NOTES`, `FAIL`, or `BLOCKED`. A Review PASS only means the artifact may move to the next stage; it does not replace delivery acceptance and does not directly check off the Plan in Progress; a `FAIL` returns to the corresponding owner to Reconcile, fix, verify, and re-Review.
14. Spec, Design, Scenario, Journal, and Evolution are created only when the current task genuinely has long-term contract, reuse, recovery, or evolution value; they do not exist to prove that the Harness process is complete.
15. Review and Close only check the scope, correctness, risk, and Evidence of the current user task, not the Harness installation, fixed Skill copy, or unrelated process artifacts.
