package install

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"autogo/internal/agent"
	"autogo/internal/resources"
	"autogo/internal/safefs"
)

const (
	manifestOwner        = "autogo"
	manifestSchema       = 2
	legacyManifestSchema = 1
)

// Retired paths are explicit tombstones. Keep an entry here for at least one
// release after removing or renaming a managed resource so an older manifest
// can be validated and the stale file can be backed up and retired safely.
var legacyUnprefixedSkillNames = []string{
	"bug-report",
	"change-close",
	"change-implement",
	"change-intake",
	"change-review",
	"deploy",
	"design-review",
	"e2e-run",
	"env-manage",
	"harness-evolve",
	"harness-init",
	"investigate",
	"plan-review",
	"plan-write",
	"session-review",
	"solution-design",
	"spec-review",
	"spec-write",
	"tdd",
	"work-continue",
}

var retiredManagedFiles = map[string][]string{
	"codex":       append(legacyUnprefixedSkillPaths(".agents"), ".agents/workflows/SKILL-GRAPH.md"),
	"claude-code": append(legacyUnprefixedSkillPaths(".claude"), ".claude/skills/continue/SKILL.md", ".claude/skills/evo/SKILL.md", ".claude/workflows/SKILL-GRAPH.md"),
}

func legacyUnprefixedSkillPaths(agentDir string) []string {
	paths := make([]string, 0, len(legacyUnprefixedSkillNames))
	for _, name := range legacyUnprefixedSkillNames {
		paths = append(paths, filepath.ToSlash(filepath.Join(agentDir, "skills", name, "SKILL.md")))
	}
	return paths
}

func isRetiredManagedFile(agentName, relative string) bool {
	for _, candidate := range retiredManagedFiles[agentName] {
		if candidate == relative {
			return true
		}
	}
	return false
}

var retiredManagedBlocks = map[string]map[string][]string{
	"claude-code": {
		"CLAUDE.md": {"CLAUDE-BRIDGE"},
	},
}

type blockRecord struct {
	Name string `json:"name"`
	Hash string `json:"hash"`
}

type manifest struct {
	Owner          string                 `json:"owner"`
	SchemaVersion  int                    `json:"schema_version"`
	AutogoVersion  string                 `json:"autogo_version"`
	HarnessPack    string                 `json:"harness_pack"`
	HarnessVersion string                 `json:"harness_version"`
	Locale         string                 `json:"locale"`
	CatalogDigest  string                 `json:"catalog_digest"`
	Agent          string                 `json:"agent"`
	InstalledAt    string                 `json:"installed_at"`
	ManagedFiles   map[string]string      `json:"managed_files"`
	ManagedBlocks  map[string]blockRecord `json:"managed_blocks"`
	Notes          []string               `json:"notes"`
}

func manifestRelative(agentName string) string {
	return filepath.ToSlash(filepath.Join(".autogo", "manifests", agentName+".json"))
}

func newManifest(agentName, autogoVersion string, catalog resources.Catalog) manifest {
	return manifest{
		Owner:          manifestOwner,
		SchemaVersion:  manifestSchema,
		AutogoVersion:  autogoVersion,
		HarnessPack:    catalog.PackName,
		HarnessVersion: catalog.PackVersion,
		Locale:         catalog.Locale,
		CatalogDigest:  catalog.Digest,
		Agent:          agentName,
		InstalledAt:    time.Now().UTC().Format(time.RFC3339),
		ManagedFiles:   make(map[string]string),
		ManagedBlocks:  make(map[string]blockRecord),
		Notes: []string{
			"autogo is an installation lifecycle tool, not a project task runtime.",
			"Project artifacts and lazily created Harness state remain project-owned.",
		},
	}
}

func loadManifest(root, agentName string, catalog resources.Catalog) (manifest, bool, error) {
	relative := manifestRelative(agentName)
	path, err := safefs.Resolve(root, relative)
	if err != nil {
		return manifest{}, false, err
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return manifest{}, false, nil
	}
	if err != nil {
		return manifest{}, false, fmt.Errorf("read manifest: %w", err)
	}
	var value manifest
	if err := json.Unmarshal(data, &value); err != nil {
		return manifest{}, false, fmt.Errorf("invalid manifest %s: %w", relative, err)
	}
	if value.Owner != manifestOwner {
		return manifest{}, false, fmt.Errorf("manifest %s is owned by %q, not autogo", relative, value.Owner)
	}
	if value.SchemaVersion != legacyManifestSchema && value.SchemaVersion != manifestSchema {
		return manifest{}, false, fmt.Errorf("unsupported manifest schema %d in %s", value.SchemaVersion, relative)
	}
	if value.Agent != agentName {
		return manifest{}, false, fmt.Errorf("manifest agent %q does not match requested agent %q", value.Agent, agentName)
	}
	if value.AutogoVersion == "" {
		return manifest{}, false, fmt.Errorf("manifest %s has no autogo version", relative)
	}
	if value.SchemaVersion == legacyManifestSchema {
		value.HarnessPack = resources.PackName
		value.HarnessVersion = value.AutogoVersion
		value.Locale = resources.DefaultLocale
	} else {
		if value.HarnessPack == "" || value.HarnessVersion == "" || value.Locale == "" || !validSHA256(value.CatalogDigest) {
			return manifest{}, false, fmt.Errorf("manifest %s has incomplete Harness pack provenance", relative)
		}
		if value.HarnessPack != resources.PackName {
			return manifest{}, false, fmt.Errorf("manifest %s references unsupported Harness pack %q", relative, value.HarnessPack)
		}
		canonicalLocale, err := resources.CanonicalLocale(value.Locale)
		if err != nil || canonicalLocale != value.Locale {
			return manifest{}, false, fmt.Errorf("manifest %s has invalid locale %q", relative, value.Locale)
		}
	}
	if value.ManagedFiles == nil {
		value.ManagedFiles = make(map[string]string)
	}
	if value.ManagedBlocks == nil {
		value.ManagedBlocks = make(map[string]blockRecord)
	}
	adapter, err := agent.Resolve(agentName)
	if err != nil {
		return manifest{}, false, err
	}
	catalogFiles, catalogBlocks, err := renderCatalog(adapter, catalog)
	if err != nil {
		return manifest{}, false, fmt.Errorf("validate manifest catalog: %w", err)
	}
	allowedFiles := make(map[string]struct{}, len(catalogFiles))
	for _, file := range catalogFiles {
		allowedFiles[file.relative] = struct{}{}
	}
	for _, retired := range retiredManagedFiles[agentName] {
		allowedFiles[retired] = struct{}{}
	}
	allowedBlocks := make(map[string]map[string]struct{}, len(catalogBlocks))
	for _, block := range catalogBlocks {
		if allowedBlocks[block.relative] == nil {
			allowedBlocks[block.relative] = make(map[string]struct{})
		}
		allowedBlocks[block.relative][block.name] = struct{}{}
	}
	for relative, names := range retiredManagedBlocks[agentName] {
		if allowedBlocks[relative] == nil {
			allowedBlocks[relative] = make(map[string]struct{})
		}
		for _, name := range names {
			allowedBlocks[relative][name] = struct{}{}
		}
	}

	for relative, hash := range value.ManagedFiles {
		if err := safefs.ValidateRelative(relative); err != nil {
			return manifest{}, false, fmt.Errorf("unsafe managed file in manifest: %w", err)
		}
		if _, ok := allowedFiles[relative]; !ok {
			return manifest{}, false, fmt.Errorf("unrecognized managed file in manifest: %s", relative)
		}
		if !validSHA256(hash) {
			return manifest{}, false, fmt.Errorf("invalid managed file hash for %s", relative)
		}
	}
	for relative, entry := range value.ManagedBlocks {
		if err := safefs.ValidateRelative(relative); err != nil {
			return manifest{}, false, fmt.Errorf("unsafe managed block in manifest: %w", err)
		}
		allowedNames, ok := allowedBlocks[relative]
		if _, nameAllowed := allowedNames[entry.Name]; !ok || !nameAllowed {
			return manifest{}, false, fmt.Errorf("unrecognized managed block in manifest: %s#%s", relative, entry.Name)
		}
		if !validSHA256(entry.Hash) {
			return manifest{}, false, fmt.Errorf("invalid managed block entry for %s", relative)
		}
	}
	return value, true, nil
}

func validSHA256(value string) bool {
	if len(value) != 64 {
		return false
	}
	_, err := hex.DecodeString(value)
	return err == nil
}

func encodeManifest(value manifest) ([]byte, error) {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}
