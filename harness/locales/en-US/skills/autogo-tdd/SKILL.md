---
name: autogo-tdd
description: "Deliver testable behavior with failing tests, minimal implementation and safe refactoring; use when adding behavior, fixing a reproducible bug, or protecting a refactoring."
---
# autogo-tdd
## Objective
Establish an executable behavior contract through failing tests, minimal implementation and safe refactoring, reducing the Agent's self-confirmation bias.
## Inputs and Discovery
- Fast's lightweight behavior objective, or the current Objective, reviewed formal Plan, Phase Item, Spec and AC ID in Standard
- Behavior acceptance, the existing test framework and a minimal reproduction

## Outputs and Persistent Artifacts
- Test Evidence that fails first and then passes
- Minimal implementation and necessary refactoring
- Notes on uncovered risks
- Spec ACs and Phase Items updated after Red/Green holds in Standard; Fast creates no planning state

## Side Effects and Human Gate
Modifies test and implementation files; does not cross the deployment Human Gate.

## Execution Steps
1. Confirm the current route; Fast locks the lightweight behavior objective, Standard confirms the current Phase Item and AC ID from Progress, the formal Plan/Spec and Plan Review
2. Write or locate the minimal failing test and confirm the failure reason is correct, recording Red Evidence
3. Implement the minimal code that makes the test pass, recording Green Evidence
4. Refactor duplication and code smells under test protection
5. Run the relevant test suite, widening the regression scope if necessary
6. After Red/Green and regression verification hold, only Standard checks off the corresponding Phase Item and updates ACs per the Spec rules; Fast keeps only the test Evidence and creates no Progress/Plan/Review
7. Do not fake TDD for side effects that are hard to test; keep them unchecked and switch to contract, integration or E2E

## Verification and Completion
- The test genuinely exposes the target problem before the fix
- The pass is not caused by deleted assertions, skipped tests or wrong Mocks
- Tests focus on behavior rather than worthless implementation details
- Standard's Phase Item and related Spec AC states are consistent with the current Red/Green results; Fast produced no planning state

## Failure, Retry and Idempotency
When a trustworthy unit test cannot be constructed, state the reason explicitly and escalate to integration/E2E verification.
- Before repeating execution, read the current files, Git and runtime state; do not re-create artifacts that already exist or re-execute side effects that already took effect.
- When the same failure appears again, stop mechanical retries and return to `autogo-investigate` or the higher-level design.
- State and documents are maintained automatically by the Agent; users are not asked to run Harness CRUD commands.
