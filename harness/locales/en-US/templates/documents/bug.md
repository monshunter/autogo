# BUG-001: English templates mixed with Chinese headings and unresolved variables

> This is a complete Bug record example. A real record must use the reproduction results, code locations, and verification evidence of the current failure.

## Symptom and Impact

The installed `.autogo/templates/` contains both English and Chinese headings and keeps double-brace variables such as title and date. When the Agent only reads the template, it cannot tell what the final document should look like.

The impact scope includes all workflows that rely on these templates to create Plan, Spec, Review, and operation records.

## Timeline and Reproduction

1. Install the AutoGo Harness.
2. Open `.autogo/templates/documents/adr.md.tmpl`.
3. Chinese subsections and unresolved variables are visible, and the file itself has no complete example content.

## Root Cause and Contributing Factors

The root cause is that "reference materials for the Agent to understand" were mistakenly modeled as "text fragments for a script to render." Validation further cemented this design by using variables and Front Matter fields as markers.

## Fix

- Change the templates to complete English reference examples at fixed paths.
- Remove Front Matter, placeholders, and empty sections from the templates.
- Update the resource manifest, validator, and install acceptance so they verify example structure instead of rendering fields.

## Verification Evidence

| Check | Expected Result |
|---|---|
| Search for `.tmpl` | No matching files in the template directory |
| Search for double-brace variables | No matching content in the template directory |
| English structure check | All examples use English headings and descriptions |
| Install acceptance | Both Codex and Claude Code install the same set of fixed reference files |

## Prevention and Evolution Candidates

When adding reference materials, first confirm whether the consumer is an Agent or a renderer. Introduce variables only when a real runtime needs interpolation; materials intended purely for reading and imitation must provide complete examples.
