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
	// Exclude lists paths that are never read.
	Exclude core.Exclusion

	inputs []string // files read by the last Tests and Match calls
	linked []core.Test
	index  index
	others []string // JavaScript files that are not test files, not read yet
}

// New returns a Source with the default test file names.
func New(root string) *Source { return &Source{Root: root} }

// InputFiles lists the files the last Tests and Match calls read.
func (s *Source) InputFiles() []string { return s.inputs }

// indexed is one test identity of one file.
type indexed struct {
	name   string // core.Test.Name; empty when no call with this identity has links
	where  core.Location
	linked bool
}

// index finds tests by file and titles. Titles are in the form compareForm gives.
type index struct {
	byFile map[string]map[string]*indexed
	files  map[string][]string // titles -> the files that have them, sorted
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
	return t
}

// Tests returns the tests that carry at least one link, sorted by name. Calls
// with the same file and titles are one test, with the links of all of them.
func (s *Source) Tests() ([]core.Test, error) {
	s.inputs, s.linked, s.others = nil, nil, nil
	s.index = index{byFile: map[string]map[string]*indexed{}, files: map[string][]string{}}

	testFiles, err := s.find()
	if err != nil {
		return nil, err
	}
	byName := map[string]*core.Test{}
	var names []string
	for _, rel := range testFiles {
		calls, _, err := s.read(rel)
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
			t.linked, t.name = true, displayName(rel, c.titles)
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
	hidden := func(rel, name string) bool { return strings.HasPrefix(name, ".") }
	err := core.Walk{Root: s.Root, Exclude: s.Exclude, SkipDir: hidden}.Files(func(rel string) error {
		switch {
		case !extensions[path.Ext(rel)]:
		case isTestFile(rel):
			tests = append(tests, rel)
		default:
			s.others = append(s.others, rel)
		}
		return nil
	})
	return tests, err
}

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
// only when it holds link text; otherwise it has no calls and ok is false.
func (s *Source) read(rel string) (calls []*call, ok bool, err error) {
	src, err := core.ReadText(filepath.Join(s.Root, filepath.FromSlash(rel)))
	if err != nil {
		return nil, false, err
	}
	s.inputs = append(s.inputs, rel)
	calls, err = scan(rel, src, path.Ext(rel))
	if err != nil {
		if !hasLinkText(src) {
			return nil, false, nil
		}
		return nil, false, fmt.Errorf("%s:%v", rel, err) // the error starts with its line
	}
	return calls, true, nil
}

// lineBreaks turns line breaks into spaces, for names shown on one line.
var lineBreaks = strings.NewReplacer("\r\n", " ", "\n", " ", "\r", " ")

func displayName(rel, titles string) string {
	return rel + titleSeparator + lineBreaks.Replace(titles)
}
