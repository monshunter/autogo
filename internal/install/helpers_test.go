package install

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestRenderedHelpersWorkForEachAgentLayout(t *testing.T) {
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 is unavailable; helpers are optional")
	}
	tests := []struct {
		agentName        string
		agentDir         string
		instructionsFile string
	}{
		{agentName: "codex", agentDir: ".agents", instructionsFile: "AGENTS.md"},
		{agentName: "claude-code", agentDir: ".claude", instructionsFile: "CLAUDE.md"},
	}
	for _, test := range tests {
		test := test
		t.Run(test.agentName, func(t *testing.T) {
			root := t.TempDir()
			if _, err := Install(Options{Target: root, Agent: test.agentName, AutogoVersion: integrationVersion}); err != nil {
				t.Fatal(err)
			}
			workspace := filepath.Join(root, "docs", "specs")
			writeTestFile(t, filepath.Join(workspace, "SPEC-001.md"), []byte("---\nid: SPEC-001\nkind: spec\ntitle: Test Spec\nstatus: approved\nupdated_at: 2026-08-04\n---\n\n# Test Spec\n"), 0o644)

			buildIndex := filepath.Join(root, test.agentDir, "internal", "build_index.py")
			output, err := exec.Command(python, buildIndex, "--root", root, "--all").CombinedOutput()
			if err != nil {
				t.Fatalf("build index: %v\n%s", err, output)
			}
			index := string(readTestFile(t, filepath.Join(workspace, "INDEX.md")))
			if !strings.Contains(index, "SPEC-001") || !strings.Contains(index, "[SPEC-001.md](SPEC-001.md)") {
				t.Fatalf("generated index is incomplete:\n%s", index)
			}

			writeTestFile(t, filepath.Join(root, "backend", test.instructionsFile), []byte("# Backend rules\n"), 0o644)
			resolve := filepath.Join(root, test.agentDir, "internal", "resolve_agents.py")
			output, err = exec.Command(python, resolve, "--root", root, "backend/service/new_file.go").CombinedOutput()
			if err != nil {
				t.Fatalf("resolve instructions: %v\n%s", err, output)
			}
			lines := strings.Fields(string(output))
			wantRoot := test.instructionsFile
			wantNested := filepath.ToSlash(filepath.Join("backend", test.instructionsFile))
			if len(lines) != 2 || lines[0] != wantRoot || lines[1] != wantNested {
				t.Fatalf("resolved instructions = %q, want [%q %q]", lines, wantRoot, wantNested)
			}

			validate := filepath.Join(root, test.agentDir, "internal", "validate_harness.py")
			output, err = exec.Command(python, validate, "--root", root, "--strict").CombinedOutput()
			if err != nil {
				t.Fatalf("validate harness: %v\n%s", err, output)
			}
			if !strings.Contains(string(output), "0 errors, 0 warnings") {
				t.Fatalf("unexpected validator output: %s", output)
			}

			if err := os.Remove(filepath.Join(root, "docs", "plans", "INDEX.md")); err != nil {
				t.Fatal(err)
			}
			output, err = exec.Command(python, validate, "--root", root, "--strict").CombinedOutput()
			if err == nil || !strings.Contains(string(output), "WORKSPACE_META_MISSING") {
				t.Fatalf("validator accepted incomplete docs structure: err=%v\n%s", err, output)
			}
		})
	}
}
