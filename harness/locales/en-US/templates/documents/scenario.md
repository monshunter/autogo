# SCN-001: Agent creates a Spec by referencing complete examples

> This is a structural example of a real E2E scenario document. Code tests, fixtures, or a mock backend cannot replace E2E evidence from a running system.

Status: `ready`

Linked acceptance: [SPEC-001 AC-003](../specs/SPEC-001.md#acceptance-criteria)

## User and System Objective

The user only describes "add an acceptable spec for upload failures." The Agent should understand how a qualified Spec is written from the installed reference materials and create the document based on project facts, without requiring the user to fill in template variables.

## Preconditions

- Role: a maintainer who has been authorized to write to the project.
- User outcome: an acceptable Spec is obtained without filling in template variables.
- AutoGo is installed into the test project.
- `.autogo/templates/documents/spec.md` exists and is readable.
- The project already has `PROGRESS.md` and a current Plan.
- The `docs/specs/` workspace is initialized.

## Interaction Capabilities

- Target interface: not applicable; this scenario only verifies the Agent creating project documents, with no browser or desktop UI required.
- Explicit tool constraints: none.
- Required capabilities: project files and command entry points. If the scenario includes a real UI, this section must be changed to the actual URL or application, login context, browser control, or desktop UI control requirements, and must keep the tools the user explicitly specified.

## Operation Steps

1. The user describes the objective and constraints of the upload failure to the Agent.
2. The Agent confirms the current Objective/Plan from Progress, then reads the Plan, code facts, and the Spec reference examples.
3. If the behavior contract truly needs long-term maintenance, the Agent creates or updates the Spec, stating normal behavior, failure boundaries, non-goals, and acceptance items; otherwise, it directly updates the code and test fact owners.
4. The Agent updates the current Plan and document index; Progress is updated only when the Objective status or the embedded Plans Checklist changes.

## Expected Results

- UI: not applicable; this scenario makes no browser-result claims.
- API/CLI: the new Spec created by the Agent contains no unresolved variables or example project facts.
- Document status: when a Spec exists, every acceptance item can be verified through API or browser behavior, and acceptance items without evidence remain incomplete.
- Background status: Progress is updated only when the Objective or the Plans Checklist changes, and the Index is consistent with the body text.

## Automation Entry Point

Execute the Harness install acceptance; must not claim the real user scenario passes based on code tests alone.

## Evidence

The latest Evidence only cites the corresponding Operation or Review: save the path of the Spec the Agent created or updated, the current Plan diff, and the index diff; if the Objective status or the embedded Plans Checklist changes, also save the Progress diff. If real UI acceptance was executed, additionally record the actual interaction capabilities, the reason for the choice, revision, URL/application, viewport, screenshots, console/page/network anomalies, API/background status, and cleanup results, without copying raw logs.

## Cleanup

The test project lives in an isolated `temp/`. After the scenario ends, keep the acceptance artifacts the user requested; do not delete the source repository or unrelated project data.

On failure, restore the isolated test project to its snapshot from before the scenario started; when cleanup completion cannot be proven, mark `BLOCKED` and do not keep reusing the polluted environment.
