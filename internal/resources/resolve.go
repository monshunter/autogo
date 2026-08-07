package resources

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"autogo/internal/safefs"
)

const (
	HomeEnvironment         = "AUTOGO_HOME"
	ResourceRootEnvironment = "AUTOGO_RESOURCE_ROOT"
)

type activePack struct {
	Version string `json:"version"`
}

func ResolveRoot(explicit string) (string, error) {
	if strings.TrimSpace(explicit) != "" {
		return canonicalPackRoot(explicit)
	}
	if override := strings.TrimSpace(os.Getenv(ResourceRootEnvironment)); override != "" {
		return canonicalPackRoot(override)
	}
	home, err := ResolveHome()
	if err != nil {
		return "", err
	}
	packBase := filepath.Join(home, "packs", PackName)
	canonicalBase, err := canonicalPackRoot(packBase)
	if err != nil {
		return "", fmt.Errorf("resolve installed Harness pack: %w; run make install or pass --resource-root", err)
	}
	activePath, err := safefs.Resolve(canonicalBase, "active.json")
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(activePath)
	if errors.Is(err, fs.ErrNotExist) {
		return "", fmt.Errorf("installed Harness pack pointer is missing: %s; run make install or pass --resource-root", activePath)
	}
	if err != nil {
		return "", fmt.Errorf("read installed Harness pack pointer %s: %w", activePath, err)
	}
	var active activePack
	if err := decodeStrictJSON(data, &active); err != nil {
		return "", fmt.Errorf("invalid installed Harness pack pointer %s: %w", activePath, err)
	}
	if _, err := parseVersion(active.Version); err != nil {
		return "", fmt.Errorf("invalid active Harness pack version %q: %w", active.Version, err)
	}
	root, err := safefs.Resolve(canonicalBase, active.Version)
	if err != nil {
		return "", err
	}
	return canonicalPackRoot(root)
}

func ResolveHome() (string, error) {
	if override := strings.TrimSpace(os.Getenv(HomeEnvironment)); override != "" {
		return filepath.Abs(override)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve user home: %w", err)
	}
	return filepath.Join(home, ".autogo"), nil
}
