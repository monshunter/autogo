package install

import (
	"strings"
	"testing"
)

func TestManagedBlockLifecycle(t *testing.T) {
	t.Parallel()
	initial := "# Project\n\nKeep me.\n"
	merged, err := replaceOrInsertBlock(initial, "ROOT-CONTRACT", "managed")
	if err != nil {
		t.Fatal(err)
	}
	mergedAgain, err := replaceOrInsertBlock(merged, "ROOT-CONTRACT", "managed")
	if err != nil {
		t.Fatal(err)
	}
	if mergedAgain != merged {
		t.Fatalf("block insertion is not idempotent:\n%s", mergedAgain)
	}
	removed, body, found, err := removeBlock(merged, "ROOT-CONTRACT")
	if err != nil || !found || body != "managed" {
		t.Fatalf("removeBlock: found=%v body=%q err=%v", found, body, err)
	}
	if removed != initial {
		t.Fatalf("removed content %q, want %q", removed, initial)
	}
}

func TestManagedBlockRejectsUnbalancedMarkers(t *testing.T) {
	t.Parallel()
	text := "<!-- AGENT-HARNESS:BEGIN ROOT-CONTRACT -->\nbody\n"
	if _, err := replaceOrInsertBlock(text, "ROOT-CONTRACT", "new"); err == nil {
		t.Fatal("expected unbalanced marker error")
	}
}

func TestManagedBlockOperationsPreserveProjectMarkdownWhitespace(t *testing.T) {
	t.Parallel()
	const prefix = "Project line with hard break  \n\n"
	const suffix = "\n\n    indented project text  \n"
	original := prefix + renderBlock("ROOT-CONTRACT", "old body") + suffix

	updated, err := replaceOrInsertBlock(original, "ROOT-CONTRACT", "new body")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(updated, prefix) || !strings.HasSuffix(updated, suffix) {
		t.Fatalf("replace changed project whitespace: %q", updated)
	}

	removed, body, found, err := removeBlock(updated, "ROOT-CONTRACT")
	if err != nil || !found || body != "new body" {
		t.Fatalf("remove block: found=%v body=%q err=%v", found, body, err)
	}
	if !strings.Contains(removed, "Project line with hard break  \n") || !strings.Contains(removed, "    indented project text  \n") {
		t.Fatalf("remove changed project Markdown whitespace: %q", removed)
	}
}
