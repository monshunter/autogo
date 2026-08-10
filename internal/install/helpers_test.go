package install

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestRenderedSkillScriptsWorkForEachAgentLayout(t *testing.T) {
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

			buildIndex := filepath.Join(root, test.agentDir, "skills", "autogo-doc-index", "scripts", "build_index.py")
			output, err := exec.Command(python, buildIndex, "--root", root, "--all").CombinedOutput()
			if err != nil {
				t.Fatalf("build index: %v\n%s", err, output)
			}
			index := string(readTestFile(t, filepath.Join(workspace, "INDEX.md")))
			if !strings.Contains(index, "SPEC-001") || !strings.Contains(index, "[SPEC-001.md](SPEC-001.md)") {
				t.Fatalf("generated index is incomplete:\n%s", index)
			}

			writeTestFile(t, filepath.Join(root, "backend", test.instructionsFile), []byte("# Backend rules\n"), 0o644)
			resolve := filepath.Join(root, test.agentDir, "skills", "autogo-instruction-resolve", "scripts", "resolve_agents.py")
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

			validate := filepath.Join(root, test.agentDir, "skills", "autogo-harness-validate", "scripts", "validate_harness.py")
			output, err = exec.Command(python, validate, "--root", root, "--strict").CombinedOutput()
			if err != nil {
				t.Fatalf("validate harness: %v\n%s", err, output)
			}
			if !strings.Contains(string(output), "0 errors, 0 warnings") {
				t.Fatalf("unexpected validator output: %s", output)
			}

			instructionsPath := filepath.Join(root, test.instructionsFile)
			originalInstructions := readTestFile(t, instructionsPath)
			retiredRoot := strings.Replace(string(originalInstructions), marker("ROOT-CONTRACT", false, markerPrefix), "\nR2\n"+marker("ROOT-CONTRACT", false, markerPrefix), 1)
			writeTestFile(t, instructionsPath, []byte(retiredRoot), 0o644)
			output, err = exec.Command(python, validate, "--root", root, "--strict").CombinedOutput()
			if err == nil || !strings.Contains(string(output), "ROOT_RETIRED_RISK") {
				t.Fatalf("validator accepted retired root risk semantics: err=%v\n%s", err, output)
			}
			writeTestFile(t, instructionsPath, originalInstructions, 0o644)

			optionalPlanGraph := strings.Replace(string(originalInstructions), "autogo-plan-write<br/>至少一份正式 Plan", "autogo-plan-write<br/>需要正式 Plan?", 1)
			writeTestFile(t, instructionsPath, []byte(optionalPlanGraph), 0o644)
			output, err = exec.Command(python, validate, "--root", root, "--strict").CombinedOutput()
			if err == nil || !strings.Contains(string(output), "ROOT_RETIRED_WORKFLOW") {
				t.Fatalf("validator accepted optional Standard Plan graph drift: err=%v\n%s", err, output)
			}
			writeTestFile(t, instructionsPath, originalInstructions, 0o644)

			intakePath := filepath.Join(root, test.agentDir, "skills", "autogo-change-intake", "SKILL.md")
			originalIntake := readTestFile(t, intakePath)
			retiredIntake := strings.Replace(string(originalIntake), "Fast 也不调用本 Skill", "Fast 可以调用本 Skill", 1)
			writeTestFile(t, intakePath, []byte(retiredIntake), 0o644)
			output, err = exec.Command(python, validate, "--root", root, "--strict").CombinedOutput()
			if err == nil || !strings.Contains(string(output), "SKILL_WORKFLOW") {
				t.Fatalf("validator accepted Fast-to-Intake workflow drift: err=%v\n%s", err, output)
			}
			writeTestFile(t, intakePath, originalIntake, 0o644)

			bodyTrigger := strings.Replace(string(originalIntake), "## 输入与发现", "## 触发条件\n\n- Fast\n\n## 输入与发现", 1)
			writeTestFile(t, intakePath, []byte(bodyTrigger), 0o644)
			output, err = exec.Command(python, validate, "--root", root, "--strict").CombinedOutput()
			if err == nil || !strings.Contains(string(output), "SKILL_TRIGGER_SECTION") {
				t.Fatalf("validator accepted post-trigger usage conditions: err=%v\n%s", err, output)
			}
			writeTestFile(t, intakePath, originalIntake, 0o644)

			missingUsageContext := strings.Replace(string(originalIntake), "时使用", "时处理", 1)
			writeTestFile(t, intakePath, []byte(missingUsageContext), 0o644)
			output, err = exec.Command(python, validate, "--root", root, "--strict").CombinedOutput()
			if err == nil || !strings.Contains(string(output), "SKILL_DESCRIPTION_CONTEXT") {
				t.Fatalf("validator accepted description without usage context: err=%v\n%s", err, output)
			}
			writeTestFile(t, intakePath, originalIntake, 0o644)

			reviewPath := filepath.Join(root, test.agentDir, "skills", "autogo-change-review", "SKILL.md")
			originalReview := readTestFile(t, reviewPath)
			writableReviewOnly := strings.Replace(string(originalReview), "项目状态也完全只读", "项目状态可以写入", 1)
			writeTestFile(t, reviewPath, []byte(writableReviewOnly), 0o644)
			output, err = exec.Command(python, validate, "--root", root, "--strict").CombinedOutput()
			if err == nil || !strings.Contains(string(output), "SKILL_WORKFLOW") {
				t.Fatalf("validator accepted writable standalone Review-only drift: err=%v\n%s", err, output)
			}
			writeTestFile(t, reviewPath, originalReview, 0o644)

			staleInternal := filepath.Join(root, test.agentDir, "internal", "stale.py")
			writeTestFile(t, staleInternal, []byte("# stale shared helper\n"), 0o644)
			output, err = exec.Command(python, validate, "--root", root, "--strict").CombinedOutput()
			if err == nil || !strings.Contains(string(output), "SHARED_INTERNAL") {
				t.Fatalf("validator accepted shared internal resources: err=%v\n%s", err, output)
			}
			if err := os.Remove(staleInternal); err != nil {
				t.Fatal(err)
			}
			if err := os.Remove(filepath.Dir(staleInternal)); err != nil {
				t.Fatal(err)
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
