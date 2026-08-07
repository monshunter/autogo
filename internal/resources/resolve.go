package resources

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	HomeEnvironment         = "AUTOGO_HOME"
	ResourceRootEnvironment = "AUTOGO_RESOURCE_ROOT"
)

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
	root, err := canonicalPackRoot(filepath.Join(home, "harness"))
	if err != nil {
		return "", fmt.Errorf("resolve installed Harness resources: %w; run make install or pass --resource-root", err)
	}
	return root, nil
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
