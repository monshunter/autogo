package agent

import "testing"

func TestResolveAdapters(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		dir          string
		instructions string
	}{
		{name: "codex", dir: ".agents", instructions: "AGENTS.md"},
		{name: "claude-code", dir: ".claude", instructions: "CLAUDE.md"},
	}
	for _, test := range tests {
		test := test
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			adapter, err := Resolve(test.name)
			if err != nil {
				t.Fatal(err)
			}
			if adapter.AgentDir != test.dir || adapter.InstructionsFile != test.instructions {
				t.Fatalf("unexpected adapter: %#v", adapter)
			}
			got := adapter.Render("{{AGENT_DIR}}/skills {{INSTRUCTIONS_FILE}} {{HARNESS_VERSION}}", "1.2.3")
			want := test.dir + "/skills " + test.instructions + " 1.2.3"
			if got != want {
				t.Fatalf("rendered %q, want %q", got, want)
			}
		})
	}
}

func TestResolveRejectsUnknownAgent(t *testing.T) {
	t.Parallel()
	if _, err := Resolve("cursor"); err == nil {
		t.Fatal("expected unsupported agent error")
	}
}
