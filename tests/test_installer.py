from __future__ import annotations

import hashlib
import json
import os
import shutil
import subprocess
import tempfile
import unittest
from pathlib import Path

PKG = Path(__file__).resolve().parents[1]
INSTALLER = PKG / "installer.py"
ENV = {**os.environ, "PYTHONDONTWRITEBYTECODE": "1"}


def sha(path: Path) -> str:
    return hashlib.sha256(path.read_bytes()).hexdigest()


def run(*args: str, check: bool = True) -> subprocess.CompletedProcess[str]:
    return subprocess.run(
        ["python3", str(INSTALLER), *args],
        text=True,
        stdout=subprocess.PIPE,
        stderr=subprocess.STDOUT,
        env=ENV,
        check=check,
    )


class HarnessInstallerTests(unittest.TestCase):
    def setUp(self) -> None:
        self.tmp = Path(tempfile.mkdtemp(prefix="harness-v011-test-"))
        self.project = self.tmp / "project"
        self.project.mkdir()

    def tearDown(self) -> None:
        shutil.rmtree(self.tmp)

    def install(self, *extra: str) -> subprocess.CompletedProcess[str]:
        return run("install", str(self.project), *extra)

    def test_fresh_install_is_minimal_and_preserves_existing_content(self) -> None:
        (self.project / "AGENTS.md").write_text("# Existing Rules\n\nKeep this root rule.\n", encoding="utf-8")
        (self.project / "docs").mkdir()
        (self.project / "docs/README.md").write_text("# Existing docs\n\nKeep docs text.\n", encoding="utf-8")

        result = self.install()
        self.assertIn("No project-root ./harness", result.stdout)

        root_agents = (self.project / "AGENTS.md").read_text(encoding="utf-8")
        self.assertIn("Keep this root rule.", root_agents)
        self.assertEqual(root_agents.count("AGENT-HARNESS:BEGIN ROOT-CONTRACT"), 1)

        docs_readme = (self.project / "docs/README.md").read_text(encoding="utf-8")
        self.assertIn("Keep docs text.", docs_readme)
        self.assertEqual(docs_readme.count("AGENT-HARNESS:BEGIN DOCS-README"), 1)

        skills = list((self.project / ".agents/skills").glob("*/SKILL.md"))
        self.assertEqual(len(skills), 20)
        claude_skills = list((self.project / ".claude/skills").glob("*/SKILL.md"))
        self.assertEqual(len(claude_skills), 22)
        self.assertTrue((self.project / ".claude/skills/continue/SKILL.md").is_file())
        self.assertTrue((self.project / ".claude/skills/evo/SKILL.md").is_file())
        self.assertTrue((self.project / ".agents/HARNESS-MANIFEST.json").is_file())
        self.assertTrue((self.project / ".agents/templates/project/AGENTS.project-context.md.tmpl").is_file())

        for forbidden in ["harness", "harness.cmd", "PROGRESS.md", "WORKGRAPH.yaml", ".harness"]:
            self.assertFalse((self.project / forbidden).exists(), forbidden)
        for eager_workspace in ["docs/specs", "docs/plans", "docs/architecture", "docs/bugs"]:
            self.assertFalse((self.project / eager_workspace).exists(), eager_workspace)

        validate = subprocess.run(
            ["python3", str(self.project / ".agents/internal/validate_harness.py"), "--root", str(self.project), "--strict"],
            text=True,
            stdout=subprocess.PIPE,
            stderr=subprocess.STDOUT,
            env=ENV,
        )
        self.assertEqual(validate.returncode, 0, validate.stdout)
        self.assertIn("0 errors, 0 warnings", validate.stdout)


    def test_dry_run_does_not_mutate_existing_or_missing_target(self) -> None:
        (self.project / "AGENTS.md").write_text("# untouched\n", encoding="utf-8")
        before = (self.project / "AGENTS.md").read_bytes()
        result = self.install("--dry-run")
        self.assertIn("would install", result.stdout)
        self.assertEqual((self.project / "AGENTS.md").read_bytes(), before)
        self.assertFalse((self.project / ".agents").exists())

        missing = self.tmp / "not-created"
        result_missing = run("install", str(missing), "--dry-run")
        self.assertIn("would create target directory", result_missing.stdout)
        self.assertFalse(missing.exists())

    def test_reinstall_is_idempotent(self) -> None:
        self.install()
        before = (self.project / "AGENTS.md").read_text(encoding="utf-8")
        manifest_before = json.loads((self.project / ".agents/HARNESS-MANIFEST.json").read_text(encoding="utf-8"))
        result = self.install()
        after = (self.project / "AGENTS.md").read_text(encoding="utf-8")
        manifest_after = json.loads((self.project / ".agents/HARNESS-MANIFEST.json").read_text(encoding="utf-8"))
        self.assertEqual(before, after)
        self.assertEqual(after.count("AGENT-HARNESS:BEGIN ROOT-CONTRACT"), 1)
        self.assertEqual(manifest_before["managed_files"], manifest_after["managed_files"])
        self.assertEqual(manifest_before["managed_blocks"], manifest_after["managed_blocks"])
        self.assertIn("local_modified=0", result.stdout)

    def test_local_modification_is_preserved_and_force_is_reversible(self) -> None:
        self.install()
        skill = self.project / ".agents/skills/spec-write/SKILL.md"
        original = skill.read_text(encoding="utf-8")
        skill.write_text(original + "\nLOCAL PROJECT EXTENSION\n", encoding="utf-8")

        result = self.install()
        self.assertIn("LOCAL PROJECT EXTENSION", skill.read_text(encoding="utf-8"))
        self.assertIn("preserved local modifications", result.stdout)

        result_force = self.install("--force")
        self.assertNotIn("LOCAL PROJECT EXTENSION", skill.read_text(encoding="utf-8"))
        backups = list((self.project / ".agents/.install-backups").rglob("spec-write/SKILL.md"))
        self.assertTrue(backups)
        self.assertIn("updated=", result_force.stdout)

    def test_legacy_v010_control_plane_is_removed_but_state_and_evidence_are_preserved(self) -> None:
        # Root and docs files resembling v0.1.0.
        (self.project / "AGENTS.md").write_text(
            "# User preface\n\n<!-- HARNESS:BEGIN ROOT-CONTRACT -->\nOLD ROOT\n<!-- HARNESS:END ROOT-CONTRACT -->\n",
            encoding="utf-8",
        )
        (self.project / "docs").mkdir()
        (self.project / "docs/AGENTS.md").write_text(
            "<!-- HARNESS:BEGIN DOCS-CONTRACT -->\nOLD DOCS\n<!-- HARNESS:END DOCS-CONTRACT -->\n",
            encoding="utf-8",
        )
        (self.project / "docs/README.md").write_text("# Old managed docs readme\n", encoding="utf-8")

        wrapper = self.project / "harness"
        wrapper.write_text(
            '#!/bin/sh\nROOT=$(dirname "$0")\nexec python3 "$ROOT/.harness/runtime/harness_cli.py" "$@"\n',
            encoding="utf-8",
        )
        wrapper_cmd = self.project / "harness.cmd"
        wrapper_cmd.write_text('@echo off\npython "%~dp0\\.harness\\runtime\\harness_cli.py" %*\n', encoding="utf-8")

        runtime = self.project / ".harness/runtime"
        runtime.mkdir(parents=True)
        cli = runtime / "harness_cli.py"
        cli.write_text('"""Agent Harness v0.1.0 command-line runtime"""\n', encoding="utf-8")
        config = self.project / ".harness/config.yaml"
        config.write_text("harness_version: 0.1.0\n", encoding="utf-8")
        evidence = self.project / ".harness/artifacts/evidence.log"
        evidence.parent.mkdir(parents=True)
        evidence.write_text("keep historical evidence\n", encoding="utf-8")

        # Old managed Skill/runtime-only files.
        old_skill = self.project / ".agents/skills/change-intake/SKILL.md"
        old_skill.parent.mkdir(parents=True)
        old_skill.write_text("old skill\n", encoding="utf-8")
        old_workflow = self.project / ".agents/workflows/strict.yaml"
        old_workflow.parent.mkdir(parents=True)
        old_workflow.write_text("old: workflow\n", encoding="utf-8")
        old_schema = self.project / ".agents/schemas/workgraph.schema.json"
        old_schema.parent.mkdir(parents=True)
        old_schema.write_text("{}\n", encoding="utf-8")
        old_workflow_readme = self.project / ".agents/workflows/README.md"
        old_workflow_readme.write_text("old workflow runtime instructions\n", encoding="utf-8")
        old_index = self.project / ".agents/INDEX.md"
        old_index.write_text(
            "<!-- HARNESS:BEGIN SKILL-INDEX -->\nold generated index\n<!-- HARNESS:END SKILL-INDEX -->\n",
            encoding="utf-8",
        )

        progress = self.project / "PROGRESS.md"
        progress.write_text("# Existing project progress\n", encoding="utf-8")
        workgraph = self.project / "WORKGRAPH.yaml"
        workgraph.write_text("version: 1\nitems: {}\n", encoding="utf-8")
        spec = self.project / "docs/specs/SPEC-001.md"
        spec.parent.mkdir(parents=True)
        spec.write_text("# Existing spec\n", encoding="utf-8")

        files = {
            "harness": sha(wrapper),
            "harness.cmd": sha(wrapper_cmd),
            ".harness/runtime/harness_cli.py": sha(cli),
            ".harness/config.yaml": sha(config),
            ".agents/skills/change-intake/SKILL.md": sha(old_skill),
            ".agents/workflows/strict.yaml": sha(old_workflow),
            ".agents/workflows/README.md": sha(old_workflow_readme),
            ".agents/schemas/workgraph.schema.json": sha(old_schema),
            "docs/README.md": sha(self.project / "docs/README.md"),
        }
        legacy_manifest = self.project / ".harness/manifest.json"
        legacy_manifest.write_text(json.dumps({"harness_version": "0.1.0", "files": files}), encoding="utf-8")

        result = self.install()
        self.assertIn("removed legacy control-plane files", result.stdout)
        self.assertFalse(wrapper.exists())
        self.assertFalse(wrapper_cmd.exists())
        self.assertFalse((self.project / ".harness/runtime").exists())
        self.assertFalse(config.exists())
        self.assertFalse(legacy_manifest.exists())
        self.assertFalse(old_workflow.exists())
        self.assertFalse(old_workflow_readme.exists())
        self.assertFalse(old_schema.exists())
        self.assertNotIn("HARNESS:BEGIN SKILL-INDEX", old_index.read_text(encoding="utf-8"))
        self.assertIn("# Skill Index", old_index.read_text(encoding="utf-8"))

        self.assertTrue(progress.exists())
        self.assertTrue(workgraph.exists())
        self.assertTrue(spec.exists())
        self.assertTrue(evidence.exists())
        self.assertIn("keep historical evidence", evidence.read_text(encoding="utf-8"))

        root_agents = (self.project / "AGENTS.md").read_text(encoding="utf-8")
        self.assertIn("# User preface", root_agents)
        self.assertNotIn("HARNESS:BEGIN ROOT-CONTRACT", root_agents.replace("AGENT-HARNESS", ""))
        self.assertEqual(root_agents.count("AGENT-HARNESS:BEGIN ROOT-CONTRACT"), 1)
        self.assertIn('native-agent-first: "true"', old_skill.read_text(encoding="utf-8"))

        # Old whole-file docs README is replaced by the new block rather than duplicated.
        docs_readme = (self.project / "docs/README.md").read_text(encoding="utf-8")
        self.assertNotIn("Old managed docs readme", docs_readme)
        self.assertEqual(docs_readme.count("AGENT-HARNESS:BEGIN DOCS-README"), 1)


    def test_unrelated_dot_harness_manifest_is_not_claimed(self) -> None:
        foreign = self.project / ".harness/manifest.json"
        foreign.parent.mkdir(parents=True)
        foreign.write_text(
            json.dumps({"owner": "another-tool", "files": {"custom.txt": "deadbeef"}}),
            encoding="utf-8",
        )
        custom = self.project / ".harness/custom.txt"
        custom.write_text("foreign project state\n", encoding="utf-8")

        result = self.install()

        self.assertTrue(foreign.exists())
        self.assertEqual(json.loads(foreign.read_text(encoding="utf-8"))["owner"], "another-tool")
        self.assertTrue(custom.exists())
        self.assertIn("unrecognized project-owned manifest", result.stdout)

    def test_uninstall_preserves_project_artifacts_and_locally_modified_skill(self) -> None:
        (self.project / "AGENTS.md").write_text("# Project owned\n", encoding="utf-8")
        self.install()
        progress = self.project / "PROGRESS.md"
        progress.write_text("# Real progress\n", encoding="utf-8")
        spec = self.project / "docs/specs/SPEC-001.md"
        spec.parent.mkdir(parents=True)
        spec.write_text("# Real project spec\n", encoding="utf-8")
        modified = self.project / ".agents/skills/spec-write/SKILL.md"
        modified.write_text(modified.read_text(encoding="utf-8") + "\nLOCAL\n", encoding="utf-8")

        result = run("uninstall", str(self.project))
        self.assertIn("preserved locally modified", result.stdout)
        self.assertTrue(progress.exists())
        self.assertTrue(spec.exists())
        self.assertTrue(modified.exists())
        agents_text = (self.project / "AGENTS.md").read_text(encoding="utf-8")
        self.assertIn("# Project owned", agents_text)
        self.assertNotIn("AGENT-HARNESS:BEGIN ROOT-CONTRACT", agents_text)
        self.assertFalse((self.project / ".agents/HARNESS-MANIFEST.json").exists())
        self.assertFalse((self.project / ".agents/skills/change-intake/SKILL.md").exists())

    def test_internal_helpers_build_index_and_resolve_agents(self) -> None:
        self.install()
        workspace = self.project / "docs/specs"
        workspace.mkdir(parents=True)
        shutil.copy2(self.project / ".agents/templates/workspace/README.md.tmpl", workspace / "README.md")
        shutil.copy2(self.project / ".agents/templates/workspace/INDEX.md.tmpl", workspace / "INDEX.md")
        (workspace / "SPEC-001.md").write_text(
            "---\nid: SPEC-001\nkind: spec\ntitle: Test Spec\nstatus: approved\nupdated_at: 2026-08-04\n---\n\n# Test Spec\n",
            encoding="utf-8",
        )
        index_run = subprocess.run(
            ["python3", str(self.project / ".agents/internal/build_index.py"), "--root", str(self.project), "--all"],
            text=True, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, env=ENV,
        )
        self.assertEqual(index_run.returncode, 0, index_run.stdout)
        index = (workspace / "INDEX.md").read_text(encoding="utf-8")
        self.assertIn("SPEC-001", index)
        self.assertIn("[SPEC-001.md](SPEC-001.md)", index)

        component = self.project / "backend/service"
        component.mkdir(parents=True)
        (self.project / "backend/AGENTS.md").write_text("# Backend rules\n", encoding="utf-8")
        resolve = subprocess.run(
            ["python3", str(self.project / ".agents/internal/resolve_agents.py"), "--root", str(self.project), "backend/service/new_file.go"],
            text=True, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, env=ENV,
        )
        self.assertEqual(resolve.returncode, 0, resolve.stdout)
        self.assertEqual(resolve.stdout.strip().splitlines(), ["AGENTS.md", "backend/AGENTS.md"])


if __name__ == "__main__":
    unittest.main(verbosity=2)
