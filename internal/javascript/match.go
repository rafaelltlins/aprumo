package javascript

import (
	"fmt"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/rafaelltlins/aprumo/internal/core"
)

// reported is a test case of a JavaScript runner's report, in one form for all.
type reported struct {
	titles string // group titles and title, in the form compareForm gives
	file   string // as the report has it, with "/"; empty when it names none
	// groups holds the titles of each enclosing group with those around it. In
	// Node's reports such a group may be a test with subtests.
	groups []string
	// spaced is true for jest-junit's default settings: titles are joined with
	// spaces and cannot be told apart.
	spaced bool
}

// recognize reads an entry of a supported runner (research R7). ok is false for
// entries of other languages and tools.
func recognize(e core.ReportEntry) (r reported, ok bool) {
	// Node: the root element has no attributes. Older versions give every test
	// the class "test"; recent ones give the group titles joined with ".".
	if !e.Group && e.PlainRoot && (e.Class == "test" || e.File != "" && e.Class == strings.Join(e.Suites, ".")) {
		r.file = slashed(e.File)
		var b strings.Builder
		for _, title := range e.Suites {
			b.WriteString(compareForm(title))
			r.groups = append(r.groups, b.String()) // shares the builder's memory
			b.WriteString(titleSeparator)
		}
		b.WriteString(compareForm(e.Title))
		r.titles = b.String()
		return r, true
	}
	if e.Group {
		return reported{}, false
	}
	switch {
	case extensions[path.Ext(e.Class)]:
		// Vitest: the class is the file, and the name has the group titles.
		return reported{titles: compareForm(e.Title), file: slashed(e.Class)}, true
	case e.PlainRoot:
	case extensions[path.Ext(e.File)]:
		// jest-junit with the documented settings: the class has the group titles.
		r.titles, r.file = compareForm(e.Title), slashed(e.File)
		if e.Class != "" {
			r.titles = compareForm(e.Class) + titleSeparator + r.titles
		}
		return r, true
	case e.File == "" && e.Class != "" && e.Class == e.Title:
		return reported{titles: spacedForm(compareForm(e.Title)), spaced: true}, true
	}
	return reported{}, false
}

// spacedForm joins titles with spaces, as jest-junit does by default. A test
// outside any group has a leading space there.
func spacedForm(titles string) string {
	return strings.TrimPrefix(strings.ReplaceAll(titles, titleSeparator, " "), " ")
}

// unescape undoes what some Node versions do to titles: they escape quotes
// twice and drop line breaks. Both sides of a comparison go through it.
var unescape = strings.NewReplacer("&quot;", `"`, "\n", "", "\r", "")

func compareForm(titles string) string { return unescape.Replace(titles) }

func slashed(p string) string { return strings.ReplaceAll(p, `\`, "/") }

// matcher holds the state of one Match call.
type matcher struct {
	*Source
	root     string
	results  []core.TestResult
	spaced   map[string][]*indexed            // linked tests by titles joined with spaces; nil until needed
	outcomes map[string]map[core.Outcome]bool // test name -> its usable outcomes
	reasons  map[string]map[string]bool       // test name -> why results were not used
	targets  map[string]target                // reported file -> what it means
}

// target is what a reported path means (research R8).
type target struct {
	file string // the one file it means; empty when unknown
	// candidates lists the files it may mean, when there are several.
	candidates []string
	readable   bool // every candidate could be read
	unlisted   bool // the repository's files could not be listed, so it may mean others
}

// Match implements core.ResultMatcher. It must be called after Tests.
func (s *Source) Match(entries []core.ReportEntry) ([]core.TestResult, []core.UnusedResult) {
	if len(s.linked) == 0 {
		return nil, nil // nothing to prove, so no other file needs reading
	}
	m := &matcher{Source: s, root: slashed(s.Root), outcomes: map[string]map[core.Outcome]bool{},
		reasons: map[string]map[string]bool{}, targets: map[string]target{}}
	if abs, err := filepath.Abs(s.Root); err == nil {
		m.root = slashed(abs)
	}
	known := false // some entry is of a JavaScript runner
	for _, e := range entries {
		if r, ok := recognize(e); ok {
			known = true
			m.add(r, e)
		}
	}
	sort.SliceStable(m.results, func(i, j int) bool { return m.results[i].Name < m.results[j].Name })
	return m.results, m.unused(known)
}

// add uses one test case, or records why it cannot be used.
func (m *matcher) add(r reported, e core.ReportEntry) {
	if r.spaced {
		for _, t := range m.linkedSpaced()[r.titles] {
			m.unusable(t, `the report was written with jest-junit's default settings; set classNameTemplate "{classname}", titleTemplate "{title}", ancestorSeparator " > " and addFileAttribute "true"`)
		}
		return
	}
	for _, group := range r.groups {
		for _, t := range m.index.linked[group] {
			if r.file == "" || m.target(r.file).file == t.where.Path {
				m.unusable(t, "the report shows only its subtests, not its own outcome; use a group of tests, each with its own link")
			}
		}
	}

	linked := m.index.linked[r.titles]
	if len(linked) == 0 {
		return // most entries: no need to find their file
	}
	file, ok := m.fileOf(r, linked)
	if !ok {
		return
	}
	if t := m.index.byFile[file][r.titles]; t != nil && t.linked() && t.mark == markNone {
		m.results = append(m.results, core.TestResult{Name: t.name, Outcome: e.Outcome, Source: e.Source})
		if m.outcomes[t.name] == nil {
			m.outcomes[t.name] = map[core.Outcome]bool{}
		}
		m.outcomes[t.name][e.Outcome] = true
	}
}

// linkedSpaced indexes the linked tests by their titles joined with spaces.
func (m *matcher) linkedSpaced() map[string][]*indexed {
	if m.spaced == nil {
		m.spaced = map[string][]*indexed{}
		for titles, tests := range m.index.linked {
			key := spacedForm(titles)
			m.spaced[key] = append(m.spaced[key], tests...)
		}
	}
	return m.spaced
}

// fileOf finds the one repository file a test case is about. When there is none
// or it cannot be told, the linked tests with its titles get the reason.
func (m *matcher) fileOf(r reported, linked []*indexed) (string, bool) {
	if r.file == "" {
		m.readOthers()
		files := m.index.files[r.titles]
		if len(files) == 1 {
			return files[0], true
		}
		for _, t := range linked {
			other := firstOther(files, t.where.Path)
			m.unusable(t, fmt.Sprintf("%s has a test with the same titles and the report does not name files; rename one of them or use Node 24.11.1 or later",
				m.index.byFile[other][r.titles].where))
		}
		return "", false
	}

	to := m.target(r.file)
	if to.unlisted {
		for _, t := range linked {
			m.unusable(t, fmt.Sprintf("the path %q in the report can mean several files, and a folder of the repository could not be listed; use a report with absolute paths", r.file))
		}
		return "", false
	}
	if len(to.candidates) > 0 {
		if to.readable {
			var with []string
			for _, c := range to.candidates {
				if m.index.byFile[c][r.titles] != nil {
					with = append(with, c)
				}
			}
			if len(with) == 1 {
				return with[0], true
			}
		}
		for _, t := range linked {
			if contains(to.candidates, t.where.Path) {
				m.unusable(t, fmt.Sprintf("the path %q in the report can mean %s or %s; use a report with absolute paths or give the tests different titles",
					r.file, to.candidates[0], to.candidates[1]))
			}
		}
		return "", false
	}
	if m.audited[to.file] {
		return to.file, true
	}
	name := to.file
	if name == "" {
		name = r.file
	}
	name = lineBreaks.Replace(name)
	for _, t := range linked {
		m.unusable(t, "the report names "+name+", which is not read as a test file; if it was compiled from this test, compile with source maps and run Node with --enable-source-maps")
	}
	return "", false
}

// target finds what a reported path means, once per path.
func (m *matcher) target(file string) target {
	to, ok := m.targets[file]
	if !ok {
		to = m.resolve(file)
		m.targets[file] = to
	}
	return to
}

func (m *matcher) resolve(file string) target {
	if rel, ok := inside(m.root, file); ok {
		return target{file: rel}
	}
	if !m.listAll() {
		return target{unlisted: true}
	}
	var found []string
	if isAbs(file) {
		for _, rel := range m.all {
			if strings.HasSuffix(file, "/"+rel) {
				found = append(found, rel)
			}
		}
	} else {
		name := path.Clean(file)
		for strings.HasPrefix(name, "../") {
			name = name[len("../"):]
		}
		for _, rel := range m.all {
			if rel == name || strings.HasSuffix(rel, "/"+name) {
				found = append(found, rel)
			}
		}
	}
	switch len(found) {
	case 0:
		return target{}
	case 1:
		return target{file: found[0]}
	}
	to := target{candidates: found, readable: true}
	for _, rel := range found {
		if !m.readable(rel) {
			to.readable = false
		}
	}
	return to
}

func isAbs(p string) bool { return strings.HasPrefix(p, "/") || len(p) > 2 && p[1:3] == ":/" }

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

// unusable records why a result of a linked test was not used.
func (m *matcher) unusable(t *indexed, why string) {
	if m.reasons[t.name] == nil {
		m.reasons[t.name] = map[string]bool{}
	}
	m.reasons[t.name][fmt.Sprintf("Result of %q (%s) not used: %s.", t.name, t.linkedAt, why)] = true
}

// unused lists why linked tests have no passing evidence, sorted by test and
// sentence. Tests whose results simply failed or were skipped have no reason.
func (m *matcher) unused(known bool) []core.UnusedResult {
	marks := map[string]mark{}
	for _, tests := range m.index.linked {
		for _, t := range tests {
			if t.mark != markNone {
				marks[t.name] = t.mark
			}
		}
	}
	var out []core.UnusedResult
	for _, t := range m.linked { // sorted by name
		for _, sentence := range m.why(t, marks[t.Name], known) {
			out = append(out, core.UnusedResult{Test: t.Name, Reason: sentence})
		}
	}
	return out
}

func (m *matcher) why(t core.Test, marked mark, known bool) []string {
	// The mark is in the source: it is the reason whatever the reports say.
	switch marked {
	case markTodo:
		return []string{fmt.Sprintf("Test %q (%s) is marked as to-do, so it proves nothing; remove the mark when it is written.", t.Name, t.Where)}
	case markFails:
		return []string{fmt.Sprintf("Test %q (%s) is marked as expected to fail, so it proves nothing; remove the mark when it passes.", t.Name, t.Where)}
	}
	if got := m.outcomes[t.Name]; len(got) > 0 {
		if len(got) == 2 && got[core.OutcomePassed] && got[core.OutcomeSkipped] {
			return []string{fmt.Sprintf("Test %q (%s) passed in one run and was skipped in another; it must pass in every run that reports it.", t.Name, t.Where)}
		}
		return nil
	}
	if len(m.reasons[t.Name]) == 0 {
		if !known {
			return []string{"No report has results of JavaScript or TypeScript tests; run them with the JUnit report settings that Aprumo documents for the test runner."}
		}
		return []string{fmt.Sprintf("No result of %q (%s) was found in any report; run the tests again, with the report settings that Aprumo documents for the test runner.", t.Name, t.Where)}
	}
	var sentences []string
	for sentence := range m.reasons[t.Name] {
		sentences = append(sentences, sentence)
	}
	sort.Strings(sentences)
	return sentences
}

// firstOther returns the first file in path order that is not own.
func firstOther(files []string, own string) string {
	first := ""
	for _, f := range files {
		if f != own && (first == "" || f < first) {
			first = f
		}
	}
	return first
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

// listAll lists every JavaScript and TypeScript file by name, once. Excluded
// files are listed too: a report may be about them. They are never read. It
// returns false when a folder cannot be listed.
func (s *Source) listAll() bool {
	if s.all != nil {
		return !s.unlisted
	}
	s.all = []string{}
	err := core.Walk{Root: s.Root, SkipDir: isHidden}.Files(func(rel string) error {
		if extensions[path.Ext(rel)] {
			s.all = append(s.all, rel)
		}
		return nil
	})
	sort.Strings(s.all)
	s.unlisted = err != nil
	return !s.unlisted
}

// readable reports whether the tests of a file are known, reading it if needed.
func (s *Source) readable(rel string) bool {
	if _, ok := s.others[rel]; ok {
		s.readOther(rel)
	} else if !s.audited[rel] {
		return false // excluded
	}
	return !s.unparsed[rel]
}

// readOthers adds the tests of every file that is not a test file to the index.
// A report without file names may be about them.
func (s *Source) readOthers() {
	for rel := range s.others {
		s.readOther(rel)
	}
	sort.Strings(s.inputs)
}

// readOther adds the tests of one such file to the index, once. Its links do not
// count, and neither do its errors: they only leave its tests unknown.
func (s *Source) readOther(rel string) {
	if s.others[rel] {
		return
	}
	s.others[rel] = true
	calls, err := s.read(rel)
	if err != nil {
		s.unparsed[rel] = true
		return
	}
	for _, c := range calls {
		if c.kind != kindGroup && c.fixed {
			s.index.add(rel, c)
		}
	}
}
