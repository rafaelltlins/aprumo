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
	return Walk{Root: root}.Files(fn)
}

// Walk describes a walk of the repository at Root.
type Walk struct {
	Root string
	// Start is a repository-relative directory to walk instead of Root ("" or
	// "." for Root). Paths given to fn stay relative to Root, so exclusion
	// patterns match the same way wherever the walk starts.
	Start string
	// Exclude lists paths that are never read; excluded directories are not entered.
	Exclude Exclusion
	// SkipDir, when set, prunes more directories (rel is repository-relative,
	// name is the directory's own name). It is never called for Start itself.
	SkipDir func(rel, name string) bool
}

// Files calls fn for every regular file of the walk, in lexical order,
// skipping the directories in skippedDirs, excluded paths and SkipDir matches.
func (w Walk) Files(fn func(rel string) error) error {
	start := w.Root
	if w.Start != "" && w.Start != "." {
		if w.Exclude.Excluded(w.Start) {
			return nil
		}
		start = filepath.Join(w.Root, filepath.FromSlash(w.Start))
	}
	return filepath.WalkDir(start, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if p == start {
			return nil
		}
		rel, err := RelPath(w.Root, p)
		if err != nil {
			return err
		}
		if d.IsDir() {
			if skippedDirs[d.Name()] || w.Exclude.Excluded(rel) || (w.SkipDir != nil && w.SkipDir(rel, d.Name())) {
				return filepath.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() || w.Exclude.Excluded(rel) {
			return nil
		}
		return fn(rel)
	})
}

// Exclusion is the validated list of "exclude" patterns (spec 002, FR-011).
// The zero value excludes nothing.
type Exclusion struct {
	patterns []string
}

// NewExclusion validates the patterns with ValidateGlob.
func NewExclusion(patterns []string) (Exclusion, error) {
	for _, p := range patterns {
		if err := ValidateGlob(p); err != nil {
			return Exclusion{}, err
		}
	}
	return Exclusion{patterns: append([]string(nil), patterns...)}, nil
}

// Excluded reports whether a pattern matches rel or one of its parent
// directories, so "**/testdata" excludes every testdata directory and its content.
func (e Exclusion) Excluded(rel string) bool {
	if len(e.patterns) == 0 || rel == "" || rel == "." {
		return false
	}
	segs := strings.Split(rel, "/")
	for i := 1; i <= len(segs); i++ {
		prefix := strings.Join(segs[:i], "/")
		for _, p := range e.patterns {
			if ok, _ := MatchGlob(p, prefix); ok { // patterns were validated
				return true
			}
		}
	}
	return false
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
