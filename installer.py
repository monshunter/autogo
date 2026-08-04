#!/usr/bin/env python3
"""Installer-only distribution tool for Personal Agent Harness.

The installer is intentionally not copied into target projects. Installed
projects contain governance, Skills, templates and optional mechanical helpers,
but no user-facing Harness runtime or task/document CRUD CLI.
"""
from __future__ import annotations

import argparse
import datetime as dt
import hashlib
import json
import os
import shutil
import stat
import tempfile
from dataclasses import dataclass, field
from pathlib import Path
from typing import Iterable

DIST_ROOT = Path(__file__).resolve().parent
PAYLOAD = DIST_ROOT / "payload"
VERSION = (DIST_ROOT / "VERSION").read_text(encoding="utf-8").strip()
MANIFEST_REL = Path(".agents/HARNESS-MANIFEST.json")
NEW_MARKER_PREFIX = "AGENT-HARNESS"
OLD_MARKER_PREFIX = "HARNESS"
BLOCKS = {
    "AGENTS.md": ("ROOT-CONTRACT", PAYLOAD / "blocks/ROOT-AGENTS.md"),
    "docs/AGENTS.md": ("DOCS-CONTRACT", PAYLOAD / "blocks/DOCS-AGENTS.md"),
    "docs/README.md": ("DOCS-README", PAYLOAD / "blocks/DOCS-README.md"),
    "CLAUDE.md": ("CLAUDE-BRIDGE", PAYLOAD / "blocks/CLAUDE.md"),
}


@dataclass
class Report:
    created: list[str] = field(default_factory=list)
    updated: list[str] = field(default_factory=list)
    unchanged: list[str] = field(default_factory=list)
    local_modified: list[str] = field(default_factory=list)
    conflicts: list[str] = field(default_factory=list)
    removed_legacy: list[str] = field(default_factory=list)
    preserved_legacy: list[str] = field(default_factory=list)
    backups: list[str] = field(default_factory=list)


def now_iso() -> str:
    return dt.datetime.now(dt.timezone.utc).astimezone().replace(microsecond=0).isoformat()


def timestamp() -> str:
    return dt.datetime.now().strftime("%Y%m%d-%H%M%S")


def sha256_bytes(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


def sha256_file(path: Path) -> str:
    return sha256_bytes(path.read_bytes())


def atomic_write(path: Path, data: bytes, mode: int | None = None) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    fd, temp_name = tempfile.mkstemp(prefix=f".{path.name}.", dir=str(path.parent))
    temp = Path(temp_name)
    try:
        with os.fdopen(fd, "wb") as handle:
            handle.write(data)
            handle.flush()
        if mode is not None:
            os.chmod(temp, mode)
        elif path.exists():
            os.chmod(temp, stat.S_IMODE(path.stat().st_mode))
        os.replace(temp, path)
    finally:
        temp.unlink(missing_ok=True)


def load_json(path: Path) -> dict:
    if not path.exists():
        return {}
    try:
        value = json.loads(path.read_text(encoding="utf-8"))
    except Exception:
        return {}
    return value if isinstance(value, dict) else {}


def dump_json(value: dict) -> bytes:
    return (json.dumps(value, ensure_ascii=False, indent=2, sort_keys=True) + "\n").encode("utf-8")


def is_legacy_v010_manifest(value: dict) -> bool:
    """Return true only for manifests that can be identified as Harness v0.1.0.

    A generic project may already own a `.harness/manifest.json`; migration must
    not claim that namespace based only on the filename.
    """
    version = str(value.get("harness_version", "")).strip()
    files = value.get("files")
    if version == "0.1.0" and isinstance(files, dict):
        return True
    if not isinstance(files, dict):
        return False
    known = {
        "harness",
        "harness.cmd",
        ".harness/runtime/harness_cli.py",
        ".harness/config.yaml",
        ".agents/schemas/workgraph.schema.json",
    }
    return bool(known.intersection(str(key) for key in files))


def marker(name: str, begin: bool, prefix: str = NEW_MARKER_PREFIX) -> str:
    return f"<!-- {prefix}:{'BEGIN' if begin else 'END'} {name} -->"


def extract_block(text: str, name: str, prefix: str = NEW_MARKER_PREFIX) -> tuple[str, int, int] | None:
    begin = marker(name, True, prefix)
    end = marker(name, False, prefix)
    start = text.find(begin)
    if start < 0:
        return None
    finish = text.find(end, start + len(begin))
    if finish < 0:
        return None
    body_start = start + len(begin)
    body = text[body_start:finish].strip("\n")
    return body, start, finish + len(end)


def render_block(name: str, body: str) -> str:
    return f"{marker(name, True)}\n{body.strip()}\n{marker(name, False)}"


def replace_or_insert_block(text: str, name: str, body: str) -> str:
    block = render_block(name, body)
    current = extract_block(text, name, NEW_MARKER_PREFIX)
    if current:
        _, start, finish = current
        return (text[:start] + block + text[finish:]).strip() + "\n"
    legacy = extract_block(text, name, OLD_MARKER_PREFIX)
    if legacy:
        _, start, finish = legacy
        return (text[:start] + block + text[finish:]).strip() + "\n"
    if text.strip():
        return text.rstrip() + "\n\n" + block + "\n"
    return block + "\n"


def remove_block(text: str, name: str, prefix: str = NEW_MARKER_PREFIX) -> str:
    current = extract_block(text, name, prefix)
    if not current:
        return text
    _, start, finish = current
    before = text[:start].rstrip()
    after = text[finish:].lstrip()
    if before and after:
        return before + "\n\n" + after.rstrip() + "\n"
    if before:
        return before + "\n"
    if after:
        return after.rstrip() + "\n"
    return ""


def iter_payload_files() -> Iterable[tuple[str, Path]]:
    for top_level in (".agents", ".claude"):
        source_root = PAYLOAD / top_level
        if not source_root.exists():
            continue
        for source in sorted(p for p in source_root.rglob("*") if p.is_file()):
            if "__pycache__" in source.parts or source.suffix in {".pyc", ".pyo"}:
                continue
            rel = Path(top_level) / source.relative_to(source_root)
            if rel == MANIFEST_REL:
                continue
            yield rel.as_posix(), source


def backup_path(target: Path, relative: str, stamp: str, dry_run: bool, report: Report) -> None:
    source = target / relative
    if not source.exists():
        return
    backup = target / ".agents" / ".install-backups" / stamp / relative
    report.backups.append(backup.relative_to(target).as_posix())
    if dry_run:
        return
    backup.parent.mkdir(parents=True, exist_ok=True)
    if source.is_dir():
        shutil.copytree(source, backup, dirs_exist_ok=True)
    else:
        shutil.copy2(source, backup)


def write_conflict(target: Path, relative: str, data: bytes, stamp: str, dry_run: bool, report: Report) -> None:
    conflict = target / ".agents" / ".install-conflicts" / stamp / (relative + ".proposed")
    report.conflicts.append(conflict.relative_to(target).as_posix())
    if not dry_run:
        atomic_write(conflict, data)


def safe_remove_file(target: Path, relative: str, expected_hash: str | None, stamp: str, dry_run: bool, report: Report) -> bool:
    path = target / relative
    if not path.is_file():
        return False
    current_hash = sha256_file(path)
    if expected_hash and current_hash != expected_hash:
        report.preserved_legacy.append(relative)
        return False
    backup_path(target, relative, stamp, dry_run, report)
    if not dry_run:
        path.unlink()
    report.removed_legacy.append(relative)
    return True


def remove_empty_dirs(path: Path, stop: Path) -> None:
    current = path
    while current != stop and current.exists():
        try:
            current.rmdir()
        except OSError:
            break
        current = current.parent


def migrate_legacy(target: Path, legacy: dict, stamp: str, dry_run: bool, report: Report) -> dict[str, str]:
    """Remove only the obsolete v0.1 control plane when it is safely identifiable.

    Project state, docs, PROGRESS.md and WORKGRAPH.yaml are deliberately preserved.
    """
    hashes = legacy.get("files", {}) if isinstance(legacy.get("files"), dict) else {}

    # Known legacy managed files. All .harness files listed in the old manifest
    # are obsolete runtime/install infrastructure; user-created files not in the
    # manifest are preserved.
    candidates: set[str] = set()
    if legacy:
        candidates.update({
            ".harness/manifest.json",
            ".harness/config.yaml",
        })
    for relative in hashes:
        if relative in {"harness", "harness.cmd"}:
            candidates.add(relative)
        elif relative.startswith(".harness/"):
            candidates.add(relative)
        elif relative.startswith(".agents/schemas/"):
            candidates.add(relative)
        elif relative.startswith(".agents/workflows/") and (relative.endswith(".yaml") or relative == ".agents/workflows/README.md"):
            candidates.add(relative)

    # Signature fallback for projects where the old manifest is missing.
    wrapper = target / "harness"
    if wrapper.is_file() and ".harness/runtime/harness_cli.py" in wrapper.read_text(encoding="utf-8", errors="ignore"):
        candidates.add("harness")
    wrapper_cmd = target / "harness.cmd"
    if wrapper_cmd.is_file() and ".harness\\runtime\\harness_cli.py" in wrapper_cmd.read_text(encoding="utf-8", errors="ignore"):
        candidates.add("harness.cmd")

    for relative in sorted(candidates, key=lambda p: (p.count("/"), p), reverse=True):
        path = target / relative
        if not path.is_file():
            continue
        expected = hashes.get(relative)
        # Signature-identified wrappers can be safely removed even without hash.
        if relative == "harness" and ".harness/runtime/harness_cli.py" in path.read_text(encoding="utf-8", errors="ignore"):
            expected = sha256_file(path)
        if relative == "harness.cmd" and ".harness\\runtime\\harness_cli.py" in path.read_text(encoding="utf-8", errors="ignore"):
            expected = sha256_file(path)
        if safe_remove_file(target, relative, expected, stamp, dry_run, report) and not dry_run:
            remove_empty_dirs(path.parent, target)

    # If a runtime exists without a useful manifest but has the v0.1 signature,
    # back it up as a directory and remove it atomically enough for migration.
    runtime = target / ".harness" / "runtime"
    runtime_cli = runtime / "harness_cli.py"
    if runtime_cli.is_file() and "Agent Harness v0.1.0 command-line runtime" in runtime_cli.read_text(encoding="utf-8", errors="ignore"):
        rel = ".harness/runtime"
        backup_path(target, rel, stamp, dry_run, report)
        if not dry_run:
            shutil.rmtree(runtime)
            remove_empty_dirs(runtime.parent, target)
        report.removed_legacy.append(rel)

    return {str(k): str(v) for k, v in hashes.items()}


def print_items(title: str, items: list[str], limit: int = 20) -> None:
    if not items:
        return
    print(title)
    for item in items[:limit]:
        print(f"  - {item}")
    remaining = len(items) - limit
    if remaining > 0:
        print(f"  ... and {remaining} more")


def install(args: argparse.Namespace) -> int:
    target = Path(args.target).expanduser().resolve()
    if not target.exists():
        if args.dry_run:
            print(f"would create target directory: {target}")
        else:
            target.mkdir(parents=True)
    elif not target.is_dir():
        raise SystemExit(f"target is not a directory: {target}")

    stamp = timestamp()
    report = Report()
    manifest_path = target / MANIFEST_REL
    previous = load_json(manifest_path)
    previous_files = previous.get("managed_files", {}) if isinstance(previous.get("managed_files"), dict) else {}
    previous_blocks = previous.get("managed_blocks", {}) if isinstance(previous.get("managed_blocks"), dict) else {}
    legacy_manifest_path = target / ".harness" / "manifest.json"
    legacy_candidate = load_json(legacy_manifest_path)
    legacy = legacy_candidate if is_legacy_v010_manifest(legacy_candidate) else {}
    legacy_hashes: dict[str, str] = {}
    if not args.no_migrate_legacy:
        legacy_hashes = migrate_legacy(target, legacy, stamp, args.dry_run, report)
        if legacy_manifest_path.exists() and legacy_candidate and not legacy:
            report.preserved_legacy.append(".harness/manifest.json (unrecognized project-owned manifest)")

    managed_files: dict[str, str] = {}
    for relative, source in iter_payload_files():
        destination = target / relative
        data = source.read_bytes()
        candidate_hash = sha256_bytes(data)
        managed_files[relative] = candidate_hash
        mode = stat.S_IMODE(source.stat().st_mode)
        previous_hash = previous_files.get(relative) or legacy_hashes.get(relative)
        if (
            relative == ".agents/INDEX.md"
            and legacy
            and destination.is_file()
            and "<!-- HARNESS:BEGIN SKILL-INDEX -->" in destination.read_text(encoding="utf-8", errors="ignore")
        ):
            # v0.1.0 generated this index but deliberately omitted it from its
            # hash manifest. The marker identifies it as obsolete Harness output.
            previous_hash = sha256_file(destination)

        if not destination.exists():
            if not args.dry_run:
                atomic_write(destination, data, mode)
            report.created.append(relative)
            continue

        current_hash = sha256_file(destination)
        if current_hash == candidate_hash:
            report.unchanged.append(relative)
            continue

        if args.force or (previous_hash and current_hash == previous_hash):
            backup_path(target, relative, stamp, args.dry_run, report)
            if not args.dry_run:
                atomic_write(destination, data, mode)
            report.updated.append(relative)
            continue

        report.local_modified.append(relative)
        # Only emit a conflict candidate when upstream differs from the last
        # installed version or the file predated the Harness.
        if not previous_hash or candidate_hash != previous_hash:
            write_conflict(target, relative, data, stamp, args.dry_run, report)

    managed_blocks: dict[str, dict[str, str]] = {}
    for relative, (name, source) in BLOCKS.items():
        destination = target / relative
        body = source.read_text(encoding="utf-8").replace("{{HARNESS_VERSION}}", VERSION)
        candidate_hash = sha256_bytes(body.strip().encode("utf-8"))
        managed_blocks[relative] = {"name": name, "hash": candidate_hash}
        existing = destination.read_text(encoding="utf-8") if destination.exists() else ""
        new_block = extract_block(existing, name, NEW_MARKER_PREFIX)
        legacy_block = extract_block(existing, name, OLD_MARKER_PREFIX)
        legacy_owned_whole_file = (
            destination.is_file()
            and relative in legacy_hashes
            and sha256_file(destination) == legacy_hashes.get(relative)
            and new_block is None
            and legacy_block is None
        )
        if legacy_owned_whole_file:
            # v0.1 installed some docs entry files as whole managed files rather
            # than managed blocks. Replace those files with the new block-only
            # form while preserving a backup.
            existing = ""
        current_body = new_block[0] if new_block else (legacy_block[0] if legacy_block else None)
        current_hash = sha256_bytes(current_body.strip().encode("utf-8")) if current_body is not None else None
        old_entry = previous_blocks.get(relative, {}) if isinstance(previous_blocks.get(relative), dict) else {}
        previous_hash = old_entry.get("hash")

        if current_body is not None and current_hash == candidate_hash and new_block:
            report.unchanged.append(relative + f"#{name}")
            continue

        can_replace = args.force or legacy_block is not None or (previous_hash and current_hash == previous_hash)
        if current_body is not None and not can_replace:
            report.local_modified.append(relative + f"#{name}")
            if not previous_hash or candidate_hash != previous_hash:
                write_conflict(target, relative + f".{name}.md", body.encode("utf-8"), stamp, args.dry_run, report)
            continue

        merged = replace_or_insert_block(existing, name, body)
        existed = destination.exists()
        if existed:
            backup_path(target, relative, stamp, args.dry_run, report)
        if not args.dry_run:
            atomic_write(destination, merged.encode("utf-8"))
        (report.updated if existed else report.created).append(relative + f"#{name}")

    if not args.dry_run:
        manifest = {
            "schema_version": 2,
            "harness_version": VERSION,
            "installed_at": now_iso(),
            "distribution_model": "installer-only-native-agent-first",
            "managed_files": managed_files,
            "managed_blocks": managed_blocks,
            "notes": [
                "No project-root Harness runtime is installed.",
                "PROGRESS.md, WORKGRAPH.yaml, docs workspaces and component AGENTS are created lazily by Skills.",
            ],
        }
        atomic_write(manifest_path, dump_json(manifest))

    action = "would install" if args.dry_run else "installed"
    print(f"Personal Agent Harness v{VERSION} {action}: {target}")
    print(
        f"created={len(report.created)} updated={len(report.updated)} "
        f"unchanged={len(report.unchanged)} local_modified={len(report.local_modified)} "
        f"legacy_removed={len(report.removed_legacy)} conflicts={len(report.conflicts)}"
    )
    print_items("removed legacy control-plane files:", report.removed_legacy)
    print_items("preserved locally modified or project-owned legacy files:", report.preserved_legacy)
    print_items("preserved local modifications:", report.local_modified)
    if report.conflicts:
        print(f"proposed upstream files: .agents/.install-conflicts/{stamp}/")
    print("No project-root ./harness command or mandatory project state was installed.")
    return 0


def uninstall(args: argparse.Namespace) -> int:
    target = Path(args.target).expanduser().resolve()
    manifest_path = target / MANIFEST_REL
    manifest = load_json(manifest_path)
    if not manifest:
        raise SystemExit(f"Harness manifest not found: {manifest_path}")
    report = Report()
    stamp = timestamp()

    files = manifest.get("managed_files", {}) if isinstance(manifest.get("managed_files"), dict) else {}
    for relative, expected_hash in sorted(files.items(), key=lambda kv: kv[0].count("/"), reverse=True):
        path = target / relative
        if not path.is_file():
            continue
        if sha256_file(path) != expected_hash:
            report.local_modified.append(relative)
            continue
        if not args.dry_run:
            path.unlink()
            remove_empty_dirs(path.parent, target)
        report.removed_legacy.append(relative)

    blocks = manifest.get("managed_blocks", {}) if isinstance(manifest.get("managed_blocks"), dict) else {}
    for relative, entry in blocks.items():
        if not isinstance(entry, dict) or not entry.get("name"):
            continue
        path = target / relative
        if not path.is_file():
            continue
        existing = path.read_text(encoding="utf-8")
        updated = remove_block(existing, str(entry["name"]), NEW_MARKER_PREFIX)
        if updated == existing:
            continue
        if not args.dry_run:
            if updated.strip():
                atomic_write(path, updated.encode("utf-8"))
            else:
                path.unlink()
                remove_empty_dirs(path.parent, target)
        report.updated.append(relative + f"#{entry['name']}")

    if not args.dry_run:
        manifest_path.unlink(missing_ok=True)
        remove_empty_dirs(manifest_path.parent, target)

    action = "would uninstall" if args.dry_run else "uninstalled"
    print(f"Personal Agent Harness {action}: {target}")
    print(f"removed={len(report.removed_legacy)} blocks={len(report.updated)} preserved_modified={len(report.local_modified)}")
    print_items("preserved locally modified managed files:", report.local_modified)
    print("Project code, docs content, PROGRESS.md and WORKGRAPH.yaml were not removed.")
    return 0


def build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(description="Install the Native-Agent-First Personal Agent Harness")
    sub = parser.add_subparsers(dest="command", required=True)

    install_p = sub.add_parser("install", help="Install or update a target project")
    install_p.add_argument("target", help="Target project directory")
    install_p.add_argument("--dry-run", action="store_true")
    install_p.add_argument("--force", action="store_true", help="Back up and replace locally modified managed files")
    install_p.add_argument("--no-migrate-legacy", action="store_true", help="Do not remove safely identified v0.1 runtime files")
    install_p.set_defaults(func=install)

    uninstall_p = sub.add_parser("uninstall", help="Remove unchanged Harness-managed files and blocks")
    uninstall_p.add_argument("target", help="Target project directory")
    uninstall_p.add_argument("--dry-run", action="store_true")
    uninstall_p.set_defaults(func=uninstall)
    return parser


def main() -> int:
    args = build_parser().parse_args()
    return args.func(args)


if __name__ == "__main__":
    raise SystemExit(main())
