# Agent-managed project knowledge

This directory is maintained jointly by the project and the Agent, and stores long-lived Spec, design, decision, plan, retrospective, and runtime knowledge.

- The installer initializes all standard sub-workspaces in one pass, and each workspace ships with its own `README.md` and `INDEX.md`;
- Initialization files are created only when missing, then belong to the project; repeated installs do not overwrite existing content;
- Users state their goals in natural language and do not need to run document CRUD commands;
- The Agent automatically creates, updates, indexes, and archives artifacts based on the Fast / Standard routing, actual risk signals, and task context; Fast does not create Objectives, Plans, or Reviews;
- The root `PROGRESS.md` only tracks the Objective's three states and the embedded Plans Checklist; formal Plans use a single-file Checklist organized by Phase and do not split out a second status file;
- Spec, Design, Scenario, Journal, and Evolution are created only when the current task genuinely has long-term value, and follow the project's existing documentation conventions;
- Complete reference examples are installed by AutoGo into `.autogo/templates/`; the Agent adapts them against real project facts and does not copy the sample facts.
