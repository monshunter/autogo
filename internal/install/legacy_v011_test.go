package install

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestV011DualProjectionMigratesOneSelectedAgentAtATime(t *testing.T) {
	root := t.TempDir()
	oldFiles := map[string]string{
		".agents/skills/spec-write/SKILL.md": "old canonical skill\n",
		".claude/skills/spec-write/SKILL.md": "old Claude wrapper\n",
		".claude/skills/continue/SKILL.md":   "old continue alias\n",
		".claude/skills/evo/SKILL.md":        "old evo alias\n",
	}
	managedFiles := make(map[string]string, len(oldFiles))
	for relative, content := range oldFiles {
		writeTestFile(t, filepath.Join(root, filepath.FromSlash(relative)), []byte(content), 0o644)
		managedFiles[relative] = hashBytes([]byte(content))
	}

	oldBlocks := map[string]blockRecord{}
	writeOldBlock := func(relative, name, body string) {
		t.Helper()
		content := renderBlock(name, body) + "\n"
		writeTestFile(t, filepath.Join(root, filepath.FromSlash(relative)), []byte(content), 0o644)
		oldBlocks[relative] = blockRecord{Name: name, Hash: hashBytes([]byte(strings.TrimSpace(body)))}
	}
	writeOldBlock("AGENTS.md", "ROOT-CONTRACT", "old root contract")
	writeOldBlock("docs/AGENTS.md", "DOCS-CONTRACT", "old docs contract")
	writeOldBlock("docs/README.md", "DOCS-README", "old docs readme")
	writeOldBlock("CLAUDE.md", "CLAUDE-BRIDGE", "old Claude bridge")
	originalClaude := "# Project-owned Claude rules\n\n" + renderBlock("CLAUDE-BRIDGE", "old Claude bridge") + "\n"
	writeTestFile(t, filepath.Join(root, "CLAUDE.md"), []byte(originalClaude), 0o644)

	oldState := v011Manifest{
		SchemaVersion:     2,
		HarnessVersion:    "0.1.1",
		DistributionModel: "installer-only-native-agent-first",
		ManagedFiles:      managedFiles,
		ManagedBlocks:     oldBlocks,
	}
	data, err := json.MarshalIndent(oldState, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	oldManifestPath := filepath.Join(root, filepath.FromSlash(v011ManifestRelative))
	writeTestFile(t, oldManifestPath, append(data, '\n'), 0o644)

	if _, err := Install(Options{Target: root, Agent: "codex", AutogoVersion: integrationVersion}); err != nil {
		t.Fatal(err)
	}
	assertRegularFile(t, filepath.Join(root, filepath.FromSlash(manifestRelative("codex"))))
	assertNotExists(t, filepath.Join(root, ".agents", "skills", "spec-write", "SKILL.md"))
	if got := string(readTestFile(t, filepath.Join(root, ".agents/skills/autogo-spec-write/SKILL.md"))); !strings.Contains(got, integrationCatalog.PackVersion) {
		t.Fatalf("prefixed Codex skill was not installed: %q", got)
	}
	if got := string(readTestFile(t, filepath.Join(root, ".claude/skills/spec-write/SKILL.md"))); got != oldFiles[".claude/skills/spec-write/SKILL.md"] {
		t.Fatalf("Codex migration touched Claude projection: %q", got)
	}
	assertRegularFile(t, oldManifestPath)

	claudeReport, err := Install(Options{Target: root, Agent: "claude-code", AutogoVersion: integrationVersion})
	if err != nil {
		t.Fatal(err)
	}
	assertRegularFile(t, filepath.Join(root, filepath.FromSlash(manifestRelative("claude-code"))))
	assertNotExists(t, filepath.Join(root, ".claude", "skills", "spec-write", "SKILL.md"))
	if got := string(readTestFile(t, filepath.Join(root, ".claude/skills/autogo-spec-write/SKILL.md"))); !strings.Contains(got, integrationCatalog.PackVersion) {
		t.Fatalf("prefixed Claude skill was not installed: %q", got)
	}
	assertNotExists(t, filepath.Join(root, ".claude/skills/continue/SKILL.md"))
	assertNotExists(t, filepath.Join(root, ".claude/skills/evo/SKILL.md"))
	claudeInstructions := string(readTestFile(t, filepath.Join(root, "CLAUDE.md")))
	if strings.Contains(claudeInstructions, "CLAUDE-BRIDGE") || !strings.Contains(claudeInstructions, marker("ROOT-CONTRACT", true, markerPrefix)) {
		t.Fatalf("Claude bridge was not migrated to root contract: %q", claudeInstructions)
	}
	claudeBackup, ok := findPathWithSuffix(claudeReport.Backups, "/claude-code/CLAUDE.md")
	if !ok {
		t.Fatalf("original Claude file backup missing: %#v", claudeReport.Backups)
	}
	if got := string(readTestFile(t, filepath.Join(root, filepath.FromSlash(claudeBackup)))); got != originalClaude {
		t.Fatalf("Claude migration backup contains intermediate state: %q", got)
	}
	for _, alias := range []string{"continue", "evo"} {
		suffix := "/claude-code/.claude/skills/" + alias + "/SKILL.md"
		if _, ok := findPathWithSuffix(claudeReport.Backups, suffix); !ok {
			t.Errorf("obsolete %s alias backup missing: %#v", alias, claudeReport.Backups)
		}
	}
	if _, err := os.Stat(oldManifestPath); !os.IsNotExist(err) {
		t.Fatalf("v0.1.1 manifest should be removed after both agents migrate, stat error=%v", err)
	}
}

func TestNoMigrateLegacyLeavesV011StateUntouched(t *testing.T) {
	root := t.TempDir()
	oldSkillRelative := ".agents/skills/spec-write/SKILL.md"
	oldSkill := []byte("old canonical skill\n")
	writeTestFile(t, filepath.Join(root, filepath.FromSlash(oldSkillRelative)), oldSkill, 0o644)
	oldState := v011Manifest{
		SchemaVersion:     2,
		HarnessVersion:    "0.1.1",
		DistributionModel: "installer-only-native-agent-first",
		ManagedFiles:      map[string]string{oldSkillRelative: hashBytes(oldSkill)},
		ManagedBlocks:     map[string]blockRecord{},
	}
	data, err := json.Marshal(oldState)
	if err != nil {
		t.Fatal(err)
	}
	oldManifestPath := filepath.Join(root, filepath.FromSlash(v011ManifestRelative))
	writeTestFile(t, oldManifestPath, append(data, '\n'), 0o644)

	_, err = Install(Options{Target: root, Agent: "codex", AutogoVersion: integrationVersion, NoMigrateLegacy: true})
	if err != nil {
		t.Fatal(err)
	}
	if got := readTestFile(t, filepath.Join(root, filepath.FromSlash(oldSkillRelative))); string(got) != string(oldSkill) {
		t.Fatalf("--no-migrate-legacy changed old skill to %q", got)
	}
	assertRegularFile(t, filepath.Join(root, ".agents", "skills", "autogo-spec-write", "SKILL.md"))
	assertRegularFile(t, oldManifestPath)
}

func TestV011MigrationResumesAfterNoMigrateRun(t *testing.T) {
	root := t.TempDir()
	oldFiles := map[string][]byte{
		".agents/skills/spec-write/SKILL.md": []byte("old canonical skill\n"),
		".claude/skills/spec-write/SKILL.md": []byte("old Claude skill\n"),
		".claude/skills/continue/SKILL.md":   []byte("old continue alias\n"),
	}
	managedFiles := make(map[string]string, len(oldFiles))
	for relative, content := range oldFiles {
		writeTestFile(t, filepath.Join(root, filepath.FromSlash(relative)), content, 0o644)
		managedFiles[relative] = hashBytes(content)
	}
	oldBlocks := map[string]blockRecord{}
	writeOldBlock := func(relative, name, body string) {
		t.Helper()
		writeTestFile(t, filepath.Join(root, filepath.FromSlash(relative)), []byte(renderBlock(name, body)+"\n"), 0o644)
		oldBlocks[relative] = blockRecord{Name: name, Hash: hashBytes([]byte(body))}
	}
	writeOldBlock("AGENTS.md", "ROOT-CONTRACT", "old root contract")
	writeOldBlock("docs/AGENTS.md", "DOCS-CONTRACT", "old docs contract")
	writeOldBlock("docs/README.md", "DOCS-README", "old docs readme")
	writeOldBlock("CLAUDE.md", "CLAUDE-BRIDGE", "old Claude bridge")
	oldState := v011Manifest{
		SchemaVersion:     2,
		HarnessVersion:    "0.1.1",
		DistributionModel: "installer-only-native-agent-first",
		ManagedFiles:      managedFiles,
		ManagedBlocks:     oldBlocks,
	}
	data, err := json.Marshal(oldState)
	if err != nil {
		t.Fatal(err)
	}
	oldManifestPath := filepath.Join(root, filepath.FromSlash(v011ManifestRelative))
	writeTestFile(t, oldManifestPath, append(data, '\n'), 0o644)

	_, err = Install(Options{Target: root, Agent: "claude-code", AutogoVersion: integrationVersion, NoMigrateLegacy: true})
	if err != nil {
		t.Fatal(err)
	}
	if got := string(readTestFile(t, filepath.Join(root, ".claude", "skills", "spec-write", "SKILL.md"))); got != "old Claude skill\n" {
		t.Fatalf("Claude no-migrate run changed old skill to %q", got)
	}
	assertRegularFile(t, oldManifestPath)

	if _, err := Install(Options{Target: root, Agent: "codex", AutogoVersion: integrationVersion, NoMigrateLegacy: true}); err != nil {
		t.Fatal(err)
	}
	if got := string(readTestFile(t, filepath.Join(root, ".agents", "skills", "spec-write", "SKILL.md"))); got != "old canonical skill\n" {
		t.Fatalf("Codex no-migrate run changed old skill to %q", got)
	}

	second, err := Install(Options{Target: root, Agent: "codex", AutogoVersion: integrationVersion})
	if err != nil {
		t.Fatal(err)
	}
	if second.Partial() {
		t.Fatalf("resumed Codex migration remained partial: %#v", second)
	}
	assertNotExists(t, filepath.Join(root, ".agents", "skills", "spec-write", "SKILL.md"))
	codexSkill := string(readTestFile(t, filepath.Join(root, ".agents", "skills", "autogo-spec-write", "SKILL.md")))
	if !strings.Contains(codexSkill, integrationCatalog.PackVersion) {
		t.Fatalf("resumed migration did not install prefixed Codex skill: %q", codexSkill)
	}
	if got := string(readTestFile(t, filepath.Join(root, "AGENTS.md"))); strings.Contains(got, "old root contract") {
		t.Fatalf("resumed migration did not refresh old Codex block: %q", got)
	}
	// Claude's old projection is still pending even though its new manifest was
	// created by --no-migrate-legacy. The shared v0.1.1 manifest must remain.
	assertRegularFile(t, oldManifestPath)
	if got := string(readTestFile(t, filepath.Join(root, ".claude", "skills", "spec-write", "SKILL.md"))); got != "old Claude skill\n" {
		t.Fatalf("Codex migration consumed Claude ownership: %q", got)
	}
	assertRegularFile(t, filepath.Join(root, ".claude", "skills", "continue", "SKILL.md"))
	if got := string(readTestFile(t, filepath.Join(root, "CLAUDE.md"))); !strings.Contains(got, "CLAUDE-BRIDGE") {
		t.Fatalf("Codex migration consumed Claude bridge: %q", got)
	}

	third, err := Install(Options{Target: root, Agent: "claude-code", AutogoVersion: integrationVersion})
	if err != nil {
		t.Fatal(err)
	}
	if third.Partial() {
		t.Fatalf("resumed Claude migration remained partial: %#v", third)
	}
	assertNotExists(t, filepath.Join(root, ".claude", "skills", "spec-write", "SKILL.md"))
	claudeSkill := string(readTestFile(t, filepath.Join(root, ".claude", "skills", "autogo-spec-write", "SKILL.md")))
	if !strings.Contains(claudeSkill, integrationCatalog.PackVersion) {
		t.Fatalf("resumed migration did not install prefixed Claude skill: %q", claudeSkill)
	}
	assertNotExists(t, filepath.Join(root, ".claude", "skills", "continue", "SKILL.md"))
	if got := string(readTestFile(t, filepath.Join(root, "CLAUDE.md"))); strings.Contains(got, "CLAUDE-BRIDGE") {
		t.Fatalf("resumed migration did not remove bridge: %q", got)
	}
	assertNotExists(t, oldManifestPath)
}

func TestV011ClaudeBridgeMigrationPreservesTargetFile(t *testing.T) {
	root := t.TempDir()
	const bridgeBody = "old Claude bridge"
	bridgeFile := renderBlock("CLAUDE-BRIDGE", bridgeBody) + "\n"
	writeTestFile(t, filepath.Join(root, "CLAUDE.md"), []byte(bridgeFile), 0o600)

	oldState := v011Manifest{
		SchemaVersion:     2,
		HarnessVersion:    "0.1.1",
		DistributionModel: "installer-only-native-agent-first",
		ManagedFiles:      map[string]string{},
		ManagedBlocks: map[string]blockRecord{
			"CLAUDE.md": {Name: "CLAUDE-BRIDGE", Hash: hashBytes([]byte(bridgeBody))},
		},
	}
	data, err := json.Marshal(oldState)
	if err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(root, filepath.FromSlash(v011ManifestRelative)), append(data, '\n'), 0o644)

	options := Options{Target: root, Agent: "claude-code", AutogoVersion: integrationVersion}
	if _, err := Install(options); err != nil {
		t.Fatal(err)
	}
	claudePath := filepath.Join(root, "CLAUDE.md")
	got := string(readTestFile(t, claudePath))
	if strings.Contains(got, "CLAUDE-BRIDGE") || !strings.Contains(got, marker("ROOT-CONTRACT", true, markerPrefix)) {
		t.Fatalf("CLAUDE.md was not migrated in place: %q", got)
	}
	if info, err := os.Stat(claudePath); err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("CLAUDE.md mode after migration: info=%v err=%v", info, err)
	}
}

func TestV011ManifestCannotClaimProjectOwnedAgentFile(t *testing.T) {
	root := t.TempDir()
	relative := ".agents/project-owned.txt"
	content := []byte("must survive\n")
	writeTestFile(t, filepath.Join(root, filepath.FromSlash(relative)), content, 0o644)
	oldState := v011Manifest{
		SchemaVersion:     2,
		HarnessVersion:    "0.1.1",
		DistributionModel: "installer-only-native-agent-first",
		ManagedFiles:      map[string]string{relative: hashBytes(content)},
		ManagedBlocks:     map[string]blockRecord{},
	}
	data, err := json.Marshal(oldState)
	if err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(root, filepath.FromSlash(v011ManifestRelative)), append(data, '\n'), 0o644)

	if _, err := Install(Options{Target: root, Agent: "codex", AutogoVersion: integrationVersion}); err == nil || !strings.Contains(err.Error(), "unrecognized v0.1.1 managed file") {
		t.Fatalf("foreign v0.1.1 path error = %v", err)
	}
	if got := readTestFile(t, filepath.Join(root, filepath.FromSlash(relative))); string(got) != string(content) {
		t.Fatalf("project-owned agent file changed to %q", got)
	}
}
