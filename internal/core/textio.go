package core

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const utf8BOM = "\ufeff"

// NormalizeText strips a leading UTF-8 byte order mark and turns CRLF (and lone CR)
// line endings into LF, so findings never depend on how a file was saved.
func NormalizeText(s string) string {
	s = strings.TrimPrefix(s, utf8BOM)
	if strings.IndexByte(s, '\r') < 0 {
		return s
	}
	s = strings.ReplaceAll(s, "\r\n", "\n")
	return strings.ReplaceAll(s, "\r", "\n")
}

// ReadText reads a file and returns its normalized text.
func ReadText(path string) (string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return NormalizeText(string(b)), nil
}

// RelPath returns path relative to root, with "/" separators on every OS.
// It fails if path is not inside root.
func RelPath(root, path string) (string, error) {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return "", err
	}
	rel = filepath.ToSlash(rel)
	if rel == ".." || strings.HasPrefix(rel, "../") {
		return "", fmt.Errorf("%s is outside the repository", path)
	}
	return rel, nil
}
