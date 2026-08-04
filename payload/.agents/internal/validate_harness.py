#!/usr/bin/env python3
"""Validate the minimal Native-Agent-First Harness structure.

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

ROOT_BEGIN = "<!-- AGENT-HARNESS:BEGIN ROOT-CONTRACT -->"
DOCS_BEGIN = "<!-- AGENT-HARNESS:BEGIN DOCS-CONTRACT -->"
CLAUDE_BEGIN = "<!-- AGENT-HARNESS:BEGIN CLAUDE-BRIDGE -->"
REQUIRED_SKILL_SECTIONS = {
    "## 目标",
    "## 触发条件",
    "## 输入与发现",
    "## 输出与持久制品",
    "## 副作用与 Human Gate",
    "## 执行步骤",
    "## 验证与完成",
    "## 失败、重试与幂等",
    "## 后续路由",
}
EXPECTED_SKILLS = {
    "change-intake", "work-continue", "investigate", "spec-write", "spec-review",
    "solution-design", "design-review", "plan-write", "plan-review", "change-implement",
    "tdd", "change-review", "e2e-run", "env-manage", "deploy", "change-close",
    "bug-report", "session-review", "harness-init", "harness-evolve",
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
            result[key.strip()] = value.strip().strip('"\'')
    return result


def iter_component_agents(root: Path):
    skip = {".git", ".agents", ".claude", ".harness", "node_modules", "vendor", ".venv", "venv", "dist", "build"}
    for current, dirs, files in os.walk(root):
        dirs[:] = [name for name in dirs if name not in skip]
        if "AGENTS.md" in files:
            yield Path(current) / "AGENTS.md"


def validate(root: Path) -> list[Issue]:
    issues: list[Issue] = []
    agents = root / "AGENTS.md"
    if not agents.exists():
        issues.append(Issue("error", "ROOT_AGENTS_MISSING", "AGENTS.md is missing", "AGENTS.md"))
    elif ROOT_BEGIN not in read(agents):
        issues.append(Issue("error", "ROOT_BLOCK_MISSING", "Harness root contract block is missing", "AGENTS.md"))

    version = root / ".agents" / "VERSION"
    if not version.exists():
        issues.append(Issue("error", "VERSION_MISSING", ".agents/VERSION is missing", ".agents/VERSION"))

    skills_root = root / ".agents" / "skills"
    found = {p.parent.name for p in skills_root.glob("*/SKILL.md")} if skills_root.exists() else set()
    for missing in sorted(EXPECTED_SKILLS - found):
        issues.append(Issue("error", "SKILL_MISSING", f"required skill is missing: {missing}", f".agents/skills/{missing}/SKILL.md"))
    for skill_file in sorted(skills_root.glob("*/SKILL.md")) if skills_root.exists() else []:
        text = read(skill_file)
        meta = parse_scalar_front_matter(text)
        if meta.get("name") != skill_file.parent.name:
            issues.append(Issue("error", "SKILL_NAME", "front matter name does not match directory", str(skill_file.relative_to(root))))
        if not meta.get("description"):
            issues.append(Issue("error", "SKILL_DESCRIPTION", "front matter description is required for skill discovery", str(skill_file.relative_to(root))))
        if 'native-agent-first: "true"' not in text:
            issues.append(Issue("warning", "SKILL_NATIVE_FLAG", "metadata.native-agent-first should be true", str(skill_file.relative_to(root))))
        for section in sorted(REQUIRED_SKILL_SECTIONS):
            if section not in text:
                issues.append(Issue("error", "SKILL_SECTION", f"missing section: {section}", str(skill_file.relative_to(root))))
        forbidden = [r"\./harness\s+work", r"\./harness\s+doc", r"\./harness\s+component"]
        if any(re.search(pattern, text) for pattern in forbidden):
            issues.append(Issue("error", "USER_CRUD", "skill references a user-facing Harness CRUD command", str(skill_file.relative_to(root))))


    claude_file = root / "CLAUDE.md"
    if not claude_file.exists() or CLAUDE_BEGIN not in read(claude_file):
        issues.append(Issue("warning", "CLAUDE_BRIDGE", "Claude compatibility bridge is missing", "CLAUDE.md"))
    claude_skills = root / ".claude" / "skills"
    expected_claude_skills = EXPECTED_SKILLS | {"continue", "evo"}
    for name in sorted(expected_claude_skills):
        wrapper = claude_skills / name / "SKILL.md"
        if not wrapper.exists():
            issues.append(Issue("warning", "CLAUDE_SKILL", f"Claude skill adapter is missing: {name}", str(wrapper.relative_to(root))))
        else:
            wrapper_meta = parse_scalar_front_matter(read(wrapper))
            if wrapper_meta.get("name") != name or not wrapper_meta.get("description"):
                issues.append(Issue("warning", "CLAUDE_SKILL_META", f"Claude skill adapter metadata is invalid: {name}", str(wrapper.relative_to(root))))

    docs = root / "docs"
    if docs.exists():
        docs_agents = docs / "AGENTS.md"
        if docs_agents.exists() and DOCS_BEGIN not in read(docs_agents):
            issues.append(Issue("warning", "DOCS_BLOCK_MISSING", "docs AGENTS exists without Harness docs contract block", "docs/AGENTS.md"))
        for directory in sorted(p for p in docs.rglob("*") if p.is_dir()):
            docs_here = [p for p in directory.glob("*.md") if p.name not in {"README.md", "INDEX.md", "AGENTS.md"}]
            if docs_here:
                for required in ("README.md", "INDEX.md"):
                    if not (directory / required).exists():
                        issues.append(Issue("warning", "WORKSPACE_META", f"active docs workspace lacks {required}", str(directory.relative_to(root))))

    # Component AGENTS parent references are checked only when the explicit template contract is used.
    for local_agents in iter_component_agents(root):
        if local_agents in {agents, docs / "AGENTS.md"} or ".agents" in local_agents.parts:
            continue
        meta = parse_scalar_front_matter(read(local_agents))
        if meta.get("kind") == "component-agent-contract":
            parent = meta.get("parent")
            if not parent:
                issues.append(Issue("error", "COMPONENT_PARENT", "component AGENTS lacks parent", str(local_agents.relative_to(root))))
            else:
                parent_path = (local_agents.parent / parent).resolve()
                try:
                    parent_path.relative_to(root)
                except ValueError:
                    issues.append(Issue("error", "COMPONENT_PARENT_ESCAPE", "parent AGENTS points outside project", str(local_agents.relative_to(root))))
                else:
                    if not parent_path.is_file():
                        issues.append(Issue("error", "COMPONENT_PARENT_MISSING", f"parent AGENTS not found: {parent}", str(local_agents.relative_to(root))))

    legacy_wrapper = root / "harness"
    if legacy_wrapper.exists() and ".harness/runtime/harness_cli.py" in read(legacy_wrapper):
        issues.append(Issue("warning", "LEGACY_RUNTIME", "legacy project-root ./harness control plane remains", "harness"))
    if (root / ".harness" / "runtime" / "harness_cli.py").exists():
        issues.append(Issue("warning", "LEGACY_RUNTIME", "legacy .harness runtime remains", ".harness/runtime/harness_cli.py"))

    # PROGRESS and WORKGRAPH are intentionally optional.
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
