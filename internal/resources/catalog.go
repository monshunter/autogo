package resources

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"autogo/internal/resources/model"
	"autogo/internal/safefs"
)

const (
	DefaultLocale = "zh-CN"
	PackName      = "core"
	packSchema    = 1
)

type Asset = model.Asset
type Block = model.Block

const (
	ModeFile       = model.ModeFile
	ModeExecutable = model.ModeExecutable
)

type Catalog struct {
	PackName             string
	PackVersion          string
	MinimumAutogoVersion string
	Locale               string
	Digest               string
	files                []Asset
	blocks               []Block
}

func (c Catalog) Files() []Asset {
	return append([]Asset(nil), c.files...)
}

func (c Catalog) Blocks() []Block {
	return append([]Block(nil), c.blocks...)
}

func (c Catalog) SupportsAutogo(version string) error {
	current, err := parseVersion(version)
	if err != nil {
		return fmt.Errorf("invalid autogo version %q: %w", version, err)
	}
	minimum, err := parseVersion(c.MinimumAutogoVersion)
	if err != nil {
		return fmt.Errorf("invalid minimum_autogo_version %q: %w", c.MinimumAutogoVersion, err)
	}
	for index := range current {
		if current[index] > minimum[index] {
			return nil
		}
		if current[index] < minimum[index] {
			return fmt.Errorf("Harness pack %s %s requires autogo >= %s, got %s", c.PackName, c.PackVersion, c.MinimumAutogoVersion, version)
		}
	}
	return nil
}

type packManifest struct {
	SchemaVersion    int             `json:"schema_version"`
	Name             string          `json:"name"`
	Version          string          `json:"version"`
	MinimumAutogo    string          `json:"minimum_autogo_version"`
	DefaultLocale    string          `json:"default_locale"`
	SupportedLocales []string        `json:"supported_locales"`
	Resources        []resourceEntry `json:"resources"`
}

type resourceEntry struct {
	ID      string            `json:"id"`
	Kind    string            `json:"kind"`
	Scope   string            `json:"scope"`
	Source  string            `json:"source"`
	Target  string            `json:"target"`
	Mode    string            `json:"mode,omitempty"`
	Name    string            `json:"name,omitempty"`
	Digests map[string]string `json:"digests"`
}

func Load(root, requestedLocale string) (Catalog, error) {
	canonicalRoot, err := canonicalPackRoot(root)
	if err != nil {
		return Catalog{}, err
	}
	manifestPath, err := safefs.Resolve(canonicalRoot, "pack.json")
	if err != nil {
		return Catalog{}, err
	}
	manifestData, err := os.ReadFile(manifestPath)
	if err != nil {
		return Catalog{}, fmt.Errorf("read Harness pack manifest %s: %w", manifestPath, err)
	}
	var manifest packManifest
	if err := decodeStrictJSON(manifestData, &manifest); err != nil {
		return Catalog{}, fmt.Errorf("invalid Harness pack manifest %s: %w", manifestPath, err)
	}
	if err := validateManifest(manifest); err != nil {
		return Catalog{}, fmt.Errorf("invalid Harness pack manifest %s: %w", manifestPath, err)
	}

	locale, err := resolveLocale(requestedLocale, manifest)
	if err != nil {
		return Catalog{}, err
	}
	catalog := Catalog{
		PackName:             manifest.Name,
		PackVersion:          manifest.Version,
		MinimumAutogoVersion: manifest.MinimumAutogo,
		Locale:               locale,
		Digest:               digest(manifestData),
	}
	seenIDs := make(map[string]struct{}, len(manifest.Resources))
	seenTargets := make(map[string]struct{}, len(manifest.Resources))
	for _, entry := range manifest.Resources {
		if err := validateEntry(entry, manifest.SupportedLocales, seenIDs, seenTargets); err != nil {
			return Catalog{}, fmt.Errorf("invalid resource %q: %w", entry.ID, err)
		}
		content, err := readEntry(canonicalRoot, locale, entry)
		if err != nil {
			return Catalog{}, err
		}
		switch entry.Kind {
		case "file":
			modeValue, _ := strconv.ParseUint(entry.Mode, 8, 32)
			catalog.files = append(catalog.files, Asset{ID: entry.ID, Path: entry.Target, Content: string(content), Mode: fs.FileMode(modeValue)})
		case "block":
			catalog.blocks = append(catalog.blocks, Block{ID: entry.ID, Path: entry.Target, Name: entry.Name, Content: string(content)})
		}
	}
	return catalog, nil
}

func Validate(root string) error {
	canonicalRoot, err := canonicalPackRoot(root)
	if err != nil {
		return err
	}
	manifestPath, err := safefs.Resolve(canonicalRoot, "pack.json")
	if err != nil {
		return err
	}
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		return err
	}
	var manifest packManifest
	if err := decodeStrictJSON(data, &manifest); err != nil {
		return fmt.Errorf("invalid Harness pack manifest %s: %w", manifestPath, err)
	}
	if err := validateManifest(manifest); err != nil {
		return err
	}
	expectedFiles := map[string]struct{}{"pack.json": {}}
	for _, entry := range manifest.Resources {
		if entry.Scope == "common" {
			expectedFiles[filepath.ToSlash(filepath.Join("common", filepath.FromSlash(entry.Source)))] = struct{}{}
			continue
		}
		for _, locale := range manifest.SupportedLocales {
			expectedFiles[filepath.ToSlash(filepath.Join("locales", locale, filepath.FromSlash(entry.Source)))] = struct{}{}
		}
	}
	for _, locale := range manifest.SupportedLocales {
		if _, err := Load(canonicalRoot, locale); err != nil {
			return err
		}
	}
	if err := filepath.Walk(canonicalRoot, func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("Harness pack contains symlink: %s", path)
		}
		if info.IsDir() {
			return nil
		}
		relative, err := filepath.Rel(canonicalRoot, path)
		if err != nil {
			return err
		}
		relative = filepath.ToSlash(relative)
		if _, ok := expectedFiles[relative]; !ok {
			return fmt.Errorf("Harness pack contains unregistered file: %s", relative)
		}
		delete(expectedFiles, relative)
		return nil
	}); err != nil {
		return err
	}
	if len(expectedFiles) != 0 {
		missing := make([]string, 0, len(expectedFiles))
		for relative := range expectedFiles {
			missing = append(missing, relative)
		}
		sort.Strings(missing)
		return fmt.Errorf("Harness pack is missing registered files: %s", strings.Join(missing, ", "))
	}
	return nil
}

func validateManifest(manifest packManifest) error {
	if manifest.SchemaVersion != packSchema {
		return fmt.Errorf("unsupported schema_version %d", manifest.SchemaVersion)
	}
	if manifest.Name != PackName {
		return fmt.Errorf("unsupported pack name %q", manifest.Name)
	}
	if _, err := parseVersion(manifest.Version); err != nil {
		return fmt.Errorf("invalid version %q", manifest.Version)
	}
	if _, err := parseVersion(manifest.MinimumAutogo); err != nil {
		return fmt.Errorf("invalid minimum_autogo_version %q", manifest.MinimumAutogo)
	}
	if len(manifest.SupportedLocales) == 0 {
		return errors.New("supported_locales is empty")
	}
	seen := make(map[string]struct{}, len(manifest.SupportedLocales))
	for _, locale := range manifest.SupportedLocales {
		canonical, err := CanonicalLocale(locale)
		if err != nil || canonical != locale {
			return fmt.Errorf("unsupported or non-canonical locale %q", locale)
		}
		if _, exists := seen[locale]; exists {
			return fmt.Errorf("duplicate locale %q", locale)
		}
		seen[locale] = struct{}{}
	}
	if _, ok := seen[manifest.DefaultLocale]; !ok {
		return fmt.Errorf("default_locale %q is not supported", manifest.DefaultLocale)
	}
	if len(manifest.Resources) == 0 {
		return errors.New("resources is empty")
	}
	return nil
}

func validateEntry(entry resourceEntry, supportedLocales []string, seenIDs, seenTargets map[string]struct{}) error {
	if strings.TrimSpace(entry.ID) == "" {
		return errors.New("id is empty")
	}
	if _, exists := seenIDs[entry.ID]; exists {
		return errors.New("duplicate id")
	}
	seenIDs[entry.ID] = struct{}{}
	if entry.Scope != "common" && entry.Scope != "locale" {
		return fmt.Errorf("unsupported scope %q", entry.Scope)
	}
	if err := safefs.ValidateRelative(entry.Source); err != nil {
		return fmt.Errorf("source: %w", err)
	}
	if strings.Contains(entry.Source, "{{") || strings.Contains(entry.Source, "}}") {
		return errors.New("source must not contain render tokens")
	}
	if err := safefs.ValidateRelative(entry.Target); err != nil {
		return fmt.Errorf("target: %w", err)
	}
	if unresolved := strings.ReplaceAll(entry.Target, "{{INSTRUCTIONS_FILE}}", "INSTRUCTIONS.md"); strings.Contains(unresolved, "{{") || strings.Contains(unresolved, "}}") {
		return fmt.Errorf("target contains unsupported render token: %s", entry.Target)
	}
	expectedDigests := []string{"common"}
	if entry.Scope == "locale" {
		expectedDigests = supportedLocales
	}
	if len(entry.Digests) != len(expectedDigests) {
		return fmt.Errorf("digests has %d entries, want %d", len(entry.Digests), len(expectedDigests))
	}
	for _, key := range expectedDigests {
		if !validSHA256(entry.Digests[key]) {
			return fmt.Errorf("digest %q is missing or invalid", key)
		}
	}
	key := entry.Target
	switch entry.Kind {
	case "file":
		if entry.Name != "" {
			return errors.New("file name must be empty")
		}
		if entry.Mode != "0644" && entry.Mode != "0755" {
			return fmt.Errorf("unsupported file mode %q", entry.Mode)
		}
	case "block":
		if strings.TrimSpace(entry.Name) == "" {
			return errors.New("block name is empty")
		}
		if entry.Mode != "" {
			return errors.New("block mode must be empty")
		}
		key += "#" + entry.Name
	default:
		return fmt.Errorf("unsupported kind %q", entry.Kind)
	}
	if _, exists := seenTargets[key]; exists {
		return fmt.Errorf("duplicate target %q", key)
	}
	seenTargets[key] = struct{}{}
	return nil
}

func readEntry(root, locale string, entry resourceEntry) ([]byte, error) {
	base := "common"
	if entry.Scope == "locale" {
		base = filepath.ToSlash(filepath.Join("locales", locale))
	}
	relative := filepath.ToSlash(filepath.Join(base, filepath.FromSlash(entry.Source)))
	path, err := safefs.Resolve(root, relative)
	if err != nil {
		return nil, fmt.Errorf("resource %s: %w", entry.ID, err)
	}
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("read resource %s at %s: %w", entry.ID, path, err)
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("resource %s is not a regular file: %s", entry.ID, path)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read resource %s at %s: %w", entry.ID, path, err)
	}
	digestKey := "common"
	if entry.Scope == "locale" {
		digestKey = locale
	}
	want := entry.Digests[digestKey]
	if got := digest(data); got != want {
		return nil, fmt.Errorf("resource %s checksum mismatch: got %s, want %s", entry.ID, got, want)
	}
	return data, nil
}

func canonicalPackRoot(root string) (string, error) {
	if strings.TrimSpace(root) == "" {
		return "", errors.New("Harness resource root is required")
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		return "", fmt.Errorf("resolve Harness resource root: %w", err)
	}
	info, err := os.Stat(abs)
	if err != nil {
		return "", fmt.Errorf("inspect Harness resource root %s: %w", abs, err)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("Harness resource root is not a directory: %s", abs)
	}
	real, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return "", fmt.Errorf("resolve Harness resource root symlinks: %w", err)
	}
	return real, nil
}

func resolveLocale(requested string, manifest packManifest) (string, error) {
	if strings.TrimSpace(requested) == "" {
		requested = manifest.DefaultLocale
	}
	locale, err := CanonicalLocale(requested)
	if err != nil {
		return "", err
	}
	for _, supported := range manifest.SupportedLocales {
		if locale == supported {
			return locale, nil
		}
	}
	supported := append([]string(nil), manifest.SupportedLocales...)
	sort.Strings(supported)
	return "", fmt.Errorf("unsupported Harness language %q (supported: %s)", requested, strings.Join(supported, ", "))
}

func CanonicalLocale(value string) (string, error) {
	normalized := strings.ToLower(strings.ReplaceAll(strings.TrimSpace(value), "_", "-"))
	switch normalized {
	case "zh", "zh-cn":
		return "zh-CN", nil
	case "en", "en-us":
		return "en-US", nil
	default:
		return "", fmt.Errorf("invalid Harness language %q (use zh-CN; en-US will be added after the MVP)", value)
	}
}

func parseVersion(value string) ([3]int, error) {
	var result [3]int
	core := strings.SplitN(strings.TrimSpace(value), "-", 2)[0]
	parts := strings.Split(core, ".")
	if len(parts) != 3 {
		return result, errors.New("expected MAJOR.MINOR.PATCH")
	}
	for index, part := range parts {
		parsed, err := strconv.Atoi(part)
		if err != nil || parsed < 0 {
			return result, errors.New("expected numeric MAJOR.MINOR.PATCH")
		}
		result[index] = parsed
	}
	return result, nil
}

func digest(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func validSHA256(value string) bool {
	if len(value) != 64 {
		return false
	}
	_, err := hex.DecodeString(value)
	return err == nil
}

func decodeStrictJSON(data []byte, target any) error {
	decoder := json.NewDecoder(strings.NewReader(string(data)))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return err
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		if err == nil {
			return errors.New("multiple JSON values")
		}
		return err
	}
	return nil
}
