package core

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf16"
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

// DecodeText turns file bytes into normalized text. UTF-16 is accepted when the
// data starts with a UTF-16 byte order mark (what Windows PowerShell 5.1 writes
// with ">"); anything else is read as UTF-8.
func DecodeText(data []byte) (string, error) {
	var bigEndian bool
	switch {
	case len(data) >= 2 && data[0] == 0xFF && data[1] == 0xFE:
	case len(data) >= 2 && data[0] == 0xFE && data[1] == 0xFF:
		bigEndian = true
	default:
		return NormalizeText(string(data)), nil
	}
	data = data[2:]
	if len(data)%2 != 0 {
		return "", errors.New("invalid UTF-16 text: odd number of bytes")
	}
	units := make([]uint16, len(data)/2)
	for i := range units {
		if bigEndian {
			units[i] = uint16(data[2*i])<<8 | uint16(data[2*i+1])
		} else {
			units[i] = uint16(data[2*i+1])<<8 | uint16(data[2*i])
		}
	}
	return NormalizeText(string(utf16.Decode(units))), nil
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
