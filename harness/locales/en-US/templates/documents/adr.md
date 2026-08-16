# ADR-001: Templates adopt complete reference examples

> This is a structural reference, not a fill-in-the-blank file. When creating a real ADR, rewrite the content based on project facts; do not copy the example conclusion.

## Background

The project's original templates relied on YAML Front Matter and placeholder variables. The Agent had to guess the rendering rules first and then fill in many empty sections, making it hard to understand from the template itself what a qualified ADR should contain.

## Decision

Templates change to complete English examples with fixed filenames. The examples directly demonstrate context, decision, alternatives, impact, and review conditions, without requiring a script to replace variables.

## Alternatives

Two options were compared this time: keeping the generation model and maintaining two sets of materials at the same time.

### Keep the placeholder template

The advantage is easy mechanical generation; the disadvantage is that the template cannot be read directly outside the script and cannot demonstrate content quality.

### Maintain both the template and the examples

The advantage is that it serves both generation and reading; the disadvantage is that it creates two sources of facts that must stay in sync, which drifts easily.

## Impact

- When creating documents, the Agent must actively read facts and organize content by following the examples.
- The installer is only responsible for distributing reference files; it does not participate in generating document content.
- Template structure changes can be verified through content review and install acceptance.

## Verification and Review Conditions

- The template directory contains no `.tmpl` files or double-brace placeholders.
- No English template contains a whole section of Chinese heading or description.
- If document fields that must be stably consumed by machines appear in the future, first prove that the body text cannot express them, then review the structured contract separately.
