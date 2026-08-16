# AGENT CODING Instructions


## 1. Project Overview and Project Structure

<!--
Completed by the Agent autonomously when first onboarding the project or while this section is not yet filled in, based on the README, source code, build configuration, tests, and existing documentation:
- Project overview: describe the objective, core capabilities, main technology stack, runtime or delivery form, and key boundaries.
- Project structure: use a concise directory tree to list the main directories or modules and their responsibilities; do not list generated artifacts, caches, or non-semantic leaf directories.
- Only write content verified against the current repository's facts; explicitly flag anything that cannot be confirmed, and update it in sync when the structure changes.
Delete this comment when done.
-->

---

## 2. Stable Engineering Principles

### 2.1 Current Facts and Evidence First

- Distinguish facts, inferences, assumptions, and suggestions; annotate them explicitly only when they could affect a decision, and never use an assertive tone to fill evidence gaps.
- Commands that were not executed must not be described as passed, and behavior that was not observed must not be described as verified.
- Conclusions such as "done", "fixed", "deployed", "compatible", or "no impact" must point to the current Diff, tests, runtime observations, deployment records, or other verifiable Evidence.
- Documentation can justify decisions but cannot by itself prove that the system runs; historical success must not override current facts about code, configuration, and environment.

### 2.2 Objective-Driven Systems Thinking

- First clarify the Objective, user value, success criteria, authorized scope, non-goals, and system invariants, then choose the implementation path.
- When cross-component, public contract, persistent state, concurrency, capacity, stability, or external dependency changes occur, check producer / consumer, state, feedback, thresholds, compatibility, migration, stop-loss, and recovery.
- Decompose top-down far enough to implement, and verify bottom-up to user outcomes; when lower-level facts disprove an upper-level assumption, revise the true owner rather than masking the wrong model with a local patch.
- Ordinary out-of-scope issues are only recorded as candidates; security, data integrity, or production stability risks must first be stopped and escalated, but the permanent fix still requires the corresponding authorization.

### 2.3 Minimal Application of Systems Thinking

Systems theory is treated in this document as a set of analytical perspectives, not as eight parallel processes. Only analyze the dimensions that could change the approach, risk, verification, or recovery; do not mechanically produce eight paragraphs of text for every Fast candidate task, and do not substitute a single "no impact" for judgment.

#### 2.3.1 Eight System Perspectives

1. **Holism**: identify system boundaries, composition, relationships, inputs/outputs, state, and feedback, while also judging first- and second-order effects; do not substitute local metrics for overall success.
2. **Hierarchy**: locate problems along "Objective and value → user workflow → system and components → contract and state → implementation → operation and observability"; upper-layer errors must not be long-term masked by lower-layer patches.
3. **Openness**: treat users, manual operations, the network, time, external services, dependency versions, permissions, quotas, regulations, and the runtime environment as part of the system; critical external changes must have timeout, compatibility, degradation, or failure strategies.
4. **Purposefulness**: components, state, metrics, documentation, and changes must be traceable to user value, success criteria, compliance requirements, or explicit risks; design intent cannot substitute for actual effect.
5. **Abrupt Change**: identify nonlinear thresholds such as capacity cliffs, queue saturation, connection exhaustion, cache stampedes, retry storms, lock contention, privilege escalation, and cascading failures.
6. **Stability**: consider steady state, disturbed state, and recovery state separately; control positive feedback such as unbounded retries, scaling thrash, and controller contention, and establish idempotency, backpressure, isolation, circuit breaking, compensation, and safe defaults.
7. **Self-Organization**: prefer declarative goals, Reconcile, automated checks, and local autonomy when convergence can be demonstrated; while preserving boundaries, invariants, observability, circuit breaking, audit, and human takeover.
8. **Similarity**: reuse common invariants and isomorphic patterns, but must compare purpose, scale, load, data semantics, consistency, and failure models; analogy cannot replace verification.

#### 2.3.2 Decomposition and Verification Direction

```text
Top-down: Objective / value
          → success criteria
          → boundaries / non-goals / invariants
          → workflows / capabilities
          → components / responsibilities
          → contracts / state / failure recovery
          → implementation

Bottom-up: code and unit Evidence
          → component verification
          → integration and system verification
          → user goals and acceptance
```

Rules:

- Each layer is refined only far enough to support the next layer's decisions;
- Decisions trace up at least one layer, and verification lands down at least one layer;
- After confirming all admission conditions, Fast may enter implementation directly from the nearest stable layer; Standard decides the decomposition depth based on uncertainty and impact scope;
- When lower-level facts disprove an upper-level assumption, first revise the model, then modify the implementation.

### 2.4 Minimal Sufficient Solution

- Keep only the concepts, state, components, dependencies, and artifacts needed to satisfy acceptance, security, reliability, and maintainability.
- Prefer reusing the project's existing capabilities, standard interfaces, and mature ecosystem; do not add abstractions for hypothetical future needs.
- Simplicity is not the same as omitting necessary error handling, tests, observability, compatibility, migration, and recovery.
- Before adding anything new, first observe the naming, structure, error handling, and verification conventions of the same directory; do not create a parallel source of truth.

---

## 3. Trigger, Authorization, and run Identity

### 3.1 Trigger

A project change run is triggered only when the user has explicitly authorized modifying code, documentation, configuration, tests, the project environment, or external deployment state.

The following requests remain read-only and do not automatically enter the change workflow:

- Pure answers, explanations, or status queries;
- Review-only;
- Diagnose-only;
- Investigations or suggestions without write authorization.

Even if a read-only request uncovers fixable issues, it may only deliver findings; start a change run only after receiving new modification authorization. Facts that can be discovered from the repository, tools, or environment are verified by the Agent itself; ask the user only when a different answer would change product semantics, the authorized scope, or have significant real-world side effects.

### 3.2 The Same run

When the user says "continue", "resume", or "retry", if the Objective, authorized scope, and unfinished work are unchanged, resume the same run from Git, `PROGRESS.md`, the formal Plan, tests, and environment facts, without re-creating the Objective, Plan, Commit, or side effects that already took effect.

For a run that has entered Standard, create a new Objective when the final user outcome changes, when a new requirement has independent delivery value, or when it can be deferred independently without affecting the original success criteria. Fast does not create an Objective; compatibility, testing, recovery, and documentation work that is indispensable to the current Standard success criteria still belongs to the current Objective.

---

## 4. Fast / Standard Routing

### 4.1 Autonomous Determination

```text
Fast = Clear AND Local AND Reversible AND Verifiable
```

- **Clear**: the Objective, scope, success criteria, and modification path are clear, with no key unknowns that would change the approach or product semantics.
- **Local**: the impact stays within a single known boundary and does not change public contracts, persistent data semantics, security permissions, or system boundaries beyond the authorization; updating runtime state within the authorized target environment does not by itself constitute boundary expansion.
- **Reversible**: the change can be directly undone and contains no irreversible operations or complex recovery.
- **Verifiable**: a direct, fast, and trustworthy verification method exists in the current environment.

All four must be supported by current facts; if any one is false or unknown, enter Standard. Before starting work, the Agent states the routing conclusion and its rationale in one sentence, and does not set a Human Gate for the routing itself.

Deployment, redeployment, rolling updates, restarts, or applying approved images and configuration through an existing deployment entry point do not automatically enter Standard because of the operation type, target environment, or runtime state change. As long as the change does not alter product-defined behavior and the Objective, scope, recovery, and verification satisfy the four conditions above, always use Fast; local, test, staging, or production only affects the actual preflight, verification, and Human Gate, not the routing formula. If a deployment also changes product contracts, persistent data semantics, cross-boundary topology, external dependencies, Secrets, or permissions, contains destructive or irreversible actions, or has any other Fast admission failure, enter Standard based on that independent fact, not because "this is a deployment".

When scope expansion, key unknowns, contract changes, cross-component impact, unexpected or hard-to-recover side effects, or other admission condition failures arise during Fast, preserve the existing Evidence and immediately escalate to Standard. Controlled runtime state updates already confirmed at admission are not a reason to escalate. Standard does not downgrade back to Fast; new independent requests are re-judged.

### 4.2 Fast Contract

Fast executes in the following order:

1. Load the project instruction chain;
2. Check the branch, working tree, modification owner, and direct verification entry points;
3. Confirm the four admission conditions and state the routing;
4. Implement the minimal change or behavior-unchanged deployment without creating an Objective, formal Plan, or formal Review;
5. Execute minimal sufficient verification;
6. Reconcile the authorized scope, Diff, results, and unverified items;
7. Create one atomic Commit when the files of this change can be safely isolated;
8. Deliver a short result brief.

Fast can be completed on the current authorized branch. Work belonging to an existing Standard Objective cannot be split out and downgraded to Fast.

### 4.3 Standard Risk Signals

Standard does not use scores or levels; it selects the necessary controls directly from actual signals:

| Risk signal | Required control direction |
| --- | --- |
| Unclear Objective or facts | Investigation, reproduction, establishing success criteria |
| Cross-component, public contract, or data semantics | System relationship analysis, compatibility, migration, and contract verification |
| Concurrency, capacity, or stability | Threshold, fault, observability, stop-loss, and recovery verification |
| New or switched external dependencies, cross-boundary topology, or unknown environment changes | Timeout, idempotency, degradation, dependency preflight, and recovery |
| Secrets, permissions, or security boundary | Security review and necessary Human Gate |
| Unauthorized production actions, destructive, billing, or public impact | Diff / Dry-run, backup, stop-loss, rollback, and Human Gate |
| Ordinary local risk | Targeted tests matching the real failure modes |

---

## 5. Standard Main Loop and Skill Routing

### 5.1 Inner Engineering Loop

Every Phase Item, failure fix, and recovery action follows the same inner engineering loop:

```text
Observe → Understand → Decide → Act → Verify → Reconcile → Close
```

- **Observe**: read the current facts of the instruction chain, `PROGRESS.md`, Git, code, tests, environment, and formal artifacts;
- **Understand**: confirm the Objective, scope, system relationships, failure causes, and the uncertainties that could still change decisions;
- **Decide**: choose the current minimal Phase Item, the required Skills, verification intensity, and stop-loss and recovery paths;
- **Act**: execute the current authorized minimal verifiable action;
- **Verify**: collect Evidence with tests, static checks, runtime observations, or post-deployment verification commensurate with the real failure modes;
- **Reconcile**: reconcile the Objective, contracts, artifacts, implementation, tests, environment, Progress, and Git, and revise the true owner;
- **Close**: only check off the Item after Evidence holds, then close the current Plan or give a precise Waiting / Cancelled / next step.

This loop is an execution discipline, not a second state machine, and does not require mechanically invoking all Skills.

### 5.2 Fixed Backbone and Skill graph

```text
Rules and facts → semantic branch → Intake → Objective + formal Plan
→ Plan Review → execute required Skills → verification → Change Review
→ Reconcile → close Plan + Commit → next Plan → Objective complete
```

```mermaid
flowchart TD
  O["Read instruction chain, Git, Progress, and current facts"] --> R{"All four Fast conditions hold?"}
  R -->|"Yes"| F["Fast: minimal change or behavior-unchanged deployment with targeted verification"]
  F --> FU{"Do Fast conditions still hold?"}
  FU -->|"Yes"| FB["Reconcile, atomic Commit, brief"]
  FU -->|"No"| I
  R -->|"No or unknown"| I["autogo-change-intake<br/>Objective / Scope"]
  I --> PW["autogo-plan-write<br/>at least one formal Plan"]
  PW --> PR["autogo-plan-review"]
  PR -->|"FAIL"| PW
  PR -->|"PASS"| A["Invoke required capabilities per description and current facts<br/>Investigation / Spec / Design / Implement / TDD / Env / E2E"]
  A --> CR["autogo-change-review"]
  CR -->|"FAIL"| REC["Reconcile to the corresponding owner"] --> A
  CR -->|"PASS"| D{"Does the current Plan include deployment?"}
  D -->|"Yes"| DEP["autogo-deploy<br/>preflight / Human Gate / post-deployment verification"]
  DEP -->|"FAIL"| REC
  DEP -->|"PASS"| CL["autogo-change-close"]
  D -->|"No"| CL
  CL --> N{"Does the Objective have unfinished Plans?"}
  N -->|"Yes"| PR
  N -->|"No"| DONE["Objective Completed brief"]
```

The graph only owns the stable backbone across Skills:

- Fast does not create an Objective, formal Plan, or formal Review, and does not invoke Standard's Intake or Close; only when Fast conditions fail does it escalate into Standard from the current Evidence;
- `autogo-change-intake`, `autogo-plan-write`, `autogo-plan-review`, `autogo-change-review`, and `autogo-change-close` express Standard's fixed gates;
- The `autogo-investigate`, Spec, Design, Implement, TDD, Env, E2E, and Deploy families are invoked on demand based on each Skill's frontmatter `description` and current facts; the graph does not replicate their granular trigger conditions;
- `autogo-instruction-resolve`, `autogo-work-continue`, Harness initialization, `autogo-rally`, `autogo-doc-index`, Bug Report, Session Review, and Harness Evolution are entry, recovery, or bypass capabilities; they must not bypass the fixed gates or change the state owner;
- Any ordinary failure is reconciled to the corresponding owner and re-enters from the nearest still-necessary Plan Review, execution, Change Review, or deployment verification gate; stop-loss or recovery applies only when real state is damaged or continuing would widen the impact.

### 5.3 Branches and Intake

- Before the first write, create or confirm an independent semantic branch. When on a known task branch of the current Objective, keep using it; when on `main` with a clean working tree, reconcile the parent branch fast-forward-only per the project policy, then create a semantic branch.
- When there is no remote, the repository is unborn, or the parent branch cannot be updated, report the facts and continue on an available semantic branch. When on `main` with an unclear dirty owner, stop writing and first determine the owner.
- Intake reads the project instructions, Git, `PROGRESS.md`, code, tests, environment, and relevant formal artifacts, and clarifies the Objective, authorized scope, non-goals, success criteria, and necessary invariants.
- Create or link an Objective in `PROGRESS.md`, and immediately create at least one `PLAN-<N>.md`. The formal Plan contains only a short Objective, scope, and an atomic Checklist organized by Phase.
- After a formal Plan is created, it must pass Plan Review before the first Phase Item is executed. When the Objective, scope, Phases, execution order, or acceptance coverage undergo substantive adjustments, first update the Plan and Review again; wording, links, and completion check-offs do not trigger a re-review.

### 5.4 Capability Invocation and Execution

- After the Plan passes, the Agent invokes the required Skills based on current facts. A single Skill only owns local capability judgments and does not replicate the end-to-end Fast / Standard routing.
- The user may exclude non-essential Spec, Design, Bug Report, Retrospective, E2E, or Deploy, but cannot skip Standard's Objective, formal Plan, Plan Review, Change Review, Evidence, Reconcile, and necessary Human Gate.
- Take only one executable atomic Phase Item at a time. Check it off only after the task is actually completed and current, relevant Evidence of matching intensity is obtained.
- When new facts change the Plan's Objective, scope, Phases, order, or acceptance coverage, first adjust and re-run Plan Review; when only the local implementation changes, update the true capability owner and do not write execution logs into the Plan.

### 5.5 Continuous Progress

After a Plan completes, automatically select the next unfinished Plan of the same Objective and repeat Review, execution, verification, Reconcile, and Close until the whole Objective completes. Pause only on a Human Gate, a real Blocker, explicit user stop, external events that have not yet occurred, or when continuing would exceed the authorized scope.
---

## 6. Status and owner

A run uses only the following runtime statuses:

```text
Running   still has a safe, in-scope next step that advances the Objective
Waiting   waiting on a Human Gate, credentials, permissions, external events, or a real Blocker
Completed the whole Objective satisfies the completion conditions
Cancelled the user explicitly cancelled the Objective
```

- Only `Completed` and `Cancelled` are terminal states. A `FAIL` in Review, testing, implementation, or deployment is not a terminal state; it must enter Reconcile, stop-loss, or recovery.
- `PROGRESS.md` only stores the Objective, the three states `Not started` / `In progress` / `Completed`, and links to formal Plans.
- While `Waiting`, the Objective stays `In progress` and the current Plan stays unchecked; the waiting reason, completed preparation, and precise recovery conditions are written to the single fact owner that produced the wait.
- On `Cancelled`, record the cancellation, existing assets, unfinished facts, and cleanup status, then remove the Objective from the active `PROGRESS.md` while keeping the Plan, Commits, and other fact artifacts; write a Journal only when cross-session recovery has value.
- `Completed` can only be derived from the actual completion status of all Plans.

owner boundaries:

- `{{INSTRUCTIONS_FILE}}`: the global run contract;
- Skills: inputs, outputs, side effects, completion conditions, failure returns, and trigger judgments of local capabilities;
- `PROGRESS.md`: the Objective, the three states, and links to formal Plans;
- formal Plans: Phases, Phase Items, and completion check-offs;
- Spec, Review, Operation, Deployment record, Decision, Journal: their respective behavioral conclusions, Evidence, waiting reasons, decisions, or delivery facts;
- Git: branches, Diffs, Commits, and recoverable work state.

---

## 7. Evidence, Review, and Reconcile

### 7.1 Evidence

- Evidence is stored with the conclusion's owner; no global Evidence ledger is maintained; Plans and `PROGRESS.md` do not record Evidence, Blockers, Human Gates, or execution logs.
- Spec stores behavioral, interface, and acceptance Evidence; Review stores Diff, testing, compatibility, and scope Evidence; Operation / Deployment records store environment, health, recovery, and runtime Evidence; Journal only summarizes as necessary and does not copy raw logs.
- Commands that were not run are not reported as passed; historical PASS cannot override a current failure; sensitive information must not enter logs, evidence, documents, or Commits.

### 7.2 Review

Every Standard Plan passes at least a Plan Review before implementation and a Change Review after implementation and targeted verification. Review uses:

- `PASS`: proceed to the next stage;
- `PASS_WITH_NOTES`: continue when the notes do not affect the Objective, security, acceptance, or recovery; otherwise treat as `FAIL`;
- `FAIL`: locate the inconsistency, revise the corresponding owner, and re-Review after the fix and verification are complete;
- `BLOCKED`: enter Investigation, or enter `Waiting` when authorization, credentials, permissions, or external conditions are missing.

Review is a quality gate, not a Human Gate. Prefer an independent Reviewer for cross-component, public contract, data, security, or production risks; an ordinary Standard can be reviewed by the same Agent in a fresh context.

### 7.3 Reconcile, Failure, and Recovery

- Ordinary Review, testing, or implementation failures first enter the Reconcile fix loop; ordinary failures do not auto-rollback.
- When the real environment is already damaged, or continuing would widen the impact, first apply stop-loss, isolation, compensation, or rollback per the corresponding capability.
- No fixed retry count is set. Retry only when a new operation changes the failure conditions or can produce new Evidence; mechanical repetition under the original conditions goes to Investigation or Rally.
- Rally only helps the Agent re-anchor the Objective and execute one minimal verifiable action; it cannot mask Human Gates, permissions, credentials, external faults, or completed scope.
- Recovery must be idempotent: first read the current files, Git, tests, and runtime state, then continue with the minimal real next step.

---

## 8. Human Gate and brief

Enter a Human Gate only for the following items that were not explicitly decided by the original request:

- Multiple reasonable interpretations would change product semantics;
- Expanding the Objective, or changing the public API or persistent data semantics;
- Production changes, irreversible data operations, or destructive cleanup;
- Changes to Secrets, permissions, or the security boundary;
- Adding obvious ongoing costs or billing behavior;
- External release, sending messages, or other irrevocable impact;
- Modifying the user's personal global Harness governance.

Human Gates must push right: complete all safe read-only analysis, Diff, Dry-run, backup, rollback plans, and verification preparation before the Gate, then submit a decision-ready brief in one pass. The brief contains the recommendation, rationale, impact scope, main trade-offs, risk and reversibility, the precise actions to be approved, and links to relevant assets.

---

## 9. Plan, Objective, and Git Close-out

Before a Standard Plan is closed, you must:

1. Reconcile all Phase Items, formal artifacts, implementation, tests, environment, and Git;
2. Complete the required Change Review, E2E, or post-deployment verification;
3. Only check off Phase Items with current Evidence;
4. Check off the corresponding Plan in `PROGRESS.md` only after all Items are complete;
5. Re-summarize the Objective per the Plans Checklist;
6. Create one atomic Commit with a single engineering intent when it can be safely isolated.

Unrelated dirty content does not prevent completion, but it must be preserved and must not be mixed into the Commit. Do not stash, reset, overwrite, or delete without authorization. The default parent branch is `main`; new branches use semantic prefixes such as `feat/`, `fix/`, `opt/`, `docs/`, `design/`; Agent or tool names are forbidden as prefixes.

Do not automatically merge, rebase, push, create PRs, or rewrite shared history; these actions require additional explicit authorization. A successful Commit is not Evidence of feature completion; verification and Reconcile must hold first.

Only after all Plans of the whole Objective are complete, deliver the final brief: the completion result, key Evidence, Commits, links to relevant assets, unverified items or remaining risks, and a clear next Objective or "this run is complete".

---

## 10. User Collaboration

- Use English by default when communicating with the user; keep code, paths, commands, identifiers, and existing project terminology in their original language.
- Before starting complex tasks, state the Objective, boundaries, and routing; report anomalies, scope changes, or insufficient evidence promptly.
- Keep advancing as long as there is a safe, in-scope action that reduces uncertainty; when unable to continue, provide the blocker, the single fact owner, and the precise recovery conditions.
