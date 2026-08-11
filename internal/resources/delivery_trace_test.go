package resources

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func traceFixtureFiles() map[string]string {
	return map[string]string{
		"docs/plans/PLAN-101.md": `# PLAN-101：交付闭环正例

## Phase 1：验收

- [x] 1.1 完成真实 Chrome E2E [SCN-101](../scenarios/SCN-101.md)
`,
		"docs/reviews/REVIEW-101-plan.md": `# REVIEW-101：Plan Review

父 Plan：[PLAN-101](../plans/PLAN-101.md)

## Contract decision

CREATE。本 Plan 新增用户行为，使用当前 Plan 唯一拥有的 [SPEC-101](../specs/SPEC-101.md)。
`,
		"docs/specs/SPEC-101.md": `# SPEC-101：交付闭环

父 Plan：[PLAN-101](../plans/PLAN-101.md)
`,
		"docs/scenarios/SCN-101.md": `# SCN-101：真实浏览器验收
`,
		"docs/scenarios/INDEX.md": `# Scenarios Index

| ID | 文件 |
|---|---|
| SCN-101 | [SCN-101.md](SCN-101.md) |
`,
		"docs/journal/JRN-101.md": `# JRN-101：交付日志

记录类型：delivery

Plan：[PLAN-101](../plans/PLAN-101.md)

Session Review：NO_EVOLUTION
`,
		"docs/journal/INDEX.md": `# Journal Index

| ID | 文件 |
|---|---|
| JRN-101 | [JRN-101.md](JRN-101.md) |
`,
	}
}

func writeTraceFixture(t *testing.T, overrides map[string]string, removed ...string) string {
	t.Helper()
	root := t.TempDir()
	files := traceFixtureFiles()
	for path, content := range overrides {
		files[path] = content
	}
	for _, path := range removed {
		delete(files, path)
	}
	for path, content := range files {
		full := filepath.Join(root, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func runDeliveryTrace(t *testing.T, root, mode string, withPlan bool) (string, error) {
	t.Helper()
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 is required for delivery trace tests")
	}
	repoRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	script := filepath.Join(repoRoot, "harness", "locales", "zh-CN", "skills", "autogo-change-close", "scripts", "validate_delivery_trace.py")
	args := []string{script, "--root", root, "--mode", mode}
	if withPlan {
		args = append(args, "--plan", "docs/plans/PLAN-101.md")
	}
	output, runErr := exec.Command(python, args...).CombinedOutput()
	return string(output), runErr
}

func TestDeliveryTraceStrictFixtures(t *testing.T) {
	t.Run("pass", func(t *testing.T) {
		output, err := runDeliveryTrace(t, writeTraceFixture(t, nil), "strict", true)
		if err != nil {
			t.Fatalf("strict fixture failed: %v\n%s", err, output)
		}
		if !strings.Contains(output, "delivery trace: 0 errors, 0 warnings, 1 plans") {
			t.Fatalf("unexpected strict output:\n%s", output)
		}
	})

	t.Run("not needed with reason", func(t *testing.T) {
		root := writeTraceFixture(t, map[string]string{
			"docs/reviews/REVIEW-101-plan.md": "# REVIEW-101：Plan Review\n\n父 Plan：PLAN-101\n\n## Contract decision\n\nNOT_NEEDED。本 Plan 只执行已有合同内的运行验证，不产生新的外部语义。\n",
		}, "docs/specs/SPEC-101.md")
		output, err := runDeliveryTrace(t, root, "strict", true)
		if err != nil {
			t.Fatalf("NOT_NEEDED fixture failed: %v\n%s", err, output)
		}
	})

	tests := []struct {
		name      string
		overrides map[string]string
		removed   []string
		code      string
	}{
		{
			name: "missing capability spec",
			overrides: map[string]string{
				"docs/reviews/REVIEW-101-plan.md": "# REVIEW-101：Plan Review\n\n父 Plan：PLAN-101\n\n## Contract decision\n\nCREATE。新增用户行为但没有 Spec。\n",
			},
			code: "CONTRACT_SPEC_MISSING",
		},
		{
			name: "spec owner mismatch",
			overrides: map[string]string{
				"docs/specs/SPEC-101.md": "# SPEC-101：交付闭环\n\n父 Plan：[PLAN-999](../plans/PLAN-999.md)\n",
			},
			code: "SPEC_OWNER_MISMATCH",
		},
		{
			name: "missing scenario",
			overrides: map[string]string{
				"docs/plans/PLAN-101.md": "# PLAN-101：交付闭环反例\n\n## Phase 1：验收\n\n- [x] 1.1 完成真实 Chrome E2E\n",
			},
			code: "SCENARIO_LINK_MISSING",
		},
		{
			name:    "missing journal",
			removed: []string{"docs/journal/JRN-101.md", "docs/journal/INDEX.md"},
			code:    "JOURNAL_DELIVERY_MISSING",
		},
		{
			name: "missing session review",
			overrides: map[string]string{
				"docs/journal/JRN-101.md": "# JRN-101：交付日志\n\n记录类型：delivery\n\nPlan：PLAN-101\n",
			},
			code: "SESSION_REVIEW_MISSING",
		},
		{
			name:    "missing scenario index",
			removed: []string{"docs/scenarios/INDEX.md"},
			code:    "INDEX_MISSING",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			root := writeTraceFixture(t, test.overrides, test.removed...)
			output, err := runDeliveryTrace(t, root, "strict", true)
			if err == nil {
				t.Fatalf("strict fixture unexpectedly passed:\n%s", output)
			}
			if !strings.Contains(output, test.code) {
				t.Fatalf("strict fixture did not report %s:\n%s", test.code, output)
			}
		})
	}
}

func TestDeliveryTraceAuditAllowsFastWithoutLifecycleDocuments(t *testing.T) {
	root := t.TempDir()
	output, err := runDeliveryTrace(t, root, "audit", false)
	if err != nil {
		t.Fatalf("empty Fast-style audit failed: %v\n%s", err, output)
	}
	if !strings.Contains(output, "delivery trace: 0 errors, 0 warnings, 0 plans") {
		t.Fatalf("unexpected empty audit output:\n%s", output)
	}
}

func TestDeliveryTraceAuditKeepsHistoricalGapsAsWarnings(t *testing.T) {
	root := writeTraceFixture(t, map[string]string{
		"PROGRESS.md": `# Project Progress

## Objectives

---
ID: OBJ-101
Objective: 历史交付
Status: 已完成
Plans:
- [x] [PLAN-101：历史交付](docs/plans/PLAN-101.md)
---
`,
		"docs/plans/PLAN-101.md": "# PLAN-101：历史交付\n\n## Phase 1：验收\n\n- [x] 1.1 完成真实 Chrome E2E\n",
	}, "docs/reviews/REVIEW-101-plan.md", "docs/journal/JRN-101.md", "docs/journal/INDEX.md")
	output, err := runDeliveryTrace(t, root, "audit", false)
	if err != nil {
		t.Fatalf("audit must not fail historical delivery: %v\n%s", err, output)
	}
	for _, code := range []string{"CONTRACT_DECISION_MISSING", "SCENARIO_LINK_MISSING", "JOURNAL_DELIVERY_MISSING"} {
		if !strings.Contains(output, "WARNING "+code) {
			t.Errorf("audit did not report %s:\n%s", code, output)
		}
	}
}
