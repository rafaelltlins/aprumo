package javascript

import (
	"path/filepath"
	"sort"
	"strings"

	"github.com/rafaelltlins/aprumo/internal/core"
)

// reported is a report entry of a JavaScript runner, in one form for all.
type reported struct {
	titles string // group titles and title, in the form compareForm gives
	file   string // as the report has it, with "/"; empty when it names none
}

// recognize reads an entry of a supported runner (research R7). ok is false for
// entries of other languages and tools.
func recognize(e core.ReportEntry) (r reported, ok bool) {
	// Node: the root element has no attributes. Older versions give every test
	// the class "test"; recent ones give the group titles joined with ".".
	if e.PlainRoot && (e.Group || e.Class == "test" || e.File != "" && e.Class == strings.Join(e.Suites, ".")) {
		titles := append(e.Suites[:len(e.Suites):len(e.Suites)], e.Title)
		return reported{compareForm(strings.Join(titles, titleSeparator)), slashed(e.File)}, true
	}
	return reported{}, false
}

// unescape undoes what some Node versions do to titles: they escape quotes
// twice and drop line breaks. Both sides of a comparison go through it.
var unescape = strings.NewReplacer("&quot;", `"`, "\n", "", "\r", "")

func compareForm(titles string) string { return unescape.Replace(titles) }

func slashed(p string) string { return strings.ReplaceAll(p, `\`, "/") }

// Match implements core.ResultMatcher. It must be called after Tests.
func (s *Source) Match(entries []core.ReportEntry) ([]core.TestResult, []core.UnusedResult) {
	if len(s.linked) == 0 {
		return nil, nil // nothing to prove, so no other file needs reading
	}
	root := slashed(s.Root)
	if abs, err := filepath.Abs(s.Root); err == nil {
		root = slashed(abs)
	}
	var results []core.TestResult
	for _, e := range entries {
		r, ok := recognize(e)
		if !ok || e.Group { // a group entry shows a test's subtests, not its own outcome
			continue
		}
		file, ok := s.fileOf(r, root)
		if !ok {
			continue
		}
		if t := s.index.byFile[file][r.titles]; t != nil && t.linked {
			results = append(results, core.TestResult{Name: t.name, Outcome: e.Outcome, Source: e.Source})
		}
	}
	sort.SliceStable(results, func(i, j int) bool { return results[i].Name < results[j].Name })
	return results, nil
}

// fileOf finds the one repository file an entry is about (research R8).
func (s *Source) fileOf(r reported, root string) (string, bool) {
	if r.file != "" {
		return inside(root, r.file)
	}
	s.readOthers()
	files := s.index.files[r.titles]
	if len(files) != 1 {
		return "", false
	}
	return files[0], true
}

// inside returns the repository-relative form of an absolute path inside root.
// The letter case of a Windows drive does not matter.
func inside(root, file string) (string, bool) {
	root = lowerDrive(strings.TrimSuffix(root, "/")) + "/"
	file = lowerDrive(file)
	if !strings.HasPrefix(file, root) {
		return "", false
	}
	return file[len(root):], true
}

func lowerDrive(p string) string {
	if len(p) > 1 && p[1] == ':' {
		return strings.ToLower(p[:1]) + p[1:]
	}
	return p
}

// readOthers adds the tests of files that are not test files to the index, once.
// A report without file names may be about them. A file that cannot be read or
// parsed is skipped: nothing links to it.
func (s *Source) readOthers() {
	for _, rel := range s.others {
		calls, _, err := s.read(rel)
		if err != nil {
			continue
		}
		for _, c := range calls {
			if c.kind != kindGroup && c.fixed {
				s.index.add(rel, c)
			}
		}
	}
	s.others = nil
}
