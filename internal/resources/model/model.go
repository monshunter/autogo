package model

import (
	"io/fs"
)

const (
	ModeFile       fs.FileMode = 0o644
	ModeExecutable fs.FileMode = 0o755
)

// Asset is a complete Harness file. Skill paths are installed below the
// selected agent's native skills directory; every other path is installed
// below the project-local .autogo directory.
type Asset struct {
	ID      string
	Path    string
	Content string
	Mode    fs.FileMode
}

// Seed is a create-if-missing project file. After initialization its content
// belongs to the project and is never updated or removed by the installer.
type Seed struct {
	ID      string
	Path    string
	Content string
	Mode    fs.FileMode
}

// Block is managed content merged into an existing project file.
// Path is relative to the target project root and may contain render tokens.
type Block struct {
	ID      string
	Path    string
	Name    string
	Content string
}
