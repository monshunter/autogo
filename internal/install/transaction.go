package install

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"syscall"

	"autogo/internal/safefs"
)

type snapshot struct {
	relative string
	existed  bool
	data     []byte
	mode     fs.FileMode
}

type directorySnapshot struct {
	path    string
	existed bool
	mode    fs.FileMode
}

type transaction struct {
	root        string
	snapshots   map[string]snapshot
	order       []string
	directories map[string]directorySnapshot
}

func newTransaction(root string) *transaction {
	return &transaction{
		root:        root,
		snapshots:   make(map[string]snapshot),
		directories: make(map[string]directorySnapshot),
	}
}

func (t *transaction) captureParentDirectories(relative string) error {
	path, err := safefs.Resolve(t.root, relative)
	if err != nil {
		return err
	}
	for current := filepath.Dir(path); current != t.root && current != filepath.Dir(current); current = filepath.Dir(current) {
		if _, ok := t.directories[current]; ok {
			continue
		}
		info, err := os.Lstat(current)
		if errors.Is(err, fs.ErrNotExist) {
			t.directories[current] = directorySnapshot{path: current}
			continue
		}
		if err != nil {
			return err
		}
		if !info.IsDir() {
			return fmt.Errorf("managed path parent is not a directory: %s", current)
		}
		t.directories[current] = directorySnapshot{path: current, existed: true, mode: info.Mode()}
	}
	return nil
}

func (t *transaction) capture(relative string) error {
	if _, ok := t.snapshots[relative]; ok {
		return nil
	}
	path, err := safefs.Resolve(t.root, relative)
	if err != nil {
		return err
	}
	info, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		t.snapshots[relative] = snapshot{relative: relative}
		t.order = append(t.order, relative)
		return nil
	}
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("managed path is not a regular file: %s", relative)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	t.snapshots[relative] = snapshot{relative: relative, existed: true, data: data, mode: info.Mode()}
	t.order = append(t.order, relative)
	return nil
}

func (t *transaction) write(relative string, data []byte, mode fs.FileMode) error {
	if err := t.captureParentDirectories(relative); err != nil {
		return err
	}
	if err := t.capture(relative); err != nil {
		return err
	}
	path, err := safefs.Resolve(t.root, relative)
	if err != nil {
		return err
	}
	return safefs.AtomicWrite(path, data, mode)
}

func (t *transaction) remove(relative string) error {
	if err := t.captureParentDirectories(relative); err != nil {
		return err
	}
	if err := t.capture(relative); err != nil {
		return err
	}
	path, err := safefs.Resolve(t.root, relative)
	if err != nil {
		return err
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	safefs.RemoveEmptyParents(filepath.Dir(path), t.root)
	return nil
}

func (t *transaction) rollback() error {
	var rollbackError error
	for index := len(t.order) - 1; index >= 0; index-- {
		saved := t.snapshots[t.order[index]]
		path, err := safefs.Resolve(t.root, saved.relative)
		if err != nil {
			rollbackError = errors.Join(rollbackError, err)
			continue
		}
		if saved.existed {
			if err := safefs.AtomicWrite(path, saved.data, saved.mode); err != nil {
				rollbackError = errors.Join(rollbackError, err)
			}
			continue
		}
		if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
			rollbackError = errors.Join(rollbackError, err)
		}
		safefs.RemoveEmptyParents(filepath.Dir(path), t.root)
	}
	existingDirectories := make([]directorySnapshot, 0, len(t.directories))
	createdDirectories := make([]directorySnapshot, 0, len(t.directories))
	for _, saved := range t.directories {
		if saved.existed {
			existingDirectories = append(existingDirectories, saved)
		} else {
			createdDirectories = append(createdDirectories, saved)
		}
	}
	sort.Slice(existingDirectories, func(i, j int) bool { return len(existingDirectories[i].path) < len(existingDirectories[j].path) })
	sort.Slice(createdDirectories, func(i, j int) bool { return len(createdDirectories[i].path) > len(createdDirectories[j].path) })

	// Restore every directory that existed before the transaction, including
	// empty directories and their original permission bits.
	for _, saved := range existingDirectories {
		if err := os.MkdirAll(saved.path, saved.mode.Perm()); err != nil {
			rollbackError = errors.Join(rollbackError, err)
			continue
		}
		if err := os.Chmod(saved.path, saved.mode); err != nil {
			rollbackError = errors.Join(rollbackError, err)
		}
	}
	for _, saved := range createdDirectories {
		if err := os.Remove(saved.path); err != nil && !errors.Is(err, fs.ErrNotExist) && !errors.Is(err, syscall.ENOTEMPTY) && !errors.Is(err, syscall.EEXIST) {
			rollbackError = errors.Join(rollbackError, err)
		}
	}
	return rollbackError
}
