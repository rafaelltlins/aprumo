package javascript

import (
	"fmt"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/rafaelltlins/aprumo/internal/core"
)

// extensions are the supported file extensions, in their exact case.
var extensions = map[string]bool{
	".js": true, ".jsx": true, ".mjs": true, ".cjs": true,
	".ts": true, ".tsx": true, ".mts": true, ".cts": true,
}

// Source is the JavaScript and TypeScript adapter. It is a core.TestSource and,
// after Tests, a core.ResultMatcher (data-model.md → Source).
type Source struct {
	Root string
	// Files lists globs of test files (tests.javascript.files). nil means the
	// default names; an empty, non-nil list turns the adapter off.
	Files []string
	// Exclude lists paths that are never read.
	Exclude core.Exclusion

	inputs []string // files read by the last Tests and Match calls
	linked []core.Test
	index  index
	// audited holds the files read as test files.
	audited map[string]bool
	// others holds the other JavaScript files that may be read; true once read.
	others map[string]bool
	// unparsed holds the files that were read but could not be parsed.
	unparsed map[string]bool
	// all lists every JavaScript file by name, excluded ones included. It is
	// only filled when a report needs it.
	all      []string
	unlisted bool // the list is incomplete
}

// New returns a Source with the default test file names.
func New(root string) *Source { return &Source{Root: root} }

// InputFiles lists the files the last Tests and Match calls read.
func (s *Source) InputFiles() []string { return s.inputs }

// indexed is one test identity of one file.
type indexed struct {
	name     string        // core.Test.Name; empty when no call with this identity has links
	where    core.Location // the first call
	linkedAt core.Location // the first call with links
	mark     mark          // of the first marked call
}

func (t *indexed) linked() bool { return t.name != "" }

// index finds tests by file and titles. Titles are in the form compareForm gives.
type index struct {
	byFile map[string]map[string]*indexed
	files  map[string][]string   // titles -> the files that have them
	linked map[string][]*indexed // titles -> the linked tests that have them
}

func (x *index) add(rel string, c *call) *indexed {
	key := compareForm(c.titles)
	tests := x.byFile[rel]
	if tests == nil {
		tests = map[string]*indexed{}
		x.byFile[rel] = tests
	}
	t := tests[key]
	if t == nil {
		t = &indexed{where: core.Location{Path: rel, Line: c.line}}
		tests[key] = t
		x.files[key] = append(x.files[key], rel)
	}
	if t.mark == markNone {
		t.mark = c.mark
	}
	return t
}

// Tests returns the tests that carry at least one link, sorted by name. Calls
// with the same file and titles are one test, with the links of all of them.
func (s *Source) Tests() ([]core.Test, error) {
	s.inputs, s.linked, s.all, s.unlisted = nil, nil, nil, false
	s.audited, s.others, s.unparsed = map[string]bool{}, map[string]bool{}, map[string]bool{}
	s.index = index{byFile: map[string]map[string]*indexed{}, files: map[string][]string{}, linked: map[string][]*indexed{}}

	if s.Files != nil && len(s.Files) == 0 {
		return nil, nil
	}
	testFiles, err := s.find()
	if err != nil {
		return nil, err
	}
	byName := map[string]*core.Test{}
	var names []string
	for _, rel := range testFiles {
		s.audited[rel] = true
		calls, err := s.read(rel)
		if err != nil {
			return nil, err
		}
		for _, c := range calls {
			if c.kind == kindGroup || !c.fixed {
				continue
			}
			t := s.index.add(rel, c)
			if len(c.links) == 0 {
				continue
			}
			if !t.linked() {
				t.name, t.linkedAt = displayName(rel, c.titles), core.Location{Path: rel, Line: c.line}
				key := compareForm(c.titles)
				s.index.linked[key] = append(s.index.linked[key], t)
			}
			if prev, ok := byName[t.name]; ok {
				prev.Links = core.DedupeLinks(append(prev.Links, c.links...))
				continue
			}
			byName[t.name] = &core.Test{Name: t.name, Links: c.links, Where: core.Location{Path: rel, Line: c.line}}
			names = append(names, t.name)
		}
	}
	sort.Strings(names)
	for _, n := range names {
		s.linked = append(s.linked, *byName[n])
	}
	return append([]core.Test(nil), s.linked...), nil
}

// find walks the repository once: it returns the test files and keeps the other
// JavaScript and TypeScript files for Match.
func (s *Source) find() ([]string, error) {
	var tests []string
	err := core.Walk{Root: s.Root, Exclude: s.Exclude, SkipDir: isHidden}.Files(func(rel string) error {
		if !extensions[path.Ext(rel)] {
			return nil
		}
		selected, err := s.selects(rel)
		if err != nil {
			return err
		}
		if selected {
			tests = append(tests, rel)
		} else {
			s.others[rel] = false
		}
		return nil
	})
	sort.Strings(tests) // the first error is the first in path order
	return tests, err
}

// selects reports whether a file with a supported extension is a test file.
func (s *Source) selects(rel string) (bool, error) {
	if s.Files == nil {
		return isTestFile(rel), nil
	}
	for _, g := range s.Files {
		if ok, err := core.MatchGlob(g, rel); ok || err != nil {
			return ok, err
		}
	}
	return false, nil
}

// isHidden prunes folders whose name starts with ".".
func isHidden(_, name string) bool { return strings.HasPrefix(name, ".") }

// isTestFile applies the default names: "*.test.<ext>", "*.spec.<ext>" and
// every file under a __tests__ folder.
func isTestFile(rel string) bool {
	stem := strings.TrimSuffix(path.Base(rel), path.Ext(rel))
	if strings.HasSuffix(stem, ".test") || strings.HasSuffix(stem, ".spec") {
		return true
	}
	for _, dir := range strings.Split(path.Dir(rel), "/") {
		if dir == "__tests__" {
			return true
		}
	}
	return false
}

// read returns the calls of one file. A file that cannot be parsed is an error
// only when it holds link text; otherwise it has no calls.
func (s *Source) read(rel string) ([]*call, error) {
	src, err := core.ReadText(filepath.Join(s.Root, filepath.FromSlash(rel)))
	if err != nil {
		return nil, err
	}
	s.inputs = append(s.inputs, rel)
	calls, err := scan(rel, src, path.Ext(rel))
	if err != nil {
		s.unparsed[rel] = true
		if !hasLinkText(src) {
			return nil, nil
		}
		return nil, fmt.Errorf("%s:%v", rel, err) // the error starts with its line
	}
	return calls, nil
}

// lineBreaks turns line breaks into spaces, for names shown on one line.
var lineBreaks = strings.NewReplacer("\r\n", " ", "\n", " ", "\r", " ")

func displayName(rel, titles string) string {
	return rel + titleSeparator + lineBreaks.Replace(titles)
}
