---
name: autogo-solution-design
description: "Design the smallest system solution that satisfies the Spec, covering components, contracts, state, failure, and rollback; use when building from scratch, across components, public contracts, persistent state, new infrastructure, or when the existing architecture cannot support the approved Spec."
---
# autogo-solution-design
## Objective
Turn the approved behavioral spec into a minimally sufficient system organization, covering components, contracts, state, failure, operations, and rollback.
## Inputs and Discovery
- Current Objective and Plan in Progress; the approved or sufficiently stable Spec is read from formal artifacts
- Existing system architecture, code boundaries, runtime constraints, and ecosystem capabilities
- Risk, cost, security, compatibility, and migration requirements
- Design decisions the current task has confirmed must be preserved long-term

## Outputs and Persistent Artifacts
- Solution Design and necessary ADRs
- System context, component responsibilities, dependency directions, interfaces, data, and state models
- Failure recovery, security, observability, migration, deployment, and rollback plans
- Key trade-offs, assumptions, and risks pending verification
- Risks and next steps written into the Design/ADR and the index

## Side Effects and Human Gate
Modifies design documents; must not directly implement production side effects.

## Execution Steps
1. Confirm the current upper-level Plan from Progress, then lock the design scope from formal artifacts; do not expand the design for out-of-scope work
2. First confirm whether the technical solution must outlive a single implementation; when the existing architecture and code already carry a local change, stop and do not create a Design
3. Prefer updating or referencing the existing architecture owner; create a new one only when a new independent system boundary has no owner, and follow the project's existing identity and status conventions
4. Start from the Objective, the approved Spec, boundaries, and system invariants
5. Take stock of the project's existing capabilities and mature ecosystem to avoid rebuilding
6. Design capabilities and flows first, then settle on component responsibilities and contracts
7. Clarify state, concurrency, consistency, failure, recovery, and observability
8. Define migration, compatibility, deployment, and rollback
9. Create ADRs only for critical, irreversible trade-offs
10. Update the Design/ADR and index, then enter autogo-design-review; do not write design stages or details into Progress

## Verification and Completion
- Each component has a single clear responsibility
- No dual sources of truth and no circular dependencies
- The solution satisfies the Spec with minimally sufficient complexity
- Key risks have verification and rollback paths
- The design scope is consistent with the current Objective/Plan and the formal artifacts
- Each architecture boundary has a single clear fact owner, and the Plan does not duplicate long-term Design content

## Failure, Retry and Idempotency
Return to autogo-investigate when key facts are unknown; return to autogo-spec-write when key product semantics are not yet approved.
- Read the current files, Git, and runtime status before re-running; do not re-create existing artifacts or re-execute side effects that have already taken effect.
- When the same failure recurs, stop mechanical retries and return to `autogo-investigate` or the upper-level design.
- Status and documents are maintained automatically by the Agent; the user is not required to run Harness CRUD commands.
