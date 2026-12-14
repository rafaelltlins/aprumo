package dotnet

import (
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/rafaelltlins/aprumo/internal/core"
)

// Source is the core.TestSource adapter for .NET test projects written in C#.
type Source struct {
	Root string
	// Projects lists repository-relative .csproj paths to scan. When nil, every
	// project under Root that IsTestProject recognizes is scanned.
	Projects []string
}

// New returns a Source that detects test projects under root.
func New(root string) *Source { return &Source{Root: root} }

// Tests scans the C# files of every test project (skipping bin/ and obj/) and
// returns the tests that declare Spec links, sorted by name. Tests with the same
// name (overloads, partial classes) are merged into one.
func (s *Source) Tests() ([]core.Test, error) {
	projects := s.Projects
	if projects == nil {
		var err error
		if projects, err = FindTestProjects(s.Root); err != nil {
			return nil, err
		}
	}

	files, err := s.sourceFiles(projects)
	if err != nil {
		return nil, err
	}

	byName := map[string]*core.Test{}
	var names []string
	for _, rel := range files {
		src, err := core.ReadText(filepath.Join(s.Root, filepath.FromSlash(rel)))
		if err != nil {
			return nil, err
		}
		tests, err := ScanFile(rel, src)
		if err != nil {
			return nil, err
		}
		for _, t := range tests {
			if prev, ok := byName[t.Name]; ok {
				prev.Links = dedupeLinks(append(prev.Links, t.Links...))
				continue
			}
			t := t
			byName[t.Name] = &t
			names = append(names, t.Name)
		}
	}

	sort.Strings(names)
	out := make([]core.Test, 0, len(names))
	for _, n := range names {
		out = append(out, *byName[n])
	}
	return out, nil
}

// sourceFiles lists the .cs files of the given projects, de-duplicated and in
// lexical order, so nested projects are not scanned twice.
func (s *Source) sourceFiles(projects []string) ([]string, error) {
	seen := map[string]bool{}
	var files []string
	for _, proj := range projects {
		dir := path.Dir(proj)
		absDir := filepath.Join(s.Root, filepath.FromSlash(dir))
		err := core.WalkFiles(absDir, func(rel string) error {
			if !strings.EqualFold(path.Ext(rel), ".cs") {
				return nil
			}
			full := rel
			if dir != "." {
				full = dir + "/" + rel
			}
			if !seen[full] {
				seen[full] = true
				files = append(files, full)
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	sort.Strings(files)
	return files, nil
}
