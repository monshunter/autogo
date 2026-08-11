#!/usr/bin/env python3
"""Validate the document trace required before a Standard Plan closes."""
from __future__ import annotations

import argparse
import json
import re
from dataclasses import asdict, dataclass
from pathlib import Path

PLAN_ID_RE = re.compile(r"PLAN-\d+")
SCENARIO_ID_RE = re.compile(r"SCN-\d+")
EVOLUTION_ID_RE = re.compile(r"EVO-\d+")
MARKDOWN_LINK_RE = re.compile(r"\[[^\]]+\]\(([^)]+\.md(?:#[^)]*)?)\)")
E2E_MARKER_RE = re.compile(
    r"(?:\bE2E\b|\bChrome\b|浏览器|\bsmoke\b|\bfrom-zero\b|\brestart\b|重启|生命周期|\blifecycle\b|部署后)",
    re.IGNORECASE,
)


@dataclass(frozen=True)
class Issue:
    severity: str
    code: str
    message: str
    path: str | None = None


def read(path: Path) -> str:
    return path.read_text(encoding="utf-8") if path.is_file() else ""


def relative(root: Path, path: Path) -> str:
    try:
        return path.relative_to(root).as_posix()
    except ValueError:
        return str(path)


def issue(mode: str, code: str, message: str, path: str | None = None) -> Issue:
    return Issue("error" if mode == "strict" else "warning", code, message, path)


def resolve_local_link(root: Path, source: Path, href: str) -> Path | None:
    target = href.split("#", 1)[0].strip().strip("<>")
    if not target or "://" in target or target.startswith("mailto:"):
        return None
    candidate = (source.parent / target).resolve()
    try:
        candidate.relative_to(root)
    except ValueError:
        return None
    return candidate


def linked_markdown(root: Path, source: Path, text: str, workspace: str) -> list[Path]:
    links: list[Path] = []
    for href in MARKDOWN_LINK_RE.findall(text):
        target = resolve_local_link(root, source, href)
        if target is not None and f"/{workspace}/" in f"/{relative(root, target)}":
            links.append(target)
    return links


def section(text: str, heading: str) -> str:
    match = re.search(
        rf"(?ims)^##\s+{re.escape(heading)}\s*$\n(.*?)(?=^##\s+|\Z)",
        text,
    )
    return match.group(1).strip() if match else ""


def plan_id(path: Path, text: str) -> str:
    match = PLAN_ID_RE.search(path.name) or PLAN_ID_RE.search(text)
    return match.group(0) if match else path.stem


def progress_plans(root: Path) -> list[Path]:
    progress = read(root / "PROGRESS.md")
    objectives = progress.split("## Objectives", 1)[1] if "## Objectives" in progress else progress
    plans: list[Path] = []
    for checked, href in re.findall(
        r"(?m)^- \[([xX])\] \[[^\]]*PLAN-\d+[^\]]*\]\(([^)]+\.md)\)\s*$",
        objectives,
    ):
        if checked.lower() != "x":
            continue
        target = resolve_local_link(root, root / "PROGRESS.md", href)
        if target is not None:
            plans.append(target)
    return plans


def matching_plan_reviews(root: Path, current_plan_id: str) -> list[Path]:
    reviews = root / "docs" / "reviews"
    if not reviews.is_dir():
        return []
    matches: list[Path] = []
    for path in sorted(reviews.glob("*.md")):
        text = read(path)
        if current_plan_id not in text or "Plan Review" not in text or not section(text, "Contract decision"):
            continue
        matches.append(path)
    return matches


def validate_contract(root: Path, plan: Path, mode: str) -> list[Issue]:
    issues: list[Issue] = []
    plan_text = read(plan)
    current_plan_id = plan_id(plan, plan_text)
    plan_path = relative(root, plan)
    for line in plan_text.splitlines():
        if "关联 Spec" not in line:
            continue
        for spec in linked_markdown(root, plan, line, "docs/specs"):
            owner_ids = sorted({match.group(0) for owner in re.findall(r"(?im)^(?:唯一)?父 Plan[：:]\s*(.+)$", read(spec)) for match in PLAN_ID_RE.finditer(owner)})
            if owner_ids != [current_plan_id]:
                owner = ", ".join(owner_ids) if owner_ids else "none"
                issues.append(issue(mode, "SPEC_OWNER_MISMATCH", f"{current_plan_id} declares an associated Spec owned by {owner}", plan_path))

    reviews = matching_plan_reviews(root, current_plan_id)
    if not reviews:
        issues.append(issue(mode, "CONTRACT_DECISION_MISSING", f"{current_plan_id} has no Plan Review Contract decision", plan_path))
        return issues

    review = reviews[-1]
    review_text = read(review)
    decision_text = section(review_text, "Contract decision")
    decisions = re.findall(r"\b(?:CREATE|REUSE|NOT_NEEDED)\b", decision_text)
    unique_decisions = sorted(set(decisions))
    if len(unique_decisions) != 1:
        issues.append(issue(mode, "CONTRACT_DECISION_INVALID", f"{current_plan_id} must have exactly one Contract decision", relative(root, review)))
        return issues

    decision = unique_decisions[0]
    explanation = re.sub(r"`?(?:CREATE|REUSE|NOT_NEEDED)`?", "", decision_text).strip("。 ：:\n\t")
    if decision == "NOT_NEEDED" and len(explanation) < 12:
        issues.append(issue(mode, "CONTRACT_REASON_MISSING", f"{current_plan_id} NOT_NEEDED requires a concrete reason", relative(root, review)))

    spec_links = linked_markdown(root, review, decision_text, "docs/specs")
    if decision in {"CREATE", "REUSE"} and not spec_links:
        issues.append(issue(mode, "CONTRACT_SPEC_MISSING", f"{current_plan_id} {decision} must link a Plan-owned Spec", relative(root, review)))

    for spec in sorted(set(spec_links)):
        if not spec.is_file():
            issues.append(issue(mode, "SPEC_LINK_BROKEN", f"linked Spec does not exist: {relative(root, spec)}", relative(root, review)))
            continue
        spec_text = read(spec)
        owner_lines = re.findall(r"(?im)^(?:唯一)?父 Plan[：:]\s*(.+)$", spec_text)
        owner_ids = sorted({match.group(0) for line in owner_lines for match in PLAN_ID_RE.finditer(line)})
        if len(owner_ids) != 1:
            issues.append(issue(mode, "SPEC_OWNER_INVALID", f"{relative(root, spec)} must declare exactly one parent Plan", relative(root, spec)))
        elif owner_ids[0] != current_plan_id:
            issues.append(issue(mode, "SPEC_OWNER_MISMATCH", f"{relative(root, spec)} is owned by {owner_ids[0]}, not {current_plan_id}", relative(root, spec)))

    return issues


def validate_scenarios(root: Path, plan: Path, mode: str) -> list[Issue]:
    issues: list[Issue] = []
    for line_number, line in enumerate(read(plan).splitlines(), start=1):
        if not re.match(r"^- \[[ xX]\] \d+\.\d+ ", line) or not E2E_MARKER_RE.search(line):
            continue
        scenario_links = linked_markdown(root, plan, line, "docs/scenarios")
        if not SCENARIO_ID_RE.search(line) or not scenario_links:
            issues.append(issue(mode, "SCENARIO_LINK_MISSING", "real E2E/Chrome/smoke/lifecycle Plan item must link an SCN-* document", f"{relative(root, plan)}:{line_number}"))
            continue
        for scenario in scenario_links:
            if not scenario.is_file():
                issues.append(issue(mode, "SCENARIO_LINK_BROKEN", f"linked Scenario does not exist: {relative(root, scenario)}", f"{relative(root, plan)}:{line_number}"))
            elif not SCENARIO_ID_RE.search(read(scenario)):
                issues.append(issue(mode, "SCENARIO_ID_MISSING", f"linked Scenario has no SCN-* ID: {relative(root, scenario)}", relative(root, scenario)))
    return issues


def delivery_journals(root: Path, current_plan_id: str) -> list[Path]:
    journal_root = root / "docs" / "journal"
    if not journal_root.is_dir():
        return []
    matches: list[Path] = []
    for path in sorted(journal_root.glob("*.md")):
        if path.name in {"README.md", "INDEX.md"}:
            continue
        text = read(path)
        if current_plan_id in text and re.search(r"(?im)^记录类型[：:]\s*delivery\s*$", text):
            matches.append(path)
    return matches


def validate_journal(root: Path, plan: Path, mode: str) -> list[Issue]:
    current_plan_id = plan_id(plan, read(plan))
    journals = delivery_journals(root, current_plan_id)
    if not journals:
        return [issue(mode, "JOURNAL_DELIVERY_MISSING", f"{current_plan_id} has no delivery Journal record", relative(root, plan))]

    issues: list[Issue] = []
    journal = journals[-1]
    journal_text = read(journal)
    result_line = re.search(r"(?im)^Session Review[：:]\s*(.+)$", journal_text)
    if not result_line:
        issues.append(issue(mode, "SESSION_REVIEW_MISSING", f"{current_plan_id} Journal has no Session Review result", relative(root, journal)))
        return issues
    result = result_line.group(1)
    if "NO_EVOLUTION" in result:
        return issues
    evolution_links = linked_markdown(root, journal, result, "docs/harness/evolution")
    if not EVOLUTION_ID_RE.search(result) or not evolution_links:
        issues.append(issue(mode, "SESSION_REVIEW_INVALID", "Session Review must record NO_EVOLUTION or link an EVO-* document", relative(root, journal)))
        return issues
    for evolution in evolution_links:
        if not evolution.is_file():
            issues.append(issue(mode, "EVOLUTION_LINK_BROKEN", f"linked Evolution does not exist: {relative(root, evolution)}", relative(root, journal)))
        elif not re.search(r"(?m)^Session Review 结果[：:]\s*`?(?:OBSERVATION|CANDIDATE|PROPOSAL)`?\s*$", read(evolution)):
            issues.append(issue(mode, "EVOLUTION_RESULT_INVALID", f"linked Evolution has no fixed Session Review result: {relative(root, evolution)}", relative(root, evolution)))
    return issues


def validate_indexes(root: Path, mode: str) -> list[Issue]:
    issues: list[Issue] = []
    for workspace in (Path("docs/scenarios"), Path("docs/journal"), Path("docs/harness/evolution")):
        directory = root / workspace
        if not directory.is_dir():
            continue
        bodies = {path.resolve() for path in directory.glob("*.md") if path.name not in {"README.md", "INDEX.md"}}
        if not bodies:
            continue
        index = directory / "INDEX.md"
        if not index.is_file():
            issues.append(issue(mode, "INDEX_MISSING", f"{workspace.as_posix()} has documents but no INDEX.md", relative(root, directory)))
            continue
        linked = {
            target
            for href in MARKDOWN_LINK_RE.findall(read(index))
            if (target := resolve_local_link(root, index, href)) is not None and target.parent == directory.resolve()
        }
        for missing in sorted(bodies - linked):
            issues.append(issue(mode, "INDEX_ENTRY_MISSING", f"INDEX.md does not link {missing.name}", relative(root, index)))
        for broken in sorted(linked - bodies):
            if broken.name not in {"README.md", "INDEX.md"}:
                issues.append(issue(mode, "INDEX_LINK_BROKEN", f"INDEX.md links missing document {broken.name}", relative(root, index)))
    return issues


def validate_plan(root: Path, plan: Path, mode: str) -> list[Issue]:
    if not plan.is_file():
        return [issue(mode, "PLAN_MISSING", f"Plan does not exist: {relative(root, plan)}", relative(root, plan))]
    return validate_contract(root, plan, mode) + validate_scenarios(root, plan, mode) + validate_journal(root, plan, mode)


def main() -> int:
    parser = argparse.ArgumentParser(description="Validate Standard delivery trace before close")
    parser.add_argument("--root", default=".", help="Project root")
    parser.add_argument("--mode", choices=("audit", "strict"), required=True)
    parser.add_argument("--plan", help="Plan path relative to the project root")
    parser.add_argument("--json", action="store_true", help="Print a JSON report")
    args = parser.parse_args()

    root = Path(args.root).expanduser().resolve()
    if args.plan:
        plan = (root / args.plan).resolve()
        try:
            plan.relative_to(root)
        except ValueError:
            parser.error("--plan must stay inside --root")
        plans = [plan]
    elif args.mode == "strict":
        parser.error("--plan is required in strict mode")
    else:
        plans = progress_plans(root)

    issues: list[Issue] = []
    for plan in plans:
        issues.extend(validate_plan(root, plan, args.mode))
    issues.extend(validate_indexes(root, args.mode))

    errors = sum(item.severity == "error" for item in issues)
    warnings = sum(item.severity == "warning" for item in issues)
    if args.json:
        print(json.dumps({"mode": args.mode, "plans": [relative(root, plan) for plan in plans], "issues": [asdict(item) for item in issues], "errors": errors, "warnings": warnings}, ensure_ascii=False, indent=2))
    else:
        for item in issues:
            location = f" [{item.path}]" if item.path else ""
            print(f"{item.severity.upper()} {item.code}{location}: {item.message}")
        print(f"delivery trace: {errors} errors, {warnings} warnings, {len(plans)} plans")
    return 1 if errors else 0


if __name__ == "__main__":
    raise SystemExit(main())
