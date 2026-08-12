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

## Spec/Design decision matrix

| Type | Boundary ID | Decision | Target | Reason |
|---|---|---|---|---|
| Spec | ` + "`delivery-trace`" + ` | ` + "`UPDATE`" + ` | [SPEC-101](../specs/SPEC-101.md) | 现有行为 owner 继续拥有本次语义更新 |
| Design | ` + "`delivery-trace`" + ` | ` + "`REFERENCE`" + ` | [DESIGN-101](../architecture/DESIGN-101.md) | 现有架构已完整支撑本次行为变化 |
`,
		"docs/specs/SPEC-101.md": `# SPEC-101：交付闭环

Boundary ID：` + "`delivery-trace`" + `

Owner boundary：Standard 交付追踪的长期行为合同

Status：active
`,
		"docs/specs/INDEX.md": `# Specs Index

| ID | 文件 |
|---|---|
| SPEC-101 | [SPEC-101.md](SPEC-101.md) |
`,
		"docs/architecture/DESIGN-101.md": `# DESIGN-101：交付闭环

Boundary ID：` + "`delivery-trace`" + `

Owner boundary：Standard 交付追踪的长期架构方案

Status：active
`,
		"docs/architecture/INDEX.md": `# Architecture Index

| ID | 文件 |
|---|---|
| DESIGN-101 | [DESIGN-101.md](DESIGN-101.md) |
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
	return writeTraceFixtureWithBaseline(t, overrides, nil, removed...)
}

func writeTraceFixtureWithBaseline(t *testing.T, overrides, baselineOverrides map[string]string, removed ...string) string {
	t.Helper()
	root := t.TempDir()
	files := traceFixtureFiles()
	for path, content := range overrides {
		files[path] = content
	}
	for _, path := range removed {
		delete(files, path)
	}
	review := files["docs/reviews/REVIEW-101-plan.md"]
	isDecisionTarget := func(path, decision string) bool {
		name := filepath.Base(path)
		for _, line := range strings.Split(review, "\n") {
			if strings.Contains(line, "| `"+decision+"` |") && strings.Contains(line, name) {
				return true
			}
		}
		return false
	}
	writeFiles := func(selected map[string]string) {
		for path, content := range selected {
			full := filepath.Join(root, filepath.FromSlash(path))
			if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	baseline := make(map[string]string, len(files))
	for path, content := range files {
		if !isDecisionTarget(path, "CREATE") {
			baseline[path] = content
		}
	}
	for path, content := range baselineOverrides {
		baseline[path] = content
	}
	writeFiles(baseline)
	for _, args := range [][]string{
		{"init", "-q"},
		{"add", "."},
		{"-c", "user.name=AutoGo Test", "-c", "user.email=autogo@example.invalid", "commit", "-q", "-m", "fixture baseline"},
	} {
		command := exec.Command("git", args...)
		command.Dir = root
		if output, err := command.CombinedOutput(); err != nil {
			t.Fatalf("initialize Git fixture: %v\n%s", err, output)
		}
	}
	current := make(map[string]string)
	for path, content := range files {
		if isDecisionTarget(path, "CREATE") {
			current[path] = content
		} else if isDecisionTarget(path, "UPDATE") {
			current[path] = content + "\n本次 Plan 更新。\n"
		}
	}
	writeFiles(current)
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
			"docs/reviews/REVIEW-101-plan.md": "# REVIEW-101：Plan Review\n\n父 Plan：PLAN-101\n\n## Spec/Design decision matrix\n\n| Type | Boundary ID | Decision | Target | Reason |\n|---|---|---|---|---|\n| Spec | — | `NOT_NEEDED` | — | 本 Plan 只执行现有合同内的运行验证 |\n| Design | — | `NOT_NEEDED` | — | 本 Plan 不改变长期架构或组件职责 |\n",
		}, "docs/specs/SPEC-101.md", "docs/specs/INDEX.md", "docs/architecture/DESIGN-101.md", "docs/architecture/INDEX.md")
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
				"docs/reviews/REVIEW-101-plan.md": "# REVIEW-101：Plan Review\n\n父 Plan：PLAN-101\n\n## Spec/Design decision matrix\n\n| Type | Boundary ID | Decision | Target | Reason |\n|---|---|---|---|---|\n| Spec | `new-capability` | `CREATE` | — | 新增可独立演进的用户行为边界 |\n| Design | — | `NOT_NEEDED` | — | 现有架构可以直接承载该行为 |\n",
			},
			code: "ARTIFACT_TARGET_INVALID",
		},
		{
			name: "spec boundary mismatch",
			overrides: map[string]string{
				"docs/specs/SPEC-101.md": "# SPEC-101：交付闭环\n\nBoundary ID：`other-boundary`\n\nOwner boundary：另一个长期行为合同边界\n\nStatus：active\n",
			},
			code: "ARTIFACT_BOUNDARY_MISMATCH",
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

func TestDeliveryTraceArtifactDecisionFixtures(t *testing.T) {
	t.Run("create", func(t *testing.T) {
		root := writeTraceFixture(t, map[string]string{
			"docs/reviews/REVIEW-101-plan.md": "# REVIEW-101：Plan Review\n\n父 Plan：PLAN-101\n\n## Spec/Design decision matrix\n\n| Type | Boundary ID | Decision | Target | Reason |\n|---|---|---|---|---|\n| Spec | `delivery-trace` | `CREATE` | [SPEC-101](../specs/SPEC-101.md) | 新增可独立验收和演进的行为边界 |\n| Design | — | `NOT_NEEDED` | — | 现有架构可以直接承载该行为 |\n",
		}, "docs/architecture/DESIGN-101.md", "docs/architecture/INDEX.md")
		if output, err := runDeliveryTrace(t, root, "strict", true); err != nil {
			t.Fatalf("CREATE fixture failed: %v\n%s", err, output)
		}
	})

	t.Run("multiple spec boundaries", func(t *testing.T) {
		root := writeTraceFixture(t, map[string]string{
			"docs/reviews/REVIEW-101-plan.md": "# REVIEW-101：Plan Review\n\n父 Plan：PLAN-101\n\n## Spec/Design decision matrix\n\n| Type | Boundary ID | Decision | Target | Reason |\n|---|---|---|---|---|\n| Spec | `delivery-trace` | `UPDATE` | [SPEC-101](../specs/SPEC-101.md) | 现有行为 owner 继续拥有本次语义更新 |\n| Spec | `new-boundary` | `CREATE` | [SPEC-102](../specs/SPEC-102.md) | 新增可独立验收和演进的行为边界 |\n| Design | — | `NOT_NEEDED` | — | 本 Plan 不改变长期架构或组件职责 |\n",
			"docs/specs/SPEC-102.md":          "# SPEC-102：新边界\n\nBoundary ID：`new-boundary`\n\nOwner boundary：独立的新用户行为合同边界\n\nStatus：active\n",
			"docs/specs/INDEX.md":             "# Specs Index\n\n| ID | 文件 |\n|---|---|\n| SPEC-101 | [SPEC-101.md](SPEC-101.md) |\n| SPEC-102 | [SPEC-102.md](SPEC-102.md) |\n",
		}, "docs/architecture/DESIGN-101.md", "docs/architecture/INDEX.md")
		if output, err := runDeliveryTrace(t, root, "strict", true); err != nil {
			t.Fatalf("multi-boundary fixture failed: %v\n%s", err, output)
		}
	})

	t.Run("legacy update collects stable identity", func(t *testing.T) {
		root := writeTraceFixtureWithBaseline(t, nil, map[string]string{
			"docs/specs/SPEC-101.md": "# SPEC-101：无稳定身份的旧文档\n",
		})
		if output, err := runDeliveryTrace(t, root, "strict", true); err != nil {
			t.Fatalf("legacy UPDATE fixture failed: %v\n%s", err, output)
		}
	})

	t.Run("superseded replacement", func(t *testing.T) {
		root := writeTraceFixture(t, map[string]string{
			"docs/reviews/REVIEW-101-plan.md": "# REVIEW-101：Plan Review\n\n父 Plan：PLAN-101\n\n## Spec/Design decision matrix\n\n| Type | Boundary ID | Decision | Target | Reason |\n|---|---|---|---|---|\n| Spec | `delivery-trace` | `UPDATE` | [SPEC-101](../specs/SPEC-101.md) | 旧行为边界由新的独立 owner 整体替代 |\n| Spec | `delivery-trace-v2` | `CREATE` | [SPEC-102](../specs/SPEC-102.md) | 新行为具有独立验收和演进生命周期 |\n| Design | — | `NOT_NEEDED` | — | 本 Plan 不改变长期架构或组件职责 |\n",
			"docs/specs/SPEC-101.md":          "# SPEC-101：旧交付闭环\n\nBoundary ID：`delivery-trace`\n\nOwner boundary：Standard 交付追踪的历史行为合同\n\nStatus：superseded\n\nSuperseded by：[SPEC-102](SPEC-102.md)\n",
			"docs/specs/SPEC-102.md":          "# SPEC-102：新交付闭环\n\nBoundary ID：`delivery-trace-v2`\n\nOwner boundary：新版 Standard 交付追踪行为合同\n\nStatus：active\n",
			"docs/specs/INDEX.md":             "# Specs Index\n\n| ID | 文件 |\n|---|---|\n| SPEC-101 | [SPEC-101.md](SPEC-101.md) |\n| SPEC-102 | [SPEC-102.md](SPEC-102.md) |\n",
		}, "docs/architecture/DESIGN-101.md", "docs/architecture/INDEX.md")
		if output, err := runDeliveryTrace(t, root, "strict", true); err != nil {
			t.Fatalf("superseded fixture failed: %v\n%s", err, output)
		}
	})

	t.Run("reference target changed", func(t *testing.T) {
		root := writeTraceFixture(t, nil)
		path := filepath.Join(root, "docs", "architecture", "DESIGN-101.md")
		content, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, append(content, []byte("\n意外修改。\n")...), 0o644); err != nil {
			t.Fatal(err)
		}
		output, err := runDeliveryTrace(t, root, "strict", true)
		if err == nil || !strings.Contains(output, "REFERENCE_DIFF_MISMATCH") {
			t.Fatalf("REFERENCE mismatch was not rejected: %v\n%s", err, output)
		}
	})

	t.Run("not needed type changed", func(t *testing.T) {
		root := writeTraceFixture(t, map[string]string{
			"docs/reviews/REVIEW-101-plan.md": "# REVIEW-101：Plan Review\n\n父 Plan：PLAN-101\n\n## Spec/Design decision matrix\n\n| Type | Boundary ID | Decision | Target | Reason |\n|---|---|---|---|---|\n| Spec | — | `NOT_NEEDED` | — | 本 Plan 不需要长期行为文档 |\n| Design | — | `NOT_NEEDED` | — | 本 Plan 不需要长期架构文档 |\n",
		}, "docs/specs/SPEC-101.md", "docs/specs/INDEX.md", "docs/architecture/DESIGN-101.md", "docs/architecture/INDEX.md")
		path := filepath.Join(root, "docs", "architecture", "DESIGN-102.md")
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("# DESIGN-102：意外设计变更\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		output, err := runDeliveryTrace(t, root, "strict", true)
		if err == nil || !strings.Contains(output, "NOT_NEEDED_DIFF_CONFLICT") {
			t.Fatalf("NOT_NEEDED mismatch was not rejected: %v\n%s", err, output)
		}
	})

	tests := []struct {
		name      string
		overrides map[string]string
		code      string
	}{
		{
			name: "duplicate active owner",
			overrides: map[string]string{
				"docs/specs/SPEC-102.md": "# SPEC-102：重复边界\n\nBoundary ID：`delivery-trace`\n\nOwner boundary：重复的 Standard 交付追踪行为合同\n\nStatus：active\n",
				"docs/specs/INDEX.md":    "# Specs Index\n\n| ID | 文件 |\n|---|---|\n| SPEC-101 | [SPEC-101.md](SPEC-101.md) |\n| SPEC-102 | [SPEC-102.md](SPEC-102.md) |\n",
			},
			code: "ACTIVE_OWNER_DUPLICATE",
		},
		{
			name: "legacy update without identity",
			overrides: map[string]string{
				"docs/specs/SPEC-101.md": "# SPEC-101：尚未收编的旧文档\n",
			},
			code: "ARTIFACT_IDENTITY_MISSING",
		},
		{
			name: "superseded without replacement",
			overrides: map[string]string{
				"docs/specs/SPEC-101.md": "# SPEC-101：已被替代\n\nBoundary ID：`delivery-trace`\n\nOwner boundary：Standard 交付追踪的历史行为合同\n\nStatus：superseded\n",
			},
			code: "SUPERSEDED_TARGET_INVALID",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			root := writeTraceFixture(t, test.overrides)
			output, err := runDeliveryTrace(t, root, "strict", true)
			if err == nil || !strings.Contains(output, test.code) {
				t.Fatalf("strict fixture did not report %s: %v\n%s", test.code, err, output)
			}
		})
	}
}

func TestDeliveryTraceAuditIgnoresWorkWithoutStandardPlans(t *testing.T) {
	root := t.TempDir()
	output, err := runDeliveryTrace(t, root, "audit", false)
	if err != nil {
		t.Fatalf("empty non-Standard audit failed: %v\n%s", err, output)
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
	for _, code := range []string{"DECISION_MATRIX_MISSING", "SCENARIO_LINK_MISSING", "JOURNAL_DELIVERY_MISSING"} {
		if !strings.Contains(output, "WARNING "+code) {
			t.Errorf("audit did not report %s:\n%s", code, output)
		}
	}
}
