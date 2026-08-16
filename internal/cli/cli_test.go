package cli

import (
	"bytes"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestParseBareInvocationDefaultsToInstall(t *testing.T) {
	t.Parallel()
	parsed, err := parse([]string{})
	if err != nil {
		t.Fatal(err)
	}
	if parsed.agent != "codex" || parsed.lang != "zh-CN" || parsed.target != "." {
		t.Fatalf("unexpected bare invocation defaults: %#v", parsed)
	}
}

func TestParseDefaultsAndFlexibleTargetPosition(t *testing.T) {
	t.Parallel()
	parsed, err := parse([]string{"project", "--dry-run"})
	if err != nil {
		t.Fatal(err)
	}
	if parsed.agent != "codex" || parsed.lang != "zh-CN" || parsed.target != "project" || !parsed.dryRun {
		t.Fatalf("unexpected options: %#v", parsed)
	}
}

func TestParseLanguageAndResourceRoot(t *testing.T) {
	t.Parallel()
	parsed, err := parse([]string{"--lang=zh", "--resource-root", "./harness"})
	if err != nil {
		t.Fatal(err)
	}
	if parsed.lang != "zh" || parsed.resourceRoot != "./harness" {
		t.Fatalf("unexpected options: %#v", parsed)
	}
}

func TestParseClaudeAgent(t *testing.T) {
	t.Parallel()
	parsed, err := parse([]string{"--agent", "claude-code"})
	if err != nil {
		t.Fatal(err)
	}
	if parsed.agent != "claude-code" || parsed.target != "." {
		t.Fatalf("unexpected options: %#v", parsed)
	}
}

func TestParseRejectsInvalidCombinations(t *testing.T) {
	t.Parallel()
	tests := [][]string{
		{"-i"},
		{"--install"},
		{"-i", "--force"},
		{"--install", "one", "two"},
		{"--agent", "cursor"},
		{"one", "two"},
		{"one", "--target", "two"},
	}
	for _, arguments := range tests {
		if _, err := parse(arguments); err == nil {
			t.Errorf("parse(%q) unexpectedly succeeded", arguments)
		}
	}
}

func TestParseRejectsInstallFlagAsUnknownOption(t *testing.T) {
	t.Parallel()
	for _, arguments := range [][]string{{"-i"}, {"--install"}} {
		if _, err := parse(arguments); err == nil || !strings.Contains(err.Error(), "unknown option") {
			t.Errorf("parse(%q) error = %v, want unknown option", arguments, err)
		}
	}
}

func TestRunVersion(t *testing.T) {
	t.Parallel()
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	if code := Run([]string{"--version"}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit=%d stderr=%s", code, stderr.String())
	}
	if !strings.HasPrefix(stdout.String(), "autogo ") {
		t.Fatalf("unexpected version output: %q", stdout.String())
	}
}

func TestRunHelpShowsDefaultInstallAction(t *testing.T) {
	t.Parallel()
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	if code := Run([]string{"--help"}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit=%d stderr=%s", code, stderr.String())
	}
	for _, want := range []string{
		"Usage:\n  autogo [options] [target]",
		"-a, --agent NAME",
		"--lang LANG",
		"--resource-root DIR",
		"--no-migrate-legacy",
	} {
		if !strings.Contains(stdout.String(), want) {
			t.Fatalf("help is missing %q:\n%s", want, stdout.String())
		}
	}
	if strings.Contains(stdout.String(), "--force") {
		t.Fatalf("help still publishes retired --force option:\n%s", stdout.String())
	}
	if strings.Contains(stdout.String(), "-i, --install") {
		t.Fatalf("help still publishes removed install flag:\n%s", stdout.String())
	}
}

func TestRunRejectsInstallFlag(t *testing.T) {
	t.Parallel()
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	for _, arguments := range [][]string{{"-i"}, {"--install"}, {"-i", "project"}} {
		stdout.Reset()
		stderr.Reset()
		if code := Run(arguments, &stdout, &stderr); code != 2 {
			t.Fatalf("Run(%q) exit=%d, want 2", arguments, code)
		}
		if !strings.Contains(stderr.String(), "unknown option") {
			t.Fatalf("Run(%q) stderr=%q, want unknown option", arguments, stderr.String())
		}
	}
}

func TestRunLoadsExternalChineseAndEnglishPacks(t *testing.T) {
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("resolve CLI test source path")
	}
	resourceRoot := filepath.Clean(filepath.Join(filepath.Dir(filename), "..", "..", "harness"))
	target := filepath.Join(t.TempDir(), "project")

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	arguments := []string{"--dry-run", "--lang", "zh", "--resource-root", resourceRoot, target}
	if code := Run(arguments, &stdout, &stderr); code != 0 {
		t.Fatalf("exit=%d stderr=%s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "Complete Personal Agent Harness would install") || !strings.Contains(stdout.String(), "lang=zh-CN") || strings.Contains(stdout.String(), "harness=") {
		t.Fatalf("external pack provenance missing from output: %q", stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	arguments = []string{"--dry-run", "--lang", "en", "--resource-root", resourceRoot, target}
	if code := Run(arguments, &stdout, &stderr); code != 0 {
		t.Fatalf("English pack: exit=%d stderr=%s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "lang=en-US") {
		t.Fatalf("English locale not canonicalized in output: %q", stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	arguments = []string{"--dry-run", "--lang", "ja", "--resource-root", resourceRoot, target}
	if code := Run(arguments, &stdout, &stderr); code != 1 || !strings.Contains(stderr.String(), "invalid Harness language") || !strings.Contains(stderr.String(), "zh-CN or en-US") {
		t.Fatalf("unsupported language rejection: exit=%d stderr=%q", code, stderr.String())
	}
}
