package install

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"autogo/internal/agent"
	"autogo/internal/resources"
	"autogo/internal/safefs"
)

type Options struct {
	Target          string
	Agent           string
	AutogoVersion   string
	ResourceRoot    string
	Locale          string
	DryRun          bool
	Force           bool
	NoMigrateLegacy bool
}

type Report struct {
	Target          string
	Agent           string
	Locale          string
	DryRun          bool
	TargetMissing   bool
	Created         []string
	Updated         []string
	Unchanged       []string
	LocalModified   []string
	Conflicts       []string
	Backups         []string
	RemovedLegacy   []string
	RemovedObsolete []string
	PreservedLegacy []string
	PreservedShared []string
}

func (r Report) Partial() bool {
	return len(r.LocalModified) > 0 || len(r.Conflicts) > 0
}

func hashBytes(data []byte) string {
	return fmt.Sprintf("%x", sha256.Sum256(data))
}

func hashFile(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return hashBytes(data), nil
}

type renderedFile struct {
	relative string
	data     []byte
	mode     fs.FileMode
}

type renderedBlock struct {
	relative string
	name     string
	body     string
	hash     string
}

func renderCatalog(adapter agent.Adapter, catalog resources.Catalog) ([]renderedFile, []renderedBlock, error) {
	assets := catalog.Files()
	files := make([]renderedFile, 0, len(assets))
	seen := make(map[string]struct{})
	for _, asset := range assets {
		assetPath := adapter.Render(asset.Path)
		relative := filepath.ToSlash(filepath.Join(adapter.AgentDir, filepath.FromSlash(assetPath)))
		content := adapter.Render(asset.Content)
		if strings.Contains(content, agent.AgentDirToken) || strings.Contains(content, agent.InstructionsToken) {
			return nil, nil, fmt.Errorf("resource %s contains unresolved render token", asset.ID)
		}
		if err := safefs.ValidateRelative(relative); err != nil {
			return nil, nil, fmt.Errorf("resource %s: %w", asset.ID, err)
		}
		if _, exists := seen[relative]; exists {
			return nil, nil, fmt.Errorf("duplicate rendered resource path: %s", relative)
		}
		seen[relative] = struct{}{}
		files = append(files, renderedFile{relative: relative, data: []byte(content), mode: asset.Mode})
	}

	resourceBlocks := catalog.Blocks()
	blocks := make([]renderedBlock, 0, len(resourceBlocks))
	for _, block := range resourceBlocks {
		relative := filepath.ToSlash(filepath.FromSlash(adapter.Render(block.Path)))
		body := adapter.Render(block.Content)
		if err := safefs.ValidateRelative(relative); err != nil {
			return nil, nil, fmt.Errorf("block %s: %w", block.ID, err)
		}
		key := relative + "#" + block.Name
		if _, exists := seen[key]; exists {
			return nil, nil, fmt.Errorf("duplicate rendered block: %s", key)
		}
		seen[key] = struct{}{}
		blocks = append(blocks, renderedBlock{relative: relative, name: block.Name, body: body, hash: hashBytes([]byte(strings.TrimSpace(body)))})
	}
	return files, blocks, nil
}

func renderProjectSeeds(catalog resources.Catalog) ([]renderedFile, error) {
	seeds := catalog.Seeds()
	files := make([]renderedFile, 0, len(seeds))
	seen := make(map[string]struct{}, len(seeds))
	for _, seed := range seeds {
		if strings.Contains(seed.Path, agent.AgentDirToken) || strings.Contains(seed.Path, agent.InstructionsToken) ||
			strings.Contains(seed.Content, agent.AgentDirToken) || strings.Contains(seed.Content, agent.InstructionsToken) {
			return nil, fmt.Errorf("project seed %s must be agent-neutral", seed.ID)
		}
		relative := filepath.ToSlash(filepath.FromSlash(seed.Path))
		if err := safefs.ValidateRelative(relative); err != nil {
			return nil, fmt.Errorf("project seed %s: %w", seed.ID, err)
		}
		if !strings.HasPrefix(relative, "docs/") {
			return nil, fmt.Errorf("project seed %s must be below docs/: %s", seed.ID, relative)
		}
		if _, exists := seen[relative]; exists {
			return nil, fmt.Errorf("duplicate rendered project seed path: %s", relative)
		}
		seen[relative] = struct{}{}
		files = append(files, renderedFile{relative: relative, data: []byte(seed.Content), mode: seed.Mode})
	}
	return files, nil
}

func Install(options Options) (report Report, returnedError error) {
	adapter, err := agent.Resolve(options.Agent)
	if err != nil {
		return report, err
	}
	if options.AutogoVersion == "" {
		return report, errors.New("autogo version is required")
	}
	resourceRoot, err := resources.ResolveRoot(options.ResourceRoot)
	if err != nil {
		return report, err
	}
	catalog, err := resources.Load(resourceRoot, options.Locale)
	if err != nil {
		return report, err
	}
	files, blocks, err := renderCatalog(adapter, catalog)
	if err != nil {
		return report, err
	}
	seeds, err := renderProjectSeeds(catalog)
	if err != nil {
		return report, err
	}
	if options.Target == "" {
		options.Target = "."
	}
	report.Agent = adapter.Name
	report.Locale = catalog.Locale
	report.DryRun = options.DryRun

	root, err := safefs.CanonicalRoot(options.Target, !options.DryRun)
	if err != nil {
		return report, err
	}
	report.Target = root
	if options.DryRun {
		if _, err := os.Stat(root); errors.Is(err, fs.ErrNotExist) {
			report.TargetMissing = true
		} else if err != nil {
			return report, err
		}
	}

	for _, file := range files {
		if _, err := safefs.Resolve(root, file.relative); err != nil {
			return report, err
		}
	}
	for _, block := range blocks {
		if _, err := safefs.Resolve(root, block.relative); err != nil {
			return report, err
		}
	}
	for _, seed := range seeds {
		if _, err := safefs.Resolve(root, seed.relative); err != nil {
			return report, err
		}
	}
	if _, err := safefs.Resolve(root, manifestRelative(adapter.Name)); err != nil {
		return report, err
	}

	previous, hasPrevious, err := loadManifest(root, adapter.Name, catalog)
	if err != nil {
		return report, err
	}
	if err := validateProjectLocale(root, adapter.Name, catalog); err != nil {
		return report, err
	}
	var legacyProjection legacyProjectionManifest
	var legacyProjectionPrevious manifest
	hasLegacyProjection := false
	if !options.NoMigrateLegacy {
		legacyProjection, hasLegacyProjection, err = loadLegacyProjectionManifest(root, catalog)
		if err != nil {
			return report, err
		}
		if hasLegacyProjection {
			legacyProjectionPrevious = previousFromLegacyProjection(legacyProjection, adapter, options.AutogoVersion, catalog)
		}
	}
	if !hasPrevious {
		if hasLegacyProjection {
			previous = legacyProjectionPrevious
		} else {
			previous = newManifest(adapter.Name, options.AutogoVersion, catalog)
		}
	} else if hasLegacyProjection {
		// A prior --no-migrate-legacy run may already have written the new
		// manifest while deliberately leaving the old shared resources untouched. Keep
		// those independently verified hashes available on the next normal run,
		// and merge retired entries so they can be backed up and removed.
		for relative, hash := range legacyProjectionPrevious.ManagedFiles {
			if _, exists := previous.ManagedFiles[relative]; !exists {
				previous.ManagedFiles[relative] = hash
			}
		}
		for relative, entry := range legacyProjectionPrevious.ManagedBlocks {
			if _, exists := previous.ManagedBlocks[relative]; !exists {
				previous.ManagedBlocks[relative] = entry
			}
		}
	}
	next := newManifest(adapter.Name, options.AutogoVersion, catalog)
	stamp := time.Now().UTC().Format("20060102-150405.000000000")
	tx := newTransaction(root)
	defer func() {
		if returnedError == nil || options.DryRun {
			return
		}
		if rollbackError := tx.rollback(); rollbackError != nil {
			returnedError = errors.Join(returnedError, fmt.Errorf("rollback failed: %w", rollbackError))
		}
	}()

	legacyHashes := map[string]string{}
	legacyWholeFiles := map[string]bool{}
	if !options.NoMigrateLegacy {
		legacyHashes, legacyWholeFiles, err = migrateLegacy(root, adapter, stamp, options.DryRun, tx, &report)
		if err != nil {
			return report, err
		}
		if hasLegacyProjection {
			if err := migrateLegacyProjectionClaudeBridge(root, legacyProjection, adapter, stamp, options.DryRun, tx, &report); err != nil {
				return report, err
			}
		}
	}

	for _, seed := range seeds {
		path, err := safefs.Resolve(root, seed.relative)
		if err != nil {
			return report, err
		}
		info, err := os.Lstat(path)
		if errors.Is(err, fs.ErrNotExist) {
			if !options.DryRun {
				if err := tx.write(seed.relative, seed.data, seed.mode); err != nil {
					return report, err
				}
			}
			report.Created = append(report.Created, seed.relative)
			continue
		}
		if err != nil {
			return report, err
		}
		if !info.Mode().IsRegular() {
			return report, fmt.Errorf("project seed path is not a regular file: %s", seed.relative)
		}
		report.Unchanged = append(report.Unchanged, seed.relative)
	}

	currentPaths := make(map[string]struct{}, len(files))
	for _, file := range files {
		currentPaths[file.relative] = struct{}{}
		next.ManagedFiles[file.relative] = hashBytes(file.data)
		path, err := safefs.Resolve(root, file.relative)
		if err != nil {
			return report, err
		}
		info, err := os.Lstat(path)
		if errors.Is(err, fs.ErrNotExist) {
			if !options.DryRun {
				if err := tx.write(file.relative, file.data, file.mode); err != nil {
					return report, err
				}
			}
			report.Created = append(report.Created, file.relative)
			continue
		}
		if err != nil {
			return report, err
		}
		if !info.Mode().IsRegular() {
			return report, fmt.Errorf("managed path is not a regular file: %s", file.relative)
		}
		currentHash, err := hashFile(path)
		if err != nil {
			return report, err
		}
		candidateHash := next.ManagedFiles[file.relative]
		if currentHash == candidateHash {
			report.Unchanged = append(report.Unchanged, file.relative)
			continue
		}
		previousHash := previous.ManagedFiles[file.relative]
		legacyHash := legacyHashes[file.relative]
		legacyProjectionHash := legacyProjectionPrevious.ManagedFiles[file.relative]
		ownedByPrevious := previousHash != "" && currentHash == previousHash
		ownedByLegacy := legacyHash != "" && currentHash == legacyHash
		ownedByLegacyProjection := legacyProjectionHash != "" && currentHash == legacyProjectionHash
		if options.Force || ownedByPrevious || ownedByLegacy || ownedByLegacyProjection {
			if err := backupFile(root, file.relative, adapter.Name, stamp, options.DryRun, tx, &report); err != nil {
				return report, err
			}
			if !options.DryRun {
				if err := tx.write(file.relative, file.data, file.mode); err != nil {
					return report, err
				}
			}
			report.Updated = append(report.Updated, file.relative)
			continue
		}
		report.LocalModified = append(report.LocalModified, file.relative)
		if previousHash == "" || candidateHash != previousHash {
			if err := writeConflict(root, file.relative, file.data, adapter.Name, stamp, options.DryRun, tx, &report); err != nil {
				return report, err
			}
		}
	}

	// Remove files that this agent's previous autogo manifest owned but the
	// current catalog no longer contains.
	stale := make([]string, 0)
	for relative := range previous.ManagedFiles {
		if _, exists := currentPaths[relative]; !exists {
			stale = append(stale, relative)
		}
	}
	sort.Slice(stale, func(i, j int) bool { return strings.Count(stale[i], "/") > strings.Count(stale[j], "/") })
	for _, relative := range stale {
		path, err := safefs.Resolve(root, relative)
		if err != nil {
			return report, err
		}
		currentHash, err := hashFile(path)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return report, err
		}
		if currentHash != previous.ManagedFiles[relative] {
			report.LocalModified = append(report.LocalModified, relative)
			continue
		}
		if err := backupFile(root, relative, adapter.Name, stamp, options.DryRun, tx, &report); err != nil {
			return report, err
		}
		if !options.DryRun {
			if err := tx.remove(relative); err != nil {
				return report, err
			}
		}
		report.RemovedObsolete = append(report.RemovedObsolete, relative)
	}

	currentBlockNames := make(map[string]string, len(blocks))
	for _, block := range blocks {
		currentBlockNames[block.relative] = block.name
		path, err := safefs.Resolve(root, block.relative)
		if err != nil {
			return report, err
		}
		pathExisted := true
		info, err := os.Lstat(path)
		if errors.Is(err, fs.ErrNotExist) {
			pathExisted = false
		} else if err != nil {
			return report, err
		} else if !info.Mode().IsRegular() {
			return report, fmt.Errorf("managed block target is not a regular file: %s", block.relative)
		}
		existingBytes := []byte(nil)
		if pathExisted {
			existingBytes, err = os.ReadFile(path)
			if err != nil {
				return report, err
			}
		}
		previousEntry := previous.ManagedBlocks[block.relative]
		if previousEntry.Name != block.name {
			previousEntry = blockRecord{}
		}
		existing := string(existingBytes)
		current, found, err := extractBlock(existing, block.name, markerPrefix)
		if err != nil {
			return report, fmt.Errorf("%s: %w", block.relative, err)
		}
		next.ManagedBlocks[block.relative] = blockRecord{Name: block.name, Hash: block.hash}
		legacyBlock, legacyFound, err := extractBlock(existing, block.name, legacyMarkerPrefix)
		if err != nil {
			return report, fmt.Errorf("%s: %w", block.relative, err)
		}
		legacyOwnedWholeFile := legacyWholeFiles[block.relative] && !found && !legacyFound
		if legacyOwnedWholeFile {
			existing = ""
		}
		var currentBody string
		if found {
			currentBody = current.Body
		} else if legacyFound {
			currentBody = legacyBlock.Body
		}
		currentHash := ""
		if found || legacyFound {
			currentHash = hashBytes([]byte(strings.TrimSpace(currentBody)))
		}
		if found && currentHash == block.hash {
			report.Unchanged = append(report.Unchanged, block.relative+"#"+block.name)
			continue
		}
		legacyProjectionEntry := legacyProjectionPrevious.ManagedBlocks[block.relative]
		ownedByLegacyProjection := legacyProjectionEntry.Name == block.name && legacyProjectionEntry.Hash != "" && currentHash == legacyProjectionEntry.Hash
		canReplace := options.Force || legacyFound || legacyOwnedWholeFile || (previousEntry.Hash != "" && currentHash == previousEntry.Hash) || ownedByLegacyProjection
		if (found || legacyFound) && !canReplace {
			report.LocalModified = append(report.LocalModified, block.relative+"#"+block.name)
			if previousEntry.Hash == "" || previousEntry.Hash != block.hash {
				if err := writeConflict(root, block.relative+"."+block.name+".md", []byte(block.body), adapter.Name, stamp, options.DryRun, tx, &report); err != nil {
					return report, err
				}
			}
			continue
		}
		merged, err := replaceOrInsertBlock(existing, block.name, block.body)
		if err != nil {
			return report, fmt.Errorf("%s: %w", block.relative, err)
		}
		if pathExisted {
			if err := backupFile(root, block.relative, adapter.Name, stamp, options.DryRun, tx, &report); err != nil {
				return report, err
			}
		}
		if !options.DryRun {
			mode := fs.FileMode(0o644)
			if info, err := os.Stat(path); err == nil {
				mode = info.Mode().Perm()
			}
			if err := tx.write(block.relative, []byte(merged), mode); err != nil {
				return report, err
			}
		}
		if pathExisted {
			report.Updated = append(report.Updated, block.relative+"#"+block.name)
		} else {
			report.Created = append(report.Created, block.relative+"#"+block.name)
		}
	}

	// Retire blocks that an older manifest owned but the current catalog no
	// longer defines. Tombstones in manifest.go keep these entries loadable for
	// one compatibility window instead of orphaning their markers.
	staleBlocks := make([]string, 0)
	for relative, entry := range previous.ManagedBlocks {
		if currentBlockNames[relative] != entry.Name {
			staleBlocks = append(staleBlocks, relative)
		}
	}
	sort.Strings(staleBlocks)
	for _, relative := range staleBlocks {
		entry := previous.ManagedBlocks[relative]
		path, err := safefs.Resolve(root, relative)
		if err != nil {
			return report, err
		}
		data, err := os.ReadFile(path)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return report, err
		}
		updated, body, found, err := removeBlock(string(data), entry.Name)
		if err != nil {
			return report, fmt.Errorf("%s: %w", relative, err)
		}
		if !found {
			continue
		}
		if hashBytes([]byte(strings.TrimSpace(body))) != entry.Hash {
			report.LocalModified = append(report.LocalModified, relative+"#"+entry.Name)
			continue
		}
		shared, err := blockUsedByAnotherAgent(root, adapter.Name, relative, entry, catalog)
		if err != nil {
			return report, err
		}
		if shared {
			report.PreservedShared = append(report.PreservedShared, relative+"#"+entry.Name)
			continue
		}
		if err := backupFile(root, relative, adapter.Name, stamp, options.DryRun, tx, &report); err != nil {
			return report, err
		}
		if !options.DryRun {
			mode := fs.FileMode(0o644)
			if info, err := os.Stat(path); err == nil {
				mode = info.Mode().Perm()
			}
			if err := tx.write(relative, []byte(updated), mode); err != nil {
				return report, err
			}
		}
		report.RemovedObsolete = append(report.RemovedObsolete, relative+"#"+entry.Name)
	}

	if !options.DryRun {
		data, err := encodeManifest(next)
		if err != nil {
			return report, err
		}
		if err := tx.write(manifestRelative(adapter.Name), data, 0o644); err != nil {
			return report, err
		}
	}
	if hasLegacyProjection && !options.NoMigrateLegacy {
		if err := removeLegacyProjectionManifestIfFullyMigrated(root, legacyProjection, adapter, catalog, stamp, options.DryRun, tx, &report); err != nil {
			return report, err
		}
	}
	return report, nil
}

func validateProjectLocale(root, currentAgent string, catalog resources.Catalog) error {
	for _, agentName := range agent.Names() {
		if agentName == currentAgent {
			continue
		}
		other, found, err := loadManifest(root, agentName, catalog)
		if err != nil {
			return err
		}
		if found && other.Locale != catalog.Locale {
			return fmt.Errorf("project Harness language is %s in %s; cannot install %s for %s without a project-wide language switch", other.Locale, manifestRelative(agentName), catalog.Locale, currentAgent)
		}
	}
	return nil
}

func blockUsedByAnotherAgent(root, currentAgent, relative string, entry blockRecord, catalog resources.Catalog) (bool, error) {
	for _, agentName := range agent.Names() {
		if agentName == currentAgent {
			continue
		}
		other, found, err := loadManifest(root, agentName, catalog)
		if err != nil {
			return false, err
		}
		if !found {
			continue
		}
		otherEntry, ok := other.ManagedBlocks[relative]
		if ok && otherEntry.Name == entry.Name {
			return true, nil
		}
	}
	return false, nil
}

func backupFile(root, sourceRelative, agentName, stamp string, dryRun bool, tx *transaction, report *Report) error {
	source, err := safefs.Resolve(root, sourceRelative)
	if err != nil {
		return err
	}
	data, err := os.ReadFile(source)
	if err != nil {
		return err
	}
	info, err := os.Stat(source)
	if err != nil {
		return err
	}
	backupRelative := filepath.ToSlash(filepath.Join(".autogo", "backups", stamp, agentName, filepath.FromSlash(sourceRelative)))
	for _, existing := range report.Backups {
		if existing == backupRelative {
			// The same source can be transformed twice in one migration. Keep the
			// first snapshot, which is the true pre-migration content.
			return nil
		}
	}
	report.Backups = append(report.Backups, backupRelative)
	if dryRun {
		return nil
	}
	return tx.write(backupRelative, data, info.Mode().Perm())
}

func writeConflict(root, sourceRelative string, data []byte, agentName, stamp string, dryRun bool, tx *transaction, report *Report) error {
	conflictRelative := filepath.ToSlash(filepath.Join(".autogo", "conflicts", stamp, agentName, filepath.FromSlash(sourceRelative+".proposed")))
	if err := safefs.ValidateRelative(conflictRelative); err != nil {
		return err
	}
	report.Conflicts = append(report.Conflicts, conflictRelative)
	if dryRun {
		return nil
	}
	return tx.write(conflictRelative, data, 0o644)
}
