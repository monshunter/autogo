package agent

import (
	"fmt"
	"sort"
	"strings"
)

const (
	Default             = "codex"
	AgentDirToken       = "{{AGENT_DIR}}"
	InstructionsToken   = "{{INSTRUCTIONS_FILE}}"
	HarnessVersionToken = "{{HARNESS_VERSION}}"
)

// Adapter contains only filesystem conventions owned by an Agent host.
// Harness resources and installer behavior remain shared.
type Adapter struct {
	Name             string
	AgentDir         string
	InstructionsFile string
}

var adapters = map[string]Adapter{
	"codex": {
		Name:             "codex",
		AgentDir:         ".agents",
		InstructionsFile: "AGENTS.md",
	},
	"claude-code": {
		Name:             "claude-code",
		AgentDir:         ".claude",
		InstructionsFile: "CLAUDE.md",
	},
}

func Resolve(name string) (Adapter, error) {
	adapter, ok := adapters[strings.ToLower(strings.TrimSpace(name))]
	if !ok {
		return Adapter{}, fmt.Errorf("unsupported agent %q (supported: %s)", name, strings.Join(Names(), ", "))
	}
	return adapter, nil
}

func Names() []string {
	names := make([]string, 0, len(adapters))
	for name := range adapters {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func (a Adapter) Render(value, harnessVersion string) string {
	replacer := strings.NewReplacer(
		AgentDirToken, a.AgentDir,
		InstructionsToken, a.InstructionsFile,
		HarnessVersionToken, harnessVersion,
	)
	return replacer.Replace(value)
}
