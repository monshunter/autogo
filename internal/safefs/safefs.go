package safefs

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

func CanonicalRoot(target string, create bool) (string, error) {
	abs, err := filepath.Abs(target)
	if err != nil {
		return "", fmt.Errorf("resolve target: %w", err)
	}
	info, err := os.Stat(abs)
	if errors.Is(err, fs.ErrNotExist) {
		if !create {
			return abs, nil
		}
		if err := os.MkdirAll(abs, 0o755); err != nil {
			return "", fmt.Errorf("create target: %w", err)
		}
		info, err = os.Stat(abs)
	}
	if err != nil {
		return "", fmt.Errorf("inspect target: %w", err)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("target is not a directory: %s", abs)
	}
	real, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return "", fmt.Errorf("resolve target symlinks: %w", err)
	}
	return real, nil
}

func ValidateRelative(relative string) error {
	if relative == "" {
		return errors.New("managed path is empty")
	}
	native := filepath.FromSlash(relative)
	if filepath.IsAbs(native) {
		return fmt.Errorf("managed path is absolute: %s", relative)
	}
	clean := filepath.Clean(native)
	if clean == "." || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return fmt.Errorf("managed path escapes project root: %s", relative)
	}
	if filepath.ToSlash(clean) != relative {
		return fmt.Errorf("managed path is not normalized: %s", relative)
	}
	return nil
}

// Resolve rejects symlinks in every existing managed component. This keeps
// writes and removals inside the canonical project root.
func Resolve(root, relative string) (string, error) {
	if err := ValidateRelative(relative); err != nil {
		return "", err
	}
	parts := strings.Split(filepath.FromSlash(relative), string(filepath.Separator))
	current := root
	for index, part := range parts {
		current = filepath.Join(current, part)
		info, err := os.Lstat(current)
		if errors.Is(err, fs.ErrNotExist) {
			break
		}
		if err != nil {
			return "", fmt.Errorf("inspect managed path %s: %w", relative, err)
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return "", fmt.Errorf("managed path contains symlink: %s", filepath.ToSlash(filepath.Join(parts[:index+1]...)))
		}
		if index < len(parts)-1 && !info.IsDir() {
			return "", fmt.Errorf("managed path parent is not a directory: %s", filepath.ToSlash(filepath.Join(parts[:index+1]...)))
		}
	}
	return filepath.Join(root, filepath.FromSlash(relative)), nil
}

func AtomicWrite(path string, data []byte, mode fs.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	temporary, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".*")
	if err != nil {
		return err
	}
	temporaryName := temporary.Name()
	defer os.Remove(temporaryName)
	if _, err := temporary.Write(data); err != nil {
		temporary.Close()
		return err
	}
	if err := temporary.Sync(); err != nil {
		temporary.Close()
		return err
	}
	if err := temporary.Chmod(mode.Perm()); err != nil {
		temporary.Close()
		return err
	}
	if err := temporary.Close(); err != nil {
		return err
	}
	return os.Rename(temporaryName, path)
}

func RemoveEmptyParents(start, stop string) {
	current := start
	for current != stop && strings.HasPrefix(current, stop+string(filepath.Separator)) {
		if err := os.Remove(current); err != nil {
			return
		}
		current = filepath.Dir(current)
	}
}
