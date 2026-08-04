package safefs

import (
	"os"
	"path/filepath"
	"testing"
)

func TestValidateRelative(t *testing.T) {
	t.Parallel()
	for _, value := range []string{"", ".", "..", "../outside", "a/../../outside", "/absolute", "a/../b"} {
		if err := ValidateRelative(value); err == nil {
			t.Errorf("ValidateRelative(%q) accepted unsafe path", value)
		}
	}
	for _, value := range []string{"AGENTS.md", ".agents/skills/a/SKILL.md", ".autogo/manifests/codex.json"} {
		if err := ValidateRelative(value); err != nil {
			t.Errorf("ValidateRelative(%q): %v", value, err)
		}
	}
}

func TestResolveRejectsManagedSymlink(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(root, ".agents")); err != nil {
		t.Fatal(err)
	}
	if _, err := Resolve(root, ".agents/skills/a/SKILL.md"); err == nil {
		t.Fatal("expected symlink rejection")
	}
}
