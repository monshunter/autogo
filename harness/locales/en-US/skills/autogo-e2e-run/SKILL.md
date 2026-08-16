---
name: autogo-e2e-run
description: "Runs real user or system end-to-end scenarios and collects Evidence; use for frontend feature acceptance, page or component interaction, visual and responsive changes, real user journeys, browser or desktop UI interaction, core or cross-component paths, when unit and integration tests are insufficient, or when Smoke/E2E is needed before or after deployment."
---
# autogo-e2e-run
## Objective
Run end-to-end verification per real user or system scenarios, collect Evidence, and close the investigate—fix—re-verify loop for failures.
## Inputs and Discovery
- Acceptance scenarios, target environment, test data, and environment entry points
- The current Objective and Plan in Progress; the ACs and Phase Items to verify are read from the formal artifacts
- Related Spec, Plan, risk, and recovery requirements
- Reuse the Scenario matching the path to run when one exists; one-off local verification can run directly from the acceptance objective
- Explicit user-specified constraints on the browser, Chrome Skill, Browser, Computer Use, or other interaction capabilities
- The target URL or application, login/session context, and the browser control and desktop UI control capabilities actually available to the current Agent

## Outputs and Persistent Artifacts
- Scenario-level PASS/FAIL/BLOCKED results
- The interaction capability actually chosen, the reason for the choice, and whether the explicit tool constraints were satisfied
- revision, environment, URL or application, viewport, commands, logs, screenshot/recording references, and key observations
- console/page/network anomalies, API or backend status, and cleanup results
- Failure root-cause candidates and the next route
- Spec ACs, Phase Items, and corresponding Evidence updated only after the scenario passes
- Update the Scenario and Index when they have long-term reuse value; one-off verification only saves the current Evidence

## Side Effects and Human Gate
May operate the authorized test environment, browser, and desktop applications; using a logged-in personal context, expanding website/application/system permissions, production environments, destructive cleanup, Secrets, or irreversible operations must satisfy the corresponding Human Gate. Must not install plugins on its own or modify the user's personal global Harness.

## Execution Steps
1. Confirm the current higher-level Plan from Progress, then read the ACs and Phase Items to verify from the formal Plan/Spec
2. First decide whether the scenario will run repeatedly or needs hand-off across sessions; when it has reuse value, create or update a Scenario; for one-off local verification, use the current acceptance objective and environment facts directly
3. Decide whether the real UI is necessary Evidence for the user outcome; frontend functionality, page/component interaction, visual, responsive, browser compatibility, real journey, or screenshot acceptance requires real UI E2E; pure code/API/documentation results must not mechanically invoke UI capabilities
4. Resolve the actually available capabilities from the current Agent's Skills, plugins, tools, and environment facts; pre-check the target URL or application, revision, environment, login state, website or application authorization, system permissions, and connection status; do not assume an Agent-specific plugin exists, and do not read or record Secrets
5. Apply explicit tool constraints first: user-specified Chrome, Browser, Computer Use, or equivalent capabilities are hard constraints; when the corresponding capability is unavailable, unauthorized, or cannot connect, return `BLOCKED` with the exact recovery conditions and do not silently substitute
6. When no tool is specified, choose the minimal sufficient capability: use dedicated browser control for pure Web interaction; use external browser control when relying on existing tabs, login state, browser profiles, or extensions; use the isolation browser capability recommended by the current Agent for local Web; use desktop UI control only for desktop applications, system dialogs, file pickers, or cross-application steps. Combine both capability classes only when a scenario spans both Web and non-browser UI, and partition their steps in the Scenario
7. Prepare the isolated environment and test data via autogo-env-manage, run the scenario after confirming the starting state, and record the time, revision, inputs, the actual interaction capability, the reason for the choice, URL/application, and viewport
8. Verify the user-visible results, console/page/network anomalies, and API or backend status at the same time; screenshots only prove the visuals, not the full path on their own
9. Only after PASS, check off the corresponding Phase Items and update ACs per the Spec rules; FAIL/BLOCKED stays incomplete with Evidence recorded
10. When application behavior fails, preserve the Evidence and route to autogo-investigate/implement; after the fix, the same acceptance scenario must be re-run, and lower-level tests must not replace re-verification
11. Clean up temporary resources at the end of testing, and update the Scenario, formal artifacts, and Index; the latest Evidence is only referenced in the Scenario, do not copy Operation logs, and do not write scenario details into Progress

## Verification and Completion
- The scenario is reproducible and corresponds to the acceptance criteria
- E2E and Scenarios with long-term reuse value are traceable; one-off local verification is not forced to create documents
- The actual interaction capability matches the scenario needs and explicit tool constraints; when no tool is specified, only the minimal sufficient capability is used
- Evidence is sufficient to distinguish application failures from environment failures
- Evidence records revision, environment, URL/application, viewport, screenshots, console/page/network, API/backend, and the cleanup boundary
- No fabricated screenshots, mocks, unit/integration tests, or UI appearances alone are used to claim real E2E passed
- Spec ACs, Phase Items, and scenario results are consistent; Progress items are checked off only after the entire higher-level Plan completes

## Failure, Retry and Idempotency
`BLOCKED` when the required interaction capability, connection, permissions, authentication, or environment is unavailable; explicit tool constraints must not fall back; after application failures route to autogo-investigate/implement, the same acceptance scenario must be re-run.
- Before repeating, read the current files, Git, and runtime state; do not re-create existing artifacts or re-execute side effects that are already in effect.
- When the same failure recurs, stop mechanical retries and return to `autogo-investigate` or the higher-level design.
- Status and documents are maintained automatically by the Agent; the user is not required to run Harness CRUD commands.
