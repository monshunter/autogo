package model

import (
	"io/fs"
	"strings"
)

const (
	ModeFile       fs.FileMode = 0o644
	ModeExecutable fs.FileMode = 0o755

	// rawBacktickEscape represents a backtick inside Go raw string literals.
	rawBacktickEscape = `\u0060`
)

// Asset is a complete file installed below the selected agent directory.
// Path is a slash-separated logical path relative to that directory.
type Asset struct {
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

// DecodeRawContent decodes source-only escapes into exact embedded resource text.
func DecodeRawContent(raw string) string {
	return strings.ReplaceAll(raw, rawBacktickEscape, "`")
}
