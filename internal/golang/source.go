package golang

import (
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/rafaelltlins/aprumo/internal/core"
)

// Source is the core.TestSource adapter for Go modules (data-model.md → Source).
type Source struct {
	Root string
	// Modules lists repository-relative go.mod paths to read. nil means every
	// go.mod found under Root; an empty, non-nil list means none.
	Modules []string
	// Exclude lists paths whose modules and test files are never read.
	Exclude core.Exclusion

	inputs []string // files read by the last Tests call, repository-relative
}

// New returns a Source that reads every Go module under root.
func New(root string) *Source { return &Source{Root: root} }

// InputFiles lists the go.mod and _test.go files the last Tests call read.
func (s *Source) InputFiles() []string { return s.inputs }

// Tests returns the Go tests that carry at least one link, sorted by name.
// Functions with the same identity (the internal and external test packages of
// one directory) are merged into one test.
func (s *Source) Tests() ([]core.Test, error) {
	s.inputs = nil
	modFiles := s.Modules
	if modFiles == nil {
		var err error
		if modFiles, err = FindModules(s.Root, s.Exclude); err != nil {
			return nil, err
		}
	}

	byName := map[string]*core.Test{}
	var names []string
	for _, mf := range modFiles {
		content, err := core.ReadText(filepath.Join(s.Root, filepath.FromSlash(mf)))
		if err != nil {
			return nil, err
		}
		mod, err := parseModule(mf, content)
		if err != nil {
			return nil, err
		}
		s.inputs = append(s.inputs, mf)

		files, err := s.testFiles(mod)
		if err != nil {
			return nil, err
		}
		for _, rel := range files {
			src, err := core.ReadText(filepath.Join(s.Root, filepath.FromSlash(rel)))
			if err != nil {
				return nil, err
			}
			tests, err := scanFile(rel, src)
			if err != nil {
				return nil, err
			}
			s.inputs = append(s.inputs, rel)
			importPath := mod.importPath(path.Dir(rel))
			for _, ft := range tests {
				name := importPath + "." + ft.Func
				if prev, ok := byName[name]; ok {
					prev.Links = core.DedupeLinks(append(prev.Links, ft.Links...))
					continue
				}
				byName[name] = &core.Test{Name: name, Links: ft.Links, Where: core.Location{Path: rel, Line: ft.Line}}
				names = append(names, name)
			}
		}
	}

	sort.Strings(names)
	out := make([]core.Test, 0, len(names))
	for _, n := range names {
		out = append(out, *byName[n])
	}
	return out, nil
}

// testFiles lists the module's _test.go files, skipping the directories the Go
// tool ignores and directories that are another module (research R5).
func (s *Source) testFiles(mod Module) ([]string, error) {
	var files []string
	w := core.Walk{Root: s.Root, Start: mod.Dir, Exclude: s.Exclude, SkipDir: s.skipPackageDir}
	err := w.Files(func(rel string) error {
		if strings.HasSuffix(rel, "_test.go") {
			files = append(files, rel)
		}
		return nil
	})
	return files, err
}

// skipPackageDir prunes directories that hold no package of the module.
func (s *Source) skipPackageDir(rel, name string) bool {
	if ignoredByGo(name) {
		return true
	}
	info, err := os.Stat(filepath.Join(s.Root, filepath.FromSlash(rel), "go.mod"))
	return err == nil && !info.IsDir() // another module
}

// ignoredByGo reports the directory names the go tool ignores.
func ignoredByGo(name string) bool {
	return name == "testdata" || name == "vendor" || strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_")
}

// FindModules returns the repository-relative paths of every go.mod under root
// that is not excluded and not inside a directory the go tool ignores, in
// lexical order.
func FindModules(root string, exclude core.Exclusion) ([]string, error) {
	var mods []string
	skip := func(rel, name string) bool { return ignoredByGo(name) }
	err := core.Walk{Root: root, Exclude: exclude, SkipDir: skip}.Files(func(rel string) error {
		if path.Base(rel) == "go.mod" {
			mods = append(mods, rel)
		}
		return nil
	})
	return mods, err
}

// MatchModules returns the go.mod files under root that match any of the globs
// (tests.go.projects), in lexical order. go.mod files inside directories the
// go tool ignores never match, and exclusion wins over the globs.
func MatchModules(root string, globs []string, exclude core.Exclusion) ([]string, error) {
	mods, err := FindModules(root, exclude)
	if err != nil {
		return nil, err
	}
	matched := []string{} // non-nil: a configured list that matches nothing selects no module
	for _, m := range mods {
		for _, g := range globs {
			ok, err := core.MatchGlob(g, m)
			if err != nil {
				return nil, err
			}
			if ok {
				matched = append(matched, m)
				break
			}
		}
	}
	return matched, nil
}
