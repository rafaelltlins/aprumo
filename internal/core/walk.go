package core

import (
	"io/fs"
	"path"
	"path/filepath"
	"strings"
)

// skippedDirs are never searched: version control, build output and packages.
var skippedDirs = map[string]bool{
	".git":         true,
	"bin":          true,
	"obj":          true,
	"node_modules": true,
}

// WalkFiles calls fn for every regular file under root, in lexical order,
// skipping the directories in skippedDirs. fn receives the repository-relative
// "/"-separated path. Walking stops at the first error.
func WalkFiles(root string, fn func(rel string) error) error {
	return filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if p != root && skippedDirs[d.Name()] {
				return filepath.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() {
			return nil
		}
		rel, err := RelPath(root, p)
		if err != nil {
			return err
		}
		return fn(rel)
	})
}

// MatchGlob reports whether the "/"-separated relative path name matches pattern.
// Each pattern segment follows path.Match; a "**" segment matches zero or more
// whole segments. Malformed patterns report an error.
func MatchGlob(pattern, name string) (bool, error) {
	return matchSegments(strings.Split(pattern, "/"), strings.Split(name, "/"))
}

func matchSegments(pat, name []string) (bool, error) {
	for len(pat) > 0 {
		if pat[0] == "**" {
			// Collapse consecutive "**" and try every possible split point.
			rest := pat[1:]
			for len(rest) > 0 && rest[0] == "**" {
				rest = rest[1:]
			}
			if len(rest) == 0 {
				return true, nil
			}
			for i := 0; i <= len(name); i++ {
				ok, err := matchSegments(rest, name[i:])
				if err != nil || ok {
					return ok, err
				}
			}
			return false, nil
		}
		if len(name) == 0 {
			return false, nil
		}
		ok, err := path.Match(pat[0], name[0])
		if err != nil || !ok {
			return false, err
		}
		pat, name = pat[1:], name[1:]
	}
	return len(name) == 0, nil
}

// ValidateGlob checks that pattern is well-formed, relative and does not use "..".
func ValidateGlob(pattern string) error {
	if pattern == "" {
		return errInvalidGlob(pattern, "empty pattern")
	}
	if strings.HasPrefix(pattern, "/") || filepath.IsAbs(pattern) || (len(pattern) > 1 && pattern[1] == ':') {
		return errInvalidGlob(pattern, "absolute paths are not allowed")
	}
	for _, seg := range strings.Split(pattern, "/") {
		if seg == ".." {
			return errInvalidGlob(pattern, `".." is not allowed`)
		}
		if seg != "**" {
			if _, err := path.Match(seg, ""); err != nil {
				return errInvalidGlob(pattern, err.Error())
			}
		}
	}
	return nil
}

type globError struct{ pattern, reason string }

func (e globError) Error() string { return "invalid glob " + `"` + e.pattern + `": ` + e.reason }

func errInvalidGlob(pattern, reason string) error { return globError{pattern, reason} }
