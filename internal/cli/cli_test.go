package cli

import (
	"bytes"
	"strings"
	"testing"
)

func TestParseDefaultsAndFlexibleTargetPosition(t *testing.T) {
	t.Parallel()
	parsed, err := parse([]string{"-i", "project", "--dry-run"})
	if err != nil {
		t.Fatal(err)
	}
	if !parsed.install || parsed.agent != "codex" || parsed.target != "project" || !parsed.dryRun {
		t.Fatalf("unexpected options: %#v", parsed)
	}
}

func TestParseClaudeInstall(t *testing.T) {
	t.Parallel()
	parsed, err := parse([]string{"--agent", "claude-code", "--install"})
	if err != nil {
		t.Fatal(err)
	}
	if !parsed.install || parsed.agent != "claude-code" || parsed.target != "." {
		t.Fatalf("unexpected options: %#v", parsed)
	}
}

func TestParseRejectsInvalidCombinations(t *testing.T) {
	t.Parallel()
	tests := [][]string{
		{},
		{"-i", "-i"},
		{"-i", "--agent", "cursor"},
		{"-i", "one", "two"},
		{"-i", "one", "--target", "two"},
	}
	for _, arguments := range tests {
		if _, err := parse(arguments); err == nil {
			t.Errorf("parse(%q) unexpectedly succeeded", arguments)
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

func TestRunHelpShowsSingleInstallAction(t *testing.T) {
	t.Parallel()
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	if code := Run([]string{"--help"}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit=%d stderr=%s", code, stderr.String())
	}
	for _, want := range []string{
		"Usage:\n  autogo -i|--install [options] [target]",
		"-a, --agent NAME",
		"--no-migrate-legacy",
	} {
		if !strings.Contains(stdout.String(), want) {
			t.Fatalf("help is missing %q:\n%s", want, stdout.String())
		}
	}
}
