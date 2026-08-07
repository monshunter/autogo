#!/usr/bin/env python3
"""Validate the complete Native-Agent-First Harness structure.

The validator checks structure only. It never decides task risk, creates work
items, or changes project state.
"""
from __future__ import annotations

import argparse
import json
import os
import re
from dataclasses import dataclass, asdict
from pathlib import Path

AGENT_DIR = "{{AGENT_DIR}}"
INSTRUCTIONS_FILE = "{{INSTRUCTIONS_FILE}}"
ROOT_BEGIN = "<!-- AGENT-HARNESS:BEGIN ROOT-CONTRACT -->"
DOCS_BEGIN = "<!-- AGENT-HARNESS:BEGIN DOCS-CONTRACT -->"
DOCS_README_BEGIN = "<!-- AGENT-HARNESS:BEGIN DOCS-README -->"
REQUIRED_SKILL_SECTIONS = {
    "## 目标",
    "## 触发条件",
    "## 输入与发现",
    "## 输出与持久制品",
    "## 副作用与 Human Gate",
    "## 执行步骤",
    "## 验证与完成",
    "## 失败、重试与幂等",
}
EXPECTED_SKILLS = {
    "autogo-change-intake", "autogo-work-continue", "autogo-investigate", "autogo-spec-write", "autogo-spec-review",
    "autogo-solution-design", "autogo-design-review", "autogo-plan-write", "autogo-plan-review", "autogo-change-implement",
    "autogo-tdd", "autogo-change-review", "autogo-e2e-run", "autogo-env-manage", "autogo-deploy", "autogo-change-close",
    "autogo-bug-report", "autogo-session-review", "autogo-harness-init", "autogo-harness-evolve",
}
LIFECYCLE_SKILLS = {
    "autogo-harness-init", "autogo-change-intake", "autogo-work-continue", "autogo-investigate",
    "autogo-spec-write", "autogo-spec-review", "autogo-solution-design", "autogo-design-review",
    "autogo-plan-write", "autogo-plan-review", "autogo-change-implement", "autogo-tdd",
    "autogo-change-review", "autogo-env-manage", "autogo-e2e-run", "autogo-deploy", "autogo-change-close",
}
SKILL_NAME_RE = re.compile(r"^[a-z0-9]+(?:-[a-z0-9]+)*$")
REQUIRED_DOC_WORKSPACES = {
    "architecture", "bugs", "decisions", "harness/evolution", "journal",
    "operations", "plans", "reviews", "scenarios", "specs",
}


@dataclass
class Issue:
    severity: str
    code: str
    message: str
    path: str | None = None


def read(path: Path) -> str:
    return path.read_text(encoding="utf-8") if path.exists() else ""


def parse_scalar_front_matter(text: str) -> dict[str, str]:
    if not text.startswith("---\n"):
        return {}
    end = text.find("\n---\n", 4)
    if end < 0:
        return {}
    result: dict[str, str] = {}
    for line in text[4:end].splitlines():
        if line and not line[0].isspace() and ":" in line:
            key, value = line.split(":", 1)
            result[key.strip()] = value.strip().strip("\"'")
    return result


def iter_component_instructions(root: Path):
    skip = {".git", AGENT_DIR, ".harness", "node_modules", "vendor", ".venv", "venv", "dist", "build"}
    for current, dirs, files in os.walk(root):
        dirs[:] = [name for name in dirs if name not in skip]
        if INSTRUCTIONS_FILE in files:
            yield Path(current) / INSTRUCTIONS_FILE


def validate(root: Path) -> list[Issue]:
    issues: list[Issue] = []
    instructions = root / INSTRUCTIONS_FILE
    if not instructions.exists():
        issues.append(Issue("error", "ROOT_INSTRUCTIONS_MISSING", f"{INSTRUCTIONS_FILE} is missing", INSTRUCTIONS_FILE))
    else:
        root_text = read(instructions)
        if ROOT_BEGIN not in root_text:
            issues.append(Issue("error", "ROOT_BLOCK_MISSING", "Harness root contract block is missing", INSTRUCTIONS_FILE))
        for marker in ("Objective → Plan → Spec", "Plan 管理 Spec 的统一生命周期", "读取或初始化 PROGRESS.md"):
            if marker not in root_text:
                issues.append(Issue("error", "ROOT_LIFECYCLE", f"Harness root lifecycle marker is missing: {marker}", INSTRUCTIONS_FILE))

    skills_root = root / AGENT_DIR / "skills"
    found = {p.parent.name for p in skills_root.glob("*/SKILL.md")} if skills_root.exists() else set()
    for missing in sorted(EXPECTED_SKILLS - found):
        relative = f"{AGENT_DIR}/skills/{missing}/SKILL.md"
        issues.append(Issue("error", "SKILL_MISSING", f"required skill is missing: {missing}", relative))
    for skill_file in sorted(skills_root.glob("*/SKILL.md")) if skills_root.exists() else []:
        text = read(skill_file)
        meta = parse_scalar_front_matter(text)
        skill_name = meta.get("name", "")
        if skill_name != skill_file.parent.name:
            issues.append(Issue("error", "SKILL_NAME", "front matter name does not match directory", str(skill_file.relative_to(root))))
        if not 1 <= len(skill_name) <= 64 or not SKILL_NAME_RE.fullmatch(skill_name):
            issues.append(Issue("error", "SKILL_NAME_FORMAT", "front matter name must follow the Agent Skills naming rules", str(skill_file.relative_to(root))))
        if not meta.get("description"):
            issues.append(Issue("error", "SKILL_DESCRIPTION", "front matter description is required for skill discovery", str(skill_file.relative_to(root))))
        for section in sorted(REQUIRED_SKILL_SECTIONS):
            if section not in text:
                issues.append(Issue("error", "SKILL_SECTION", f"missing section: {section}", str(skill_file.relative_to(root))))
        if skill_name in LIFECYCLE_SKILLS and "Progress" not in text:
            issues.append(Issue("error", "SKILL_LIFECYCLE", "lifecycle skill does not read or write Progress", str(skill_file.relative_to(root))))
        forbidden = [r"\./harness\s+work", r"\./harness\s+doc", r"\./harness\s+component"]
        if any(re.search(pattern, text) for pattern in forbidden):
            issues.append(Issue("error", "USER_CRUD", "skill references a user-facing Harness CRUD command", str(skill_file.relative_to(root))))

    required_templates = {
        f"{AGENT_DIR}/templates/project/PROGRESS.md.tmpl": ("- Plan:", "- Spec:", "## Plan / Spec Registry"),
        f"{AGENT_DIR}/templates/documents/plan.md.tmpl": ("managed_specs:", "Child Spec / Acceptance"),
        f"{AGENT_DIR}/templates/documents/spec.md.tmpl": ("parent_plan:", "AC-001"),
    }
    for relative, markers in required_templates.items():
        template = root / relative
        template_text = read(template)
        if not template.exists():
            issues.append(Issue("error", "LIFECYCLE_TEMPLATE_MISSING", "required lifecycle template is missing", relative))
            continue
        for marker in markers:
            if marker not in template_text:
                issues.append(Issue("error", "LIFECYCLE_TEMPLATE", f"lifecycle template marker is missing: {marker}", relative))

    docs = root / "docs"
    if not docs.exists():
        issues.append(Issue("error", "DOCS_MISSING", "docs workspace root is missing", "docs"))
    else:
        docs_instructions = docs / INSTRUCTIONS_FILE
        if not docs_instructions.is_file():
            issues.append(Issue("error", "DOCS_INSTRUCTIONS_MISSING", f"docs {INSTRUCTIONS_FILE} is missing", str(docs_instructions.relative_to(root))))
        elif DOCS_BEGIN not in read(docs_instructions):
            issues.append(Issue("error", "DOCS_BLOCK_MISSING", f"docs {INSTRUCTIONS_FILE} lacks the Harness docs contract block", str(docs_instructions.relative_to(root))))
        docs_readme = docs / "README.md"
        if not docs_readme.is_file():
            issues.append(Issue("error", "DOCS_README_MISSING", "docs README.md is missing", str(docs_readme.relative_to(root))))
        elif DOCS_README_BEGIN not in read(docs_readme):
            issues.append(Issue("error", "DOCS_README_BLOCK_MISSING", "docs README.md lacks the Harness docs block", str(docs_readme.relative_to(root))))
        for relative in sorted(REQUIRED_DOC_WORKSPACES):
            workspace = docs / relative
            if not workspace.is_dir():
                issues.append(Issue("error", "WORKSPACE_MISSING", "required docs workspace is missing", str(workspace.relative_to(root))))
                continue
            for required in ("README.md", "INDEX.md"):
                path = workspace / required
                if not path.is_file():
                    issues.append(Issue("error", "WORKSPACE_META_MISSING", f"required docs workspace file is missing: {required}", str(path.relative_to(root))))
        for directory in sorted(p for p in docs.rglob("*") if p.is_dir()):
            excluded = {"README.md", "INDEX.md", INSTRUCTIONS_FILE}
            docs_here = [p for p in directory.glob("*.md") if p.name not in excluded]
            if docs_here:
                for required in ("README.md", "INDEX.md"):
                    if not (directory / required).exists():
                        issues.append(Issue("warning", "WORKSPACE_META", f"active docs workspace lacks {required}", str(directory.relative_to(root))))

    # Parent references are checked only when the explicit component template contract is used.
    for local_instructions in iter_component_instructions(root):
        if local_instructions in {instructions, docs / INSTRUCTIONS_FILE} or AGENT_DIR in local_instructions.parts:
            continue
        meta = parse_scalar_front_matter(read(local_instructions))
        if meta.get("kind") == "component-agent-contract":
            parent = meta.get("parent")
            if not parent:
                issues.append(Issue("error", "COMPONENT_PARENT", "component instruction file lacks parent", str(local_instructions.relative_to(root))))
            else:
                parent_path = (local_instructions.parent / parent).resolve()
                try:
                    parent_path.relative_to(root)
                except ValueError:
                    issues.append(Issue("error", "COMPONENT_PARENT_ESCAPE", "parent instruction file points outside project", str(local_instructions.relative_to(root))))
                else:
                    if not parent_path.is_file():
                        issues.append(Issue("error", "COMPONENT_PARENT_MISSING", f"parent instruction file not found: {parent}", str(local_instructions.relative_to(root))))

    legacy_wrapper = root / "harness"
    if legacy_wrapper.exists() and ".harness/runtime/harness_cli.py" in read(legacy_wrapper):
        issues.append(Issue("warning", "LEGACY_RUNTIME", "legacy project-root ./harness control plane remains", "harness"))
    if (root / ".harness" / "runtime" / "harness_cli.py").exists():
        issues.append(Issue("warning", "LEGACY_RUNTIME", "legacy .harness runtime remains", ".harness/runtime/harness_cli.py"))

    # PROGRESS is created by the Agent when the first real work lifecycle starts,
    # not by installation validation. WORKGRAPH remains optional.
    return issues


def main() -> int:
    parser = argparse.ArgumentParser(description="Validate Native-Agent-First Harness structure")
    parser.add_argument("--root", default=".")
    parser.add_argument("--strict", action="store_true", help="Treat warnings as failures")
    parser.add_argument("--json", action="store_true")
    args = parser.parse_args()
    root = Path(args.root).expanduser().resolve()
    issues = validate(root)
    errors = sum(i.severity == "error" for i in issues)
    warnings = sum(i.severity == "warning" for i in issues)
    if args.json:
        print(json.dumps({"errors": errors, "warnings": warnings, "issues": [asdict(i) for i in issues]}, ensure_ascii=False, indent=2))
    else:
        for issue in issues:
            location = f" [{issue.path}]" if issue.path else ""
            print(f"{issue.severity.upper()} {issue.code}{location}: {issue.message}")
        print(f"Harness validation: {errors} errors, {warnings} warnings")
    return 1 if errors or (args.strict and warnings) else 0


if __name__ == "__main__":
    raise SystemExit(main())
