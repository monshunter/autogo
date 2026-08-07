package install

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"autogo/internal/agent"
	"autogo/internal/resources"
	"autogo/internal/safefs"
)

const legacyProjectionManifestRelative = ".agents/HARNESS-MANIFEST.json"

type legacyProjectionManifest struct {
	SchemaVersion     int                    `json:"schema_version"`
	DistributionModel string                 `json:"distribution_model"`
	ManagedFiles      map[string]string      `json:"managed_files"`
	ManagedBlocks     map[string]blockRecord `json:"managed_blocks"`
}

func loadLegacyProjectionManifest(root string, catalog resources.Catalog) (legacyProjectionManifest, bool, error) {
	path, err := safefs.Resolve(root, legacyProjectionManifestRelative)
	if err != nil {
		return legacyProjectionManifest{}, false, err
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return legacyProjectionManifest{}, false, nil
	}
	if err != nil {
		return legacyProjectionManifest{}, false, err
	}
	var value legacyProjectionManifest
	if err := json.Unmarshal(data, &value); err != nil {
		// A damaged or foreign file in the old location is never claimed.
		return legacyProjectionManifest{}, false, nil
	}
	if value.SchemaVersion != 2 || value.DistributionModel != "installer-only-native-agent-first" {
		return legacyProjectionManifest{}, false, nil
	}
	allowedFiles, allowedBlocks, err := legacyProjectionAllowlist(catalog)
	if err != nil {
		return legacyProjectionManifest{}, false, err
	}
	for relative, hash := range value.ManagedFiles {
		if err := safefs.ValidateRelative(relative); err != nil {
			return legacyProjectionManifest{}, false, fmt.Errorf("unsafe legacy managed file: %w", err)
		}
		if _, ok := allowedFiles[relative]; !ok {
			return legacyProjectionManifest{}, false, fmt.Errorf("unrecognized legacy managed file: %s", relative)
		}
		if !validSHA256(hash) {
			return legacyProjectionManifest{}, false, fmt.Errorf("invalid legacy managed file hash: %s", relative)
		}
	}
	for relative, entry := range value.ManagedBlocks {
		if err := safefs.ValidateRelative(relative); err != nil {
			return legacyProjectionManifest{}, false, fmt.Errorf("unsafe legacy managed block: %w", err)
		}
		if allowedName, ok := allowedBlocks[relative]; !ok || entry.Name != allowedName {
			return legacyProjectionManifest{}, false, fmt.Errorf("unrecognized legacy managed block: %s#%s", relative, entry.Name)
		}
		if !validSHA256(entry.Hash) {
			return legacyProjectionManifest{}, false, fmt.Errorf("invalid legacy managed block hash: %s", relative)
		}
	}
	return value, true, nil
}

func legacyProjectionAllowlist(catalog resources.Catalog) (map[string]struct{}, map[string]string, error) {
	allowedFiles := make(map[string]struct{})
	codex, err := agent.Resolve("codex")
	if err != nil {
		return nil, nil, err
	}
	codexFiles, _, err := renderCatalog(codex, catalog)
	if err != nil {
		return nil, nil, err
	}
	for _, file := range codexFiles {
		if strings.HasPrefix(file.relative, ".agents/skills/") {
			continue
		}
		allowedFiles[file.relative] = struct{}{}
	}
	claude, err := agent.Resolve("claude-code")
	if err != nil {
		return nil, nil, err
	}
	if _, _, err := renderCatalog(claude, catalog); err != nil {
		return nil, nil, err
	}
	for _, relative := range legacyUnprefixedSkillPaths(".agents") {
		allowedFiles[relative] = struct{}{}
	}
	for _, relative := range legacyUnprefixedSkillPaths(".claude") {
		allowedFiles[relative] = struct{}{}
	}
	allowedFiles[".claude/skills/continue/SKILL.md"] = struct{}{}
	allowedFiles[".claude/skills/evo/SKILL.md"] = struct{}{}

	return allowedFiles, map[string]string{
		"AGENTS.md":      "ROOT-CONTRACT",
		"docs/AGENTS.md": "DOCS-CONTRACT",
		"docs/README.md": "DOCS-README",
		"CLAUDE.md":      "CLAUDE-BRIDGE",
	}, nil
}

func previousFromLegacyProjection(value legacyProjectionManifest, adapter agent.Adapter, autogoVersion string, catalog resources.Catalog) manifest {
	previous := newManifest(adapter.Name, autogoVersion, catalog)
	prefix := adapter.AgentDir + "/"
	for relative, hash := range value.ManagedFiles {
		if strings.HasPrefix(relative, prefix) {
			previous.ManagedFiles[relative] = hash
		}
	}
	for relative, entry := range value.ManagedBlocks {
		if relative == "docs/README.md" || (entry.Name == "ROOT-CONTRACT" && relative == adapter.InstructionsFile) || (entry.Name == "DOCS-CONTRACT" && relative == filepath.ToSlash(filepath.Join("docs", adapter.InstructionsFile))) {
			previous.ManagedBlocks[relative] = entry
		}
	}
	return previous
}

func migrateLegacyProjectionClaudeBridge(root string, value legacyProjectionManifest, adapter agent.Adapter, stamp string, dryRun bool, tx *transaction, report *Report) error {
	if adapter.Name != "claude-code" {
		return nil
	}
	entry, ok := value.ManagedBlocks["CLAUDE.md"]
	if !ok || entry.Name != "CLAUDE-BRIDGE" {
		return nil
	}
	path, err := safefs.Resolve(root, "CLAUDE.md")
	if err != nil {
		return err
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	updated, body, found, err := removeBlock(string(data), entry.Name)
	if err != nil || !found {
		return err
	}
	if hashBytes([]byte(strings.TrimSpace(body))) != entry.Hash {
		report.LocalModified = append(report.LocalModified, "CLAUDE.md#CLAUDE-BRIDGE")
		return nil
	}
	if err := backupFile(root, "CLAUDE.md", adapter.Name, stamp, dryRun, tx, report); err != nil {
		return err
	}
	if !dryRun {
		// The legacy manifest did not record whether it created CLAUDE.md or inserted a
		// bridge into a project-owned empty file. Preserve the inode
		// conservatively; the new per-agent manifest records provenance.
		mode := fs.FileMode(0o644)
		if info, err := os.Stat(path); err == nil {
			mode = info.Mode().Perm()
		}
		if err := tx.write("CLAUDE.md", []byte(updated), mode); err != nil {
			return err
		}
	}
	report.RemovedObsolete = append(report.RemovedObsolete, "CLAUDE.md#CLAUDE-BRIDGE")
	return nil
}

func removeLegacyProjectionManifestIfFullyMigrated(root string, value legacyProjectionManifest, adapter agent.Adapter, catalog resources.Catalog, stamp string, dryRun bool, tx *transaction, report *Report) error {
	pending, err := legacyProjectionMigrationPending(root, value, catalog)
	if err != nil {
		return err
	}
	if pending {
		return nil
	}
	path, err := safefs.Resolve(root, legacyProjectionManifestRelative)
	if err != nil {
		return err
	}
	if _, err := os.Stat(path); errors.Is(err, fs.ErrNotExist) {
		return nil
	} else if err != nil {
		return err
	}
	if err := backupFile(root, legacyProjectionManifestRelative, adapter.Name, stamp, dryRun, tx, report); err != nil {
		return err
	}
	if !dryRun {
		if err := tx.remove(legacyProjectionManifestRelative); err != nil {
			return err
		}
	}
	report.RemovedObsolete = append(report.RemovedObsolete, legacyProjectionManifestRelative)
	return nil
}

func legacyProjectionMigrationPending(root string, value legacyProjectionManifest, catalog resources.Catalog) (bool, error) {
	currentFiles := make(map[string]string)
	currentBlocks := make(map[string]string)
	for _, agentName := range agent.Names() {
		adapter, err := agent.Resolve(agentName)
		if err != nil {
			return false, err
		}
		files, blocks, err := renderCatalog(adapter, catalog)
		if err != nil {
			return false, err
		}
		for _, file := range files {
			currentFiles[file.relative] = hashBytes(file.data)
		}
		for _, block := range blocks {
			currentBlocks[block.relative+"#"+block.name] = block.hash
		}
	}

	for relative, legacyHash := range value.ManagedFiles {
		path, err := safefs.Resolve(root, relative)
		if err != nil {
			return false, err
		}
		currentHash, err := hashFile(path)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return false, err
		}
		if candidateHash, ok := currentFiles[relative]; ok && currentHash == candidateHash {
			continue
		}
		if currentHash == legacyHash {
			return true, nil
		}
	}

	for relative, entry := range value.ManagedBlocks {
		path, err := safefs.Resolve(root, relative)
		if err != nil {
			return false, err
		}
		data, err := os.ReadFile(path)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return false, err
		}
		match, found, err := extractBlock(string(data), entry.Name, markerPrefix)
		if err != nil {
			return false, err
		}
		if !found {
			match, found, err = extractBlock(string(data), entry.Name, legacyMarkerPrefix)
			if err != nil {
				return false, err
			}
		}
		if !found {
			continue
		}
		currentHash := hashBytes([]byte(strings.TrimSpace(match.Body)))
		if candidateHash, ok := currentBlocks[relative+"#"+entry.Name]; ok && currentHash == candidateHash {
			continue
		}
		if currentHash == entry.Hash {
			return true, nil
		}
	}
	return false, nil
}
