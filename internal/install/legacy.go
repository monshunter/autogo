package install

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"autogo/internal/agent"
	"autogo/internal/safefs"
)

type legacyManifest struct {
	Files map[string]string `json:"files"`
}

func migrateLegacy(root string, adapter agent.Adapter, stamp string, dryRun bool, tx *transaction, report *Report) (map[string]string, map[string]bool, error) {
	hashes := make(map[string]string)
	wholeFiles := make(map[string]bool)
	manifestRelative := ".harness/manifest.json"
	manifestPath, err := safefs.Resolve(root, manifestRelative)
	if err != nil {
		return nil, nil, err
	}
	data, readError := os.ReadFile(manifestPath)
	manifestExists := readError == nil
	if readError != nil && !errors.Is(readError, fs.ErrNotExist) {
		return nil, nil, readError
	}
	var legacy legacyManifest
	recognized := false
	if manifestExists && json.Unmarshal(data, &legacy) == nil {
		recognized = isLegacyManifest(legacy)
	}
	if manifestExists && !recognized {
		report.PreservedLegacy = append(report.PreservedLegacy, ".harness/manifest.json (unrecognized project-owned manifest)")
	}
	if recognized {
		for relative, expected := range legacy.Files {
			if err := safefs.ValidateRelative(relative); err != nil {
				return nil, nil, err
			}
			hashes[relative] = expected
		}
		for _, relative := range []string{"docs/README.md"} {
			expected := hashes[relative]
			if expected == "" {
				continue
			}
			path, err := safefs.Resolve(root, relative)
			if err != nil {
				return nil, nil, err
			}
			current, err := hashFile(path)
			if err == nil && current == expected {
				wholeFiles[relative] = true
			}
		}
		indexRelative := filepath.ToSlash(filepath.Join(adapter.AgentDir, "INDEX.md"))
		if hashes[indexRelative] == "" {
			indexPath, err := safefs.Resolve(root, indexRelative)
			if err != nil {
				return nil, nil, err
			}
			if indexData, err := os.ReadFile(indexPath); err == nil && strings.Contains(string(indexData), "<!-- HARNESS:BEGIN SKILL-INDEX -->") {
				hashes[indexRelative] = hashBytes(indexData)
			}
		}
	}

	candidates := make(map[string]string)
	if recognized {
		for relative, expected := range hashes {
			switch {
			case relative == "harness", relative == "harness.cmd":
				candidates[relative] = expected
			case strings.HasPrefix(relative, ".harness/runtime/"):
				candidates[relative] = expected
			case relative == ".harness/config.yaml":
				candidates[relative] = expected
			case adapter.Name == "codex" && strings.HasPrefix(relative, ".agents/schemas/"):
				candidates[relative] = expected
			case adapter.Name == "codex" && strings.HasPrefix(relative, ".agents/workflows/") && (strings.HasSuffix(relative, ".yaml") || strings.HasSuffix(relative, "/README.md")):
				candidates[relative] = expected
			case isRetiredManagedFile(adapter.Name, relative):
				candidates[relative] = expected
			}
		}
	}

	// Signature fallbacks are limited to the obsolete launcher/runtime layout.
	for relative, signature := range map[string]string{
		"harness":                         ".harness/runtime/harness_cli.py",
		"harness.cmd":                     ".harness\\runtime\\harness_cli.py",
		".harness/runtime/harness_cli.py": "Agent Harness v0.1.0 command-line runtime",
	} {
		path, err := safefs.Resolve(root, relative)
		if err != nil {
			return nil, nil, err
		}
		content, err := os.ReadFile(path)
		if err == nil && strings.Contains(string(content), signature) {
			candidates[relative] = hashBytes(content)
		}
	}

	ordered := make([]string, 0, len(candidates))
	for relative := range candidates {
		ordered = append(ordered, relative)
	}
	sort.Slice(ordered, func(i, j int) bool { return strings.Count(ordered[i], "/") > strings.Count(ordered[j], "/") })
	for _, relative := range ordered {
		path, err := safefs.Resolve(root, relative)
		if err != nil {
			return nil, nil, err
		}
		current, err := hashFile(path)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, nil, err
		}
		if candidates[relative] == "" || current != candidates[relative] {
			report.PreservedLegacy = append(report.PreservedLegacy, relative)
			continue
		}
		if err := backupFile(root, relative, adapter.Name, stamp, dryRun, tx, report); err != nil {
			return nil, nil, err
		}
		if !dryRun {
			if err := tx.remove(relative); err != nil {
				return nil, nil, err
			}
		}
		report.RemovedLegacy = append(report.RemovedLegacy, relative)
	}

	if recognized && adapter.Name == "codex" {
		if err := backupFile(root, manifestRelative, adapter.Name, stamp, dryRun, tx, report); err != nil {
			return nil, nil, err
		}
		if !dryRun {
			if err := tx.remove(manifestRelative); err != nil {
				return nil, nil, err
			}
		}
		report.RemovedLegacy = append(report.RemovedLegacy, manifestRelative)
	} else if recognized {
		report.PreservedLegacy = append(report.PreservedLegacy, manifestRelative+" (pending codex migration)")
	}
	return hashes, wholeFiles, nil
}

func isLegacyManifest(value legacyManifest) bool {
	for relative := range value.Files {
		if isRetiredManagedFile("codex", relative) || isRetiredManagedFile("claude-code", relative) {
			return true
		}
	}
	for _, known := range []string{
		"harness",
		"harness.cmd",
		".harness/runtime/harness_cli.py",
		".harness/config.yaml",
		".agents/schemas/workgraph.schema.json",
	} {
		if _, exists := value.Files[known]; exists {
			return true
		}
	}
	return false
}
