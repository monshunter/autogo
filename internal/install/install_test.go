package install

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"autogo/internal/agent"
)

const integrationVersion = "9.8.7-test"

func TestFreshInstallUsesOnlySelectedAgent(t *testing.T) {
	tests := []struct {
		name              string
		agentName         string
		agentDir          string
		instructionsFile  string
		otherAgent        string
		otherAgentDir     string
		otherInstructions string
	}{
		{
			name:              "codex",
			agentName:         "codex",
			agentDir:          ".agents",
			instructionsFile:  "AGENTS.md",
			otherAgent:        "claude-code",
			otherAgentDir:     ".claude",
			otherInstructions: "CLAUDE.md",
		},
		{
			name:              "claude-code",
			agentName:         "claude-code",
			agentDir:          ".claude",
			instructionsFile:  "CLAUDE.md",
			otherAgent:        "codex",
			otherAgentDir:     ".agents",
			otherInstructions: "AGENTS.md",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			root := t.TempDir()
			report, err := Install(Options{
				Target:        root,
				Agent:         test.agentName,
				AutogoVersion: integrationVersion,
			})
			if err != nil {
				t.Fatal(err)
			}
			if report.Partial() {
				t.Fatalf("fresh install unexpectedly partial: %#v", report)
			}

			adapter, err := agent.Resolve(test.agentName)
			if err != nil {
				t.Fatal(err)
			}
			files, blocks, err := renderCatalog(adapter, integrationCatalog)
			if err != nil {
				t.Fatal(err)
			}
			for _, file := range files {
				assertRegularFile(t, filepath.Join(root, filepath.FromSlash(file.relative)))
			}
			for _, block := range blocks {
				data := readTestFile(t, filepath.Join(root, filepath.FromSlash(block.relative)))
				_, found, err := extractBlock(string(data), block.name, markerPrefix)
				if err != nil || !found {
					t.Fatalf("managed block %s#%s: found=%v err=%v", block.relative, block.name, found, err)
				}
			}
			for _, seed := range integrationCatalog.Seeds() {
				assertRegularFile(t, filepath.Join(root, filepath.FromSlash(seed.Path)))
			}

			skills, err := filepath.Glob(filepath.Join(root, test.agentDir, "skills", "*", "SKILL.md"))
			if err != nil {
				t.Fatal(err)
			}
			if got, want := len(skills), 20; got != want {
				t.Fatalf("installed skill count = %d, want %d", got, want)
			}
			assertRegularFile(t, filepath.Join(root, test.instructionsFile))
			assertRegularFile(t, filepath.Join(root, "docs", test.instructionsFile))
			assertRegularFile(t, filepath.Join(root, manifestRelative(test.agentName)))

			assertNotExists(t, filepath.Join(root, test.otherAgentDir))
			assertNotExists(t, filepath.Join(root, test.otherInstructions))
			assertNotExists(t, filepath.Join(root, manifestRelative(test.otherAgent)))
			for _, forbidden := range []string{".harness", "PROGRESS.md", "WORKGRAPH.yaml"} {
				assertNotExists(t, filepath.Join(root, forbidden))
			}
		})
	}
}

func TestInstallPreservesExistingDocsWorkspaceSeeds(t *testing.T) {
	root := t.TempDir()
	readmePath := filepath.Join(root, "docs", "specs", "README.md")
	indexPath := filepath.Join(root, "docs", "specs", "INDEX.md")
	readme := []byte("# Project-specific Specs rules\n")
	index := []byte("# Project-specific Specs index\n")
	writeTestFile(t, readmePath, readme, 0o600)
	writeTestFile(t, indexPath, index, 0o640)

	for _, force := range []bool{false, true} {
		if _, err := Install(Options{Target: root, Agent: "codex", AutogoVersion: integrationVersion, Force: force}); err != nil {
			t.Fatal(err)
		}
	}
	if got := readTestFile(t, readmePath); !reflect.DeepEqual(got, readme) {
		t.Fatalf("existing workspace README changed to %q", got)
	}
	if got := readTestFile(t, indexPath); !reflect.DeepEqual(got, index) {
		t.Fatalf("existing workspace INDEX changed to %q", got)
	}
	if info, err := os.Stat(readmePath); err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("existing workspace README mode changed: info=%v err=%v", info, err)
	}
	if info, err := os.Stat(indexPath); err != nil || info.Mode().Perm() != 0o640 {
		t.Fatalf("existing workspace INDEX mode changed: info=%v err=%v", info, err)
	}
	assertRegularFile(t, filepath.Join(root, "docs", "plans", "README.md"))
	assertRegularFile(t, filepath.Join(root, "docs", "harness", "evolution", "INDEX.md"))
}

func TestDryRunMissingTargetDoesNotWrite(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing-project")
	report, err := Install(Options{
		Target:        missing,
		Agent:         "codex",
		AutogoVersion: integrationVersion,
		DryRun:        true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !report.DryRun || !report.TargetMissing {
		t.Fatalf("dry-run report did not identify missing target: %#v", report)
	}
	if len(report.Created) == 0 {
		t.Fatal("dry-run did not report planned files")
	}
	assertNotExists(t, missing)
}

func TestInstallIsIdempotent(t *testing.T) {
	root := t.TempDir()
	options := Options{Target: root, Agent: "codex", AutogoVersion: integrationVersion}
	if _, err := Install(options); err != nil {
		t.Fatal(err)
	}
	beforeManifest, found, err := loadManifest(root, "codex", integrationCatalog)
	if err != nil || !found {
		t.Fatalf("load first manifest: found=%v err=%v", found, err)
	}
	beforeInstructions := readTestFile(t, filepath.Join(root, "AGENTS.md"))

	report, err := Install(options)
	if err != nil {
		t.Fatal(err)
	}
	if report.Partial() || len(report.Created) != 0 || len(report.Updated) != 0 || len(report.Backups) != 0 || len(report.RemovedObsolete) != 0 {
		t.Fatalf("second install was not a no-op: %#v", report)
	}
	afterManifest, found, err := loadManifest(root, "codex", integrationCatalog)
	if err != nil || !found {
		t.Fatalf("load second manifest: found=%v err=%v", found, err)
	}
	if !reflect.DeepEqual(beforeManifest.ManagedFiles, afterManifest.ManagedFiles) {
		t.Fatal("managed file hashes changed on identical reinstall")
	}
	if !reflect.DeepEqual(beforeManifest.ManagedBlocks, afterManifest.ManagedBlocks) {
		t.Fatal("managed block hashes changed on identical reinstall")
	}
	if got := readTestFile(t, filepath.Join(root, "AGENTS.md")); !reflect.DeepEqual(got, beforeInstructions) {
		t.Fatal("root instructions changed on identical reinstall")
	}
	if got := strings.Count(string(beforeInstructions), marker("ROOT-CONTRACT", true, markerPrefix)); got != 1 {
		t.Fatalf("root managed block count = %d, want 1", got)
	}
}

func TestManifestRecordsResourceProvenanceAndUpgradesSchemaOne(t *testing.T) {
	root := t.TempDir()
	options := Options{Target: root, Agent: "codex", AutogoVersion: integrationVersion}
	if _, err := Install(options); err != nil {
		t.Fatal(err)
	}
	state, found, err := loadManifest(root, "codex", integrationCatalog)
	if err != nil || !found {
		t.Fatalf("load manifest: found=%v err=%v", found, err)
	}
	if state.SchemaVersion != manifestSchema || state.HarnessPack != integrationCatalog.PackName || state.Locale != "zh-CN" || state.CatalogDigest != integrationCatalog.Digest {
		t.Fatalf("unexpected Harness provenance: %#v", state)
	}

	data, err := json.Marshal(state)
	if err != nil {
		t.Fatal(err)
	}
	var legacy map[string]any
	if err := json.Unmarshal(data, &legacy); err != nil {
		t.Fatal(err)
	}
	legacy["schema_version"] = float64(legacyManifestSchema)
	if strings.Contains(string(data), "harness_"+"version") {
		t.Fatalf("manifest retains Harness version management: %s", data)
	}
	for _, field := range []string{"harness_pack", "locale", "catalog_digest"} {
		delete(legacy, field)
	}
	data, err = json.MarshalIndent(legacy, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(root, filepath.FromSlash(manifestRelative("codex"))), append(data, '\n'), 0o644)

	if _, err := Install(options); err != nil {
		t.Fatal(err)
	}
	upgraded, found, err := loadManifest(root, "codex", integrationCatalog)
	if err != nil || !found || upgraded.SchemaVersion != manifestSchema || upgraded.CatalogDigest != integrationCatalog.Digest {
		t.Fatalf("schema-one manifest was not upgraded: found=%v state=%#v err=%v", found, upgraded, err)
	}
}

func TestBinaryVersionDoesNotChangeHarnessContent(t *testing.T) {
	root := t.TempDir()
	first := Options{Target: root, Agent: "codex", AutogoVersion: integrationVersion}
	if _, err := Install(first); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, ".agents", "skills", "autogo-change-intake", "SKILL.md")
	before := readTestFile(t, path)

	second := first
	second.AutogoVersion = "10.0.0-test"
	report, err := Install(second)
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Updated) != 0 || len(report.Created) != 0 || report.Partial() {
		t.Fatalf("binary-only version change altered Harness content: %#v", report)
	}
	if after := readTestFile(t, path); !reflect.DeepEqual(before, after) {
		t.Fatal("binary-only version change rewrote Harness content")
	}
	state, found, err := loadManifest(root, "codex", integrationCatalog)
	if err != nil || !found || state.AutogoVersion != second.AutogoVersion {
		t.Fatalf("binary provenance was not updated: found=%v state=%#v err=%v", found, state, err)
	}
}

func TestInstallRejectsCrossAgentLanguageMismatch(t *testing.T) {
	root := t.TempDir()
	if _, err := Install(Options{Target: root, Agent: "codex", AutogoVersion: integrationVersion}); err != nil {
		t.Fatal(err)
	}
	state, found, err := loadManifest(root, "codex", integrationCatalog)
	if err != nil || !found {
		t.Fatalf("load Codex manifest: found=%v err=%v", found, err)
	}
	state.Locale = "en-US"
	data, err := encodeManifest(state)
	if err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(root, filepath.FromSlash(manifestRelative("codex"))), data, 0o644)

	_, err = Install(Options{Target: root, Agent: "claude-code", AutogoVersion: integrationVersion})
	if err == nil || !strings.Contains(err.Error(), "project-wide language switch") {
		t.Fatalf("cross-agent language mismatch error = %v", err)
	}
	assertNotExists(t, filepath.Join(root, ".claude"))
	assertNotExists(t, filepath.Join(root, "CLAUDE.md"))
}

func TestMissingResourcePackFailsBeforeCreatingTarget(t *testing.T) {
	base := t.TempDir()
	target := filepath.Join(base, "project")
	missingPack := filepath.Join(base, "missing-pack")
	_, err := Install(Options{Target: target, Agent: "codex", AutogoVersion: integrationVersion, ResourceRoot: missingPack})
	if err == nil || !strings.Contains(err.Error(), "Harness resource root") {
		t.Fatalf("missing resource pack error = %v", err)
	}
	assertNotExists(t, target)
}

func TestInstallRetiresStandaloneSkillGraph(t *testing.T) {
	tests := []struct {
		agentName string
		relative  string
	}{
		{agentName: "codex", relative: ".agents/workflows/SKILL-GRAPH.md"},
		{agentName: "claude-code", relative: ".claude/workflows/SKILL-GRAPH.md"},
	}

	for _, test := range tests {
		t.Run(test.agentName, func(t *testing.T) {
			root := t.TempDir()
			options := Options{Target: root, Agent: test.agentName, AutogoVersion: integrationVersion}
			if _, err := Install(options); err != nil {
				t.Fatal(err)
			}

			standaloneGraph := []byte("# Skill Graph\n")
			writeTestFile(t, filepath.Join(root, filepath.FromSlash(test.relative)), standaloneGraph, 0o644)
			previous, found, err := loadManifest(root, test.agentName, integrationCatalog)
			if err != nil || !found {
				t.Fatalf("load manifest: found=%v err=%v", found, err)
			}
			previous.ManagedFiles[test.relative] = hashBytes(standaloneGraph)
			manifestData, err := encodeManifest(previous)
			if err != nil {
				t.Fatal(err)
			}
			writeTestFile(t, filepath.Join(root, manifestRelative(test.agentName)), manifestData, 0o644)

			report, err := Install(options)
			if err != nil {
				t.Fatal(err)
			}
			if !containsString(report.RemovedObsolete, test.relative) {
				t.Fatalf("standalone skill graph was not retired: %#v", report)
			}
			if _, ok := findPathWithSuffix(report.Backups, "/"+test.agentName+"/"+test.relative); !ok {
				t.Fatalf("standalone skill graph backup is missing: %#v", report.Backups)
			}
			assertNotExists(t, filepath.Join(root, filepath.FromSlash(test.relative)))
		})
	}
}

func TestLocalModificationCreatesConflictAndForceBacksUp(t *testing.T) {
	root := t.TempDir()
	if _, err := Install(Options{Target: root, Agent: "codex", AutogoVersion: integrationVersion}); err != nil {
		t.Fatal(err)
	}

	relative := ".agents/skills/autogo-spec-write/SKILL.md"
	path := filepath.Join(root, filepath.FromSlash(relative))
	oldUpstream := []byte("old upstream resource\n")
	local := append(append([]byte(nil), oldUpstream...), []byte("LOCAL PROJECT EXTENSION\n")...)
	writeTestFile(t, path, local, 0o644)
	previous, found, err := loadManifest(root, "codex", integrationCatalog)
	if err != nil || !found {
		t.Fatalf("load previous manifest: found=%v err=%v", found, err)
	}
	previous.ManagedFiles[relative] = hashBytes(oldUpstream)
	manifestData, err := encodeManifest(previous)
	if err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(root, filepath.FromSlash(manifestRelative("codex"))), manifestData, 0o644)

	report, err := Install(Options{Target: root, Agent: "codex", AutogoVersion: integrationVersion})
	if err != nil {
		t.Fatal(err)
	}
	if !containsString(report.LocalModified, relative) || !report.Partial() {
		t.Fatalf("local modification was not reported: %#v", report)
	}
	if got := readTestFile(t, path); !reflect.DeepEqual(got, local) {
		t.Fatal("default update overwrote the local modification")
	}
	conflictRelative, ok := findPathWithSuffix(report.Conflicts, "/codex/"+relative+".proposed")
	if !ok {
		t.Fatalf("upstream conflict candidate missing: %#v", report.Conflicts)
	}
	conflict := readTestFile(t, filepath.Join(root, filepath.FromSlash(conflictRelative)))
	if !strings.Contains(string(conflict), "\nname: autogo-") || strings.Contains(string(conflict), "LOCAL PROJECT EXTENSION") {
		t.Fatalf("unexpected conflict candidate content: %q", conflict)
	}

	forced, err := Install(Options{Target: root, Agent: "codex", AutogoVersion: integrationVersion, Force: true})
	if err != nil {
		t.Fatal(err)
	}
	backupRelative, ok := findPathWithSuffix(forced.Backups, "/codex/"+relative)
	if !ok {
		t.Fatalf("forced replacement backup missing: %#v", forced.Backups)
	}
	if got := readTestFile(t, filepath.Join(root, filepath.FromSlash(backupRelative))); !reflect.DeepEqual(got, local) {
		t.Fatal("forced replacement backup does not contain the local version")
	}
	installed := readTestFile(t, path)
	if strings.Contains(string(installed), "LOCAL PROJECT EXTENSION") || !strings.Contains(string(installed), "\nname: autogo-") {
		t.Fatalf("force did not install the new managed content: %q", installed)
	}
}

func TestRetiredManifestResourcesAreBackedUpAndRemoved(t *testing.T) {
	root := t.TempDir()
	options := Options{Target: root, Agent: "claude-code", AutogoVersion: integrationVersion}
	if _, err := Install(options); err != nil {
		t.Fatal(err)
	}

	aliasRelative := ".claude/skills/continue/SKILL.md"
	aliasContent := []byte("retired alias\n")
	writeTestFile(t, filepath.Join(root, filepath.FromSlash(aliasRelative)), aliasContent, 0o644)
	oldSkillRelative := ".claude/skills/spec-write/SKILL.md"
	oldSkillContent := []byte("retired unprefixed skill\n")
	writeTestFile(t, filepath.Join(root, filepath.FromSlash(oldSkillRelative)), oldSkillContent, 0o644)
	modifiedOldSkillRelative := ".claude/skills/plan-write/SKILL.md"
	modifiedOldBaseline := []byte("retired baseline\n")
	modifiedOldContent := []byte("retired baseline\nLOCAL CHANGE\n")
	writeTestFile(t, filepath.Join(root, filepath.FromSlash(modifiedOldSkillRelative)), modifiedOldContent, 0o644)
	claudePath := filepath.Join(root, "CLAUDE.md")
	claudeText := string(readTestFile(t, claudePath))
	withBridge, err := replaceOrInsertBlock(claudeText, "CLAUDE-BRIDGE", "retired bridge")
	if err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, claudePath, []byte(withBridge), 0o644)

	state, found, err := loadManifest(root, "claude-code", integrationCatalog)
	if err != nil || !found {
		t.Fatalf("load manifest: found=%v err=%v", found, err)
	}
	state.ManagedFiles[aliasRelative] = hashBytes(aliasContent)
	state.ManagedFiles[oldSkillRelative] = hashBytes(oldSkillContent)
	state.ManagedFiles[modifiedOldSkillRelative] = hashBytes(modifiedOldBaseline)
	state.ManagedBlocks["CLAUDE.md"] = blockRecord{Name: "CLAUDE-BRIDGE", Hash: hashBytes([]byte("retired bridge"))}
	data, err := encodeManifest(state)
	if err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(root, filepath.FromSlash(manifestRelative("claude-code"))), data, 0o644)

	report, err := Install(options)
	if err != nil {
		t.Fatal(err)
	}
	assertNotExists(t, filepath.Join(root, filepath.FromSlash(aliasRelative)))
	assertNotExists(t, filepath.Join(root, filepath.FromSlash(oldSkillRelative)))
	if got := readTestFile(t, filepath.Join(root, filepath.FromSlash(modifiedOldSkillRelative))); !reflect.DeepEqual(got, modifiedOldContent) {
		t.Fatalf("locally modified retired skill changed to %q", got)
	}
	if !containsString(report.LocalModified, modifiedOldSkillRelative) {
		t.Fatalf("locally modified retired skill was not reported: %#v", report.LocalModified)
	}
	finalClaude := string(readTestFile(t, claudePath))
	if strings.Contains(finalClaude, "CLAUDE-BRIDGE") || !strings.Contains(finalClaude, marker("ROOT-CONTRACT", true, markerPrefix)) {
		t.Fatalf("retired bridge cleanup changed the current root contract: %q", finalClaude)
	}
	for _, suffix := range []string{
		"/claude-code/" + aliasRelative,
		"/claude-code/" + oldSkillRelative,
		"/claude-code/CLAUDE.md",
	} {
		if _, ok := findPathWithSuffix(report.Backups, suffix); !ok {
			t.Errorf("retired resource backup missing for %s: %#v", suffix, report.Backups)
		}
	}
}

func TestTwoAgentsCoexistWithOneSharedDocsBlock(t *testing.T) {
	root := t.TempDir()
	docsReadme := filepath.Join(root, "docs", "README.md")
	const projectDocs = "# Project docs\n\nKeep this project-owned text.\n"
	writeTestFile(t, docsReadme, []byte(projectDocs), 0o644)

	for _, agentName := range []string{"codex", "claude-code"} {
		if _, err := Install(Options{Target: root, Agent: agentName, AutogoVersion: integrationVersion}); err != nil {
			t.Fatalf("install %s: %v", agentName, err)
		}
	}
	assertRegularFile(t, filepath.Join(root, ".agents", "skills", "autogo-change-intake", "SKILL.md"))
	assertRegularFile(t, filepath.Join(root, ".claude", "skills", "autogo-change-intake", "SKILL.md"))
	assertRegularFile(t, filepath.Join(root, filepath.FromSlash(manifestRelative("codex"))))
	assertRegularFile(t, filepath.Join(root, filepath.FromSlash(manifestRelative("claude-code"))))
	got := string(readTestFile(t, docsReadme))
	if !strings.Contains(got, projectDocs) || strings.Count(got, marker("DOCS-README", true, markerPrefix)) != 1 {
		t.Fatalf("shared docs content after both installs = %q", got)
	}
}

func TestManifestCorruptionAndPathEscapeAreRejected(t *testing.T) {
	t.Run("corrupt JSON", func(t *testing.T) {
		root := t.TempDir()
		manifestPath := filepath.Join(root, filepath.FromSlash(manifestRelative("codex")))
		writeTestFile(t, manifestPath, []byte("{not-json\n"), 0o644)
		if _, err := Install(Options{Target: root, Agent: "codex", AutogoVersion: integrationVersion}); err == nil || !strings.Contains(err.Error(), "invalid manifest") {
			t.Fatalf("corrupt manifest error = %v", err)
		}
		if got := readTestFile(t, manifestPath); string(got) != "{not-json\n" {
			t.Fatal("rejected corrupt manifest was modified")
		}
	})

	t.Run("managed path escapes root", func(t *testing.T) {
		base := t.TempDir()
		root := filepath.Join(base, "project")
		if err := os.Mkdir(root, 0o755); err != nil {
			t.Fatal(err)
		}
		outside := filepath.Join(base, "outside.txt")
		const outsideContent = "must survive\n"
		writeTestFile(t, outside, []byte(outsideContent), 0o644)

		state := newManifest("codex", integrationVersion, integrationCatalog)
		state.ManagedFiles["../outside.txt"] = hashBytes([]byte(outsideContent))
		data, err := json.MarshalIndent(state, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		manifestPath := filepath.Join(root, filepath.FromSlash(manifestRelative("codex")))
		writeTestFile(t, manifestPath, append(data, '\n'), 0o644)

		if _, err := Install(Options{Target: root, Agent: "codex", AutogoVersion: integrationVersion}); err == nil || !strings.Contains(err.Error(), "unsafe managed file") {
			t.Fatalf("escaping manifest error = %v", err)
		}
		if got := string(readTestFile(t, outside)); got != outsideContent {
			t.Fatalf("outside file changed to %q", got)
		}
		assertRegularFile(t, manifestPath)
	})

	t.Run("managed path is inside agent directory but not an autogo resource", func(t *testing.T) {
		root := t.TempDir()
		projectRelative := ".agents/project-owned.txt"
		projectContent := []byte("must survive\n")
		projectPath := filepath.Join(root, filepath.FromSlash(projectRelative))
		writeTestFile(t, projectPath, projectContent, 0o644)

		state := newManifest("codex", integrationVersion, integrationCatalog)
		state.ManagedFiles[projectRelative] = hashBytes(projectContent)
		data, err := encodeManifest(state)
		if err != nil {
			t.Fatal(err)
		}
		manifestPath := filepath.Join(root, filepath.FromSlash(manifestRelative("codex")))
		writeTestFile(t, manifestPath, data, 0o644)

		if _, err := Install(Options{Target: root, Agent: "codex", AutogoVersion: integrationVersion}); err == nil || !strings.Contains(err.Error(), "unrecognized managed file") {
			t.Fatalf("foreign managed file error = %v", err)
		}
		if got := readTestFile(t, projectPath); !reflect.DeepEqual(got, projectContent) {
			t.Fatalf("project-owned file changed to %q", got)
		}
	})
}

func TestNoMigrateLegacyDoesNotInspectOtherAgentDirectory(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "project")
	if err := os.Mkdir(root, 0o755); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(base, "outside-agents")
	if err := os.Mkdir(outside, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(root, ".agents")); err != nil {
		t.Fatal(err)
	}

	if _, err := Install(Options{
		Target:          root,
		Agent:           "claude-code",
		AutogoVersion:   integrationVersion,
		NoMigrateLegacy: true,
	}); err != nil {
		t.Fatalf("--no-migrate-legacy inspected unrelated .agents path: %v", err)
	}
	assertRegularFile(t, filepath.Join(root, ".claude", "skills", "autogo-change-intake", "SKILL.md"))
}

func TestInstallRejectsSymlinkedAgentDirectory(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(root, ".agents")); err != nil {
		t.Fatal(err)
	}

	if _, err := Install(Options{Target: root, Agent: "codex", AutogoVersion: integrationVersion}); err == nil || !strings.Contains(err.Error(), "symlink") {
		t.Fatalf("symlinked agent directory error = %v", err)
	}
	entries, err := os.ReadDir(outside)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("installer wrote through agent-directory symlink: %v", entries)
	}
	assertNotExists(t, filepath.Join(root, ".autogo"))
}

func TestInstallRollsBackWhenManagedBlockIsInvalid(t *testing.T) {
	root := t.TempDir()
	original := []byte("# Project rules\n\n<!-- AGENT-HARNESS:BEGIN ROOT-CONTRACT -->\nbroken\n")
	writeTestFile(t, filepath.Join(root, "AGENTS.md"), original, 0o644)

	if _, err := Install(Options{Target: root, Agent: "codex", AutogoVersion: integrationVersion}); err == nil || !strings.Contains(err.Error(), "unbalanced managed block") {
		t.Fatalf("invalid managed block error = %v", err)
	}
	if got := readTestFile(t, filepath.Join(root, "AGENTS.md")); !reflect.DeepEqual(got, original) {
		t.Fatalf("root instructions changed after rollback: %q", got)
	}
	for _, relative := range []string{".agents", ".autogo", "docs"} {
		assertNotExists(t, filepath.Join(root, relative))
	}
}

func TestInstallRollbackRestoresPreexistingEmptyAgentDirectory(t *testing.T) {
	root := t.TempDir()
	agentDirectory := filepath.Join(root, ".agents")
	if err := os.Mkdir(agentDirectory, 0o700); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(root, "AGENTS.md"), []byte("<!-- AGENT-HARNESS:BEGIN ROOT-CONTRACT -->\nbroken\n"), 0o644)

	if _, err := Install(Options{Target: root, Agent: "codex", AutogoVersion: integrationVersion}); err == nil {
		t.Fatal("expected invalid managed block to fail")
	}
	info, err := os.Stat(agentDirectory)
	if err != nil {
		t.Fatalf("preexisting agent directory was not restored: %v", err)
	}
	if got := info.Mode().Perm(); got != 0o700 {
		t.Fatalf("preexisting agent directory mode = %o, want 700", got)
	}
	entries, err := os.ReadDir(agentDirectory)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("preexisting agent directory is not empty after rollback: %v", entries)
	}
}

func TestLegacyMigrationPreservesProjectStateAndForeignManifest(t *testing.T) {
	t.Run("recognized legacy runtime", func(t *testing.T) {
		root := t.TempDir()
		legacyFiles := map[string][]byte{
			"harness":                         []byte("#!/bin/sh\nexec python3 \"$PWD/.harness/runtime/harness_cli.py\" \"$@\"\n"),
			".harness/runtime/harness_cli.py": []byte("\"\"\"Agent Harness v0.1.0 command-line runtime\"\"\"\n"),
			".harness/config.yaml":            []byte("legacy: true\n"),
		}
		hashes := make(map[string]string, len(legacyFiles))
		for relative, content := range legacyFiles {
			writeTestFile(t, filepath.Join(root, filepath.FromSlash(relative)), content, 0o644)
			hashes[relative] = hashBytes(content)
		}
		legacyState := legacyManifest{Files: hashes}
		legacyJSON, err := json.Marshal(legacyState)
		if err != nil {
			t.Fatal(err)
		}
		writeTestFile(t, filepath.Join(root, ".harness", "manifest.json"), append(legacyJSON, '\n'), 0o644)

		preserved := map[string]string{
			"PROGRESS.md":                     "# Existing progress\n",
			"WORKGRAPH.yaml":                  "version: 1\nitems: {}\n",
			"docs/specs/SPEC-001.md":          "# Existing spec\n",
			"docs/README.md":                  "# Existing docs\n\nKeep project docs.\n",
			".harness/artifacts/evidence.log": "keep historical evidence\n",
		}
		for relative, content := range preserved {
			writeTestFile(t, filepath.Join(root, filepath.FromSlash(relative)), []byte(content), 0o644)
		}

		report, err := Install(Options{Target: root, Agent: "codex", AutogoVersion: integrationVersion})
		if err != nil {
			t.Fatal(err)
		}
		for relative := range legacyFiles {
			assertNotExists(t, filepath.Join(root, filepath.FromSlash(relative)))
			if !containsString(report.RemovedLegacy, relative) {
				t.Errorf("removed legacy report does not contain %q: %#v", relative, report.RemovedLegacy)
			}
		}
		assertNotExists(t, filepath.Join(root, ".harness", "manifest.json"))
		for relative, content := range preserved {
			got := string(readTestFile(t, filepath.Join(root, filepath.FromSlash(relative))))
			if relative == "docs/README.md" {
				if !strings.Contains(got, content) || !strings.Contains(got, marker("DOCS-README", true, markerPrefix)) {
					t.Errorf("docs README was not safely merged: %q", got)
				}
				continue
			}
			if got != content {
				t.Errorf("preserved %s = %q, want %q", relative, got, content)
			}
		}
	})

	t.Run("Claude-first preserves the legacy Codex projection", func(t *testing.T) {
		root := t.TempDir()
		legacyFiles := map[string][]byte{
			"harness":                               []byte("#!/bin/sh\nexec python3 .harness/runtime/harness_cli.py\n"),
			".harness/runtime/harness_cli.py":       []byte("\"\"\"Agent Harness v0.1.0 command-line runtime\"\"\"\n"),
			".agents/skills/change-intake/SKILL.md": []byte("old Codex skill\n"),
			".agents/workflows/strict.yaml":         []byte("old: workflow\n"),
		}
		hashes := make(map[string]string, len(legacyFiles))
		for relative, content := range legacyFiles {
			writeTestFile(t, filepath.Join(root, filepath.FromSlash(relative)), content, 0o644)
			hashes[relative] = hashBytes(content)
		}
		oldIndexRelative := ".agents/INDEX.md"
		writeTestFile(t, filepath.Join(root, filepath.FromSlash(oldIndexRelative)), []byte("<!-- HARNESS:BEGIN SKILL-INDEX -->\nold index\n<!-- HARNESS:END SKILL-INDEX -->\n"), 0o644)
		legacyData, err := json.Marshal(legacyManifest{Files: hashes})
		if err != nil {
			t.Fatal(err)
		}
		legacyManifestPath := filepath.Join(root, ".harness", "manifest.json")
		writeTestFile(t, legacyManifestPath, append(legacyData, '\n'), 0o644)

		claudeReport, err := Install(Options{Target: root, Agent: "claude-code", AutogoVersion: integrationVersion})
		if err != nil {
			t.Fatal(err)
		}
		assertRegularFile(t, legacyManifestPath)
		for _, relative := range []string{".agents/skills/change-intake/SKILL.md", ".agents/workflows/strict.yaml", oldIndexRelative} {
			assertRegularFile(t, filepath.Join(root, filepath.FromSlash(relative)))
		}
		if !containsString(claudeReport.PreservedLegacy, ".harness/manifest.json (pending codex migration)") {
			t.Fatalf("Claude-first install did not report deferred Codex migration: %#v", claudeReport.PreservedLegacy)
		}

		codexReport, err := Install(Options{Target: root, Agent: "codex", AutogoVersion: integrationVersion})
		if err != nil {
			t.Fatal(err)
		}
		assertNotExists(t, legacyManifestPath)
		assertNotExists(t, filepath.Join(root, ".agents", "skills", "change-intake", "SKILL.md"))
		assertNotExists(t, filepath.Join(root, ".agents", "workflows", "strict.yaml"))
		migratedSkill := string(readTestFile(t, filepath.Join(root, ".agents", "skills", "autogo-change-intake", "SKILL.md")))
		if !strings.Contains(migratedSkill, "\nname: autogo-") {
			t.Errorf("Codex migration did not install prefixed skill: %q", migratedSkill)
		}
		migratedIndex := string(readTestFile(t, filepath.Join(root, filepath.FromSlash(oldIndexRelative))))
		if strings.Contains(migratedIndex, "old index") || !strings.Contains(migratedIndex, "# Skill Index") {
			t.Errorf("Codex migration did not refresh index: %q", migratedIndex)
		}
		if codexReport.Partial() {
			t.Fatalf("deferred Codex migration became partial: %#v", codexReport)
		}
	})

	t.Run("foreign .harness manifest", func(t *testing.T) {
		root := t.TempDir()
		foreignManifest := []byte("{\"owner\":\"another-tool\",\"files\":{\"custom.txt\":\"deadbeef\"}}\n")
		manifestPath := filepath.Join(root, ".harness", "manifest.json")
		customPath := filepath.Join(root, ".harness", "custom.txt")
		writeTestFile(t, manifestPath, foreignManifest, 0o644)
		writeTestFile(t, customPath, []byte("foreign project state\n"), 0o644)

		report, err := Install(Options{Target: root, Agent: "codex", AutogoVersion: integrationVersion})
		if err != nil {
			t.Fatal(err)
		}
		if got := readTestFile(t, manifestPath); !reflect.DeepEqual(got, foreignManifest) {
			t.Fatal("foreign manifest was modified")
		}
		if got := string(readTestFile(t, customPath)); got != "foreign project state\n" {
			t.Fatalf("foreign project state changed to %q", got)
		}
		if len(report.PreservedLegacy) == 0 {
			t.Fatalf("foreign manifest was not reported as preserved: %#v", report)
		}
	})
}

func TestLegacyMigrationResumesAfterNoMigrateRun(t *testing.T) {
	root := t.TempDir()
	legacyRelative := ".agents/skills/change-intake/SKILL.md"
	legacyContent := []byte("old Codex skill\n")
	writeTestFile(t, filepath.Join(root, filepath.FromSlash(legacyRelative)), legacyContent, 0o644)
	legacyData, err := json.Marshal(legacyManifest{
		Files: map[string]string{
			legacyRelative: hashBytes(legacyContent),
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	legacyManifestPath := filepath.Join(root, ".harness", "manifest.json")
	writeTestFile(t, legacyManifestPath, append(legacyData, '\n'), 0o644)

	_, err = Install(Options{Target: root, Agent: "codex", AutogoVersion: integrationVersion, NoMigrateLegacy: true})
	if err != nil {
		t.Fatal(err)
	}
	if got := readTestFile(t, filepath.Join(root, filepath.FromSlash(legacyRelative))); !reflect.DeepEqual(got, legacyContent) {
		t.Fatalf("no-migrate run changed old skill to %q", got)
	}
	assertRegularFile(t, filepath.Join(root, ".agents", "skills", "autogo-change-intake", "SKILL.md"))
	assertRegularFile(t, legacyManifestPath)

	second, err := Install(Options{Target: root, Agent: "codex", AutogoVersion: integrationVersion})
	if err != nil {
		t.Fatal(err)
	}
	if second.Partial() {
		t.Fatalf("resumed legacy migration remained partial: %#v", second)
	}
	assertNotExists(t, filepath.Join(root, filepath.FromSlash(legacyRelative)))
	got := string(readTestFile(t, filepath.Join(root, ".agents", "skills", "autogo-change-intake", "SKILL.md")))
	if !strings.Contains(got, "\nname: autogo-") {
		t.Fatalf("resumed migration did not retain prefixed skill: %q", got)
	}
	assertNotExists(t, legacyManifestPath)
}

func writeTestFile(t *testing.T, path string, content []byte, mode os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, content, mode); err != nil {
		t.Fatal(err)
	}
}

func readTestFile(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func assertRegularFile(t *testing.T, path string) {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat %s: %v", path, err)
	}
	if !info.Mode().IsRegular() {
		t.Fatalf("%s is not a regular file", path)
	}
}

func assertNotExists(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		t.Fatalf("expected %s not to exist, stat error=%v", path, err)
	}
}

func containsString(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

func findPathWithSuffix(values []string, suffix string) (string, bool) {
	for _, value := range values {
		if strings.HasSuffix(filepath.ToSlash(value), suffix) {
			return value, true
		}
	}
	return "", false
}
