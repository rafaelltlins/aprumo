package javascript

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/rafaelltlins/aprumo/internal/core"
	"github.com/rafaelltlins/aprumo/internal/results/junit"
)

// entriesOf reads a report; root replaces the "/repo" of its paths.
func entriesOf(t *testing.T, xml, root string) []core.ReportEntry {
	t.Helper()
	_, entries, err := junit.Read("r.xml", strings.NewReader(xml))
	if err != nil {
		t.Fatal(err)
	}
	for i := range entries {
		if rest, ok := strings.CutPrefix(entries[i].File, "/repo/"); ok {
			entries[i].File = filepath.Join(root, filepath.FromSlash(rest))
		}
	}
	return entries
}

// match returns "<test>: <outcomes>" lines.
func match(t *testing.T, s *Source, entries []core.ReportEntry) []string {
	t.Helper()
	if _, err := s.Tests(); err != nil {
		t.Fatal(err)
	}
	results, _ := s.Match(entries)
	var out []string
	for i, r := range results {
		if i > 0 && results[i-1].Name == r.Name {
			out[len(out)-1] += " " + string(r.Outcome)
			continue
		}
		out = append(out, r.Name+": "+string(r.Outcome))
	}
	return out
}

func expect(t *testing.T, name string, got []string, want ...string) {
	t.Helper()
	if len(got) == 0 && len(want) == 0 {
		return
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%s:\n got %s\nwant %s", name, strings.Join(got, "\n     "), strings.Join(want, "\n     "))
	}
}

// linkEveryTest puts a link above every test and it call of an invented source.
func linkEveryTest(src string) string {
	var out []string
	for _, line := range strings.Split(src, "\n") {
		if code := strings.TrimSpace(line); strings.HasPrefix(code, "it(") || strings.HasPrefix(code, "test(") || strings.HasPrefix(code, "it.") {
			out = append(out, "// Spec: 001/FR-001")
		}
		out = append(out, line)
	}
	return strings.Join(out, "\n")
}

func readFile(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "reports", filepath.FromSlash(name)))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// Spec: 004/FR-009
// Spec: 004/FR-010
// Spec: 004/FR-011
// Spec: 004/FR-013
func TestMatchNodeReports(t *testing.T) {
	for version, namesFile := range map[string]bool{"20.20.2": false, "22.24.0": false, "24.11.1": true, "24.24.0": true, "26.15.1": true} {
		s := repo(t, map[string]string{
			"tests/orders.test.mjs": linkEveryTest(readFile(t, "source/node/tests/orders.test.mjs")),
			"tests/other.test.mjs":  linkEveryTest(readFile(t, "source/node/tests/other.test.mjs")),
		})
		const o = "tests/orders.test.mjs > "
		want := []string{
			o + `orders > accepts "quoted" & 'single' <names>: passed`,
			o + "orders > fails on purpose: failed",
			o + "orders > line one line two: passed",
			o + "orders > skipped by option: skipped",
			o + "orders > totals (net/gross) > a > b keeps order: passed",
			o + "orders > totals (net/gross) > adds, then rounds: passed",
			// Tests marked as to-do or expected to fail give no result.
			// "parent with subtests" failed, but the report only shows its subtest.
			o + "preço válido: passed",
		}
		if namesFile {
			want = append(want, o+"same title: passed")
		}
		want = append(want, o+"skips itself: skipped")
		if namesFile {
			want = append(want, "tests/other.test.mjs > same title: passed")
		}
		got := match(t, s, entriesOf(t, readFile(t, "node-"+version+".xml"), s.Root))
		expect(t, "Node "+version, got, want...)
	}
}

func nodeCase(title string) string {
	return fmt.Sprintf(`<testsuites><testcase name=%q classname="test"/></testsuites>`, title)
}

// Spec: 004/FR-011
func TestMatchWithoutFileNeedsUniqueTitles(t *testing.T) {
	const linked = "// Spec: 001/FR-001\ntest('a', f)"
	report := func(s *Source) []core.ReportEntry { return entriesOf(t, nodeCase("a"), s.Root) }
	for name, c := range map[string]struct {
		file, src string
		used      bool
	}{
		"only one":                          {"b.test.js", "test('b', f)", true},
		"another test file":                 {"b.test.js", "test('a', f)", false},
		"a file with another name":          {"checks.mjs", "test('a', f)", false},
		"a subtest with the same titles":    {"b.test.js", "test('x', t => { t.test('y', f) }); test('a', f)", false},
		"a group with the same title":       {"b.test.js", "describe('a', f)", true},
		"a file that is never searched":     {"node_modules/x/b.test.js", "test('a', f)", true},
		"a file that cannot be parsed":      {"checks.mjs", "test('a', f) `", true},
		"a title built at run time":         {"b.test.js", "test(`${x}`, f)", true},
		"an excluded file, a known limit":   {"skip/b.test.js", "test('a', f)", true},
		"other extensions do not take part": {"b.test.vue", "test('a', f)", true},
	} {
		s := repo(t, map[string]string{"a.test.js": linked, c.file: c.src})
		s.Exclude, _ = core.NewExclusion([]string{"skip"})
		var want []string
		if c.used {
			want = []string{"a.test.js > a: passed"}
		}
		expect(t, name, match(t, s, report(s)), want...)
	}

	// The extra files are inputs of the audit once they are read.
	s := repo(t, map[string]string{"a.test.js": linked, "checks.mjs": ""})
	match(t, s, nil)
	expect(t, "inputs without a report", s.InputFiles(), "a.test.js")
	match(t, s, report(s))
	expect(t, "inputs with a report", s.InputFiles(), "a.test.js", "checks.mjs")

	// Without links nothing is read or used.
	s = repo(t, map[string]string{"a.test.js": "test('a', f)", "checks.mjs": ""})
	expect(t, "no links", match(t, s, report(s)))
	expect(t, "inputs without links", s.InputFiles(), "a.test.js")
}

// Spec: 004/FR-011
func TestMatchAbsolutePaths(t *testing.T) {
	report := func(file string) string {
		return fmt.Sprintf(`<testsuites><testcase name="a" classname="test" file=%q/></testsuites>`, file)
	}
	files := map[string]string{
		"x/a.test.js": "// Spec: 001/FR-001\ntest('a', f)",
		"y/a.test.js": "// Spec: 001/FR-001\ntest('a', f)",
	}
	s := repo(t, files)
	expect(t, "native path", match(t, s, entriesOf(t, report("/repo/x/a.test.js"), s.Root)), "x/a.test.js > a: passed")
	expect(t, "file without tests", match(t, s, entriesOf(t, report("/repo/z/a.test.js"), s.Root)))

	for _, c := range []struct {
		root, file, want string
	}{
		{"/repo", "/repo/x/a.js", "x/a.js"},
		{"/repo/", "/repo/x/a.js", "x/a.js"},
		{"D:/repo", "d:/repo/x/a.js", "x/a.js"},
		{"d:/repo", "D:/repo/x/a.js", "x/a.js"},
		{"D:/repo", "D:/Repo/x/a.js", ""},
		{"/repo", "/repository/a.js", ""},
		{"/repo", "x/a.js", ""},
	} {
		if got, _ := inside(c.root, c.file); got != c.want {
			t.Errorf("inside(%q, %q) = %q, want %q", c.root, c.file, got, c.want)
		}
	}
}

// Spec: 004/FR-012
// Spec: 004/FR-013
func TestMatchRepeatedAndHiddenResults(t *testing.T) {
	s := repo(t, map[string]string{"a.test.js": "// Spec: 001/FR-001\ntest('a', t => { t.test('b', f) })"})
	hidden := `<testsuites><testsuite name="a" failures="0"><testcase name="b" classname="test"/></testsuite></testsuites>`
	expect(t, "only subtests shown", match(t, s, entriesOf(t, hidden, s.Root)))

	// Every usable result counts: a failure in one of them is a failure.
	failed := `<testsuites><testcase name="a" classname="test"><failure/></testcase></testsuites>`
	entries := append(entriesOf(t, nodeCase("a"), s.Root), entriesOf(t, failed, s.Root)...)
	entries = append(entries, entriesOf(t, hidden, s.Root)...)
	got := match(t, s, entries)
	expect(t, "repeated", got, "a.test.js > a: passed failed")
	results, _ := s.Match(entries)
	if core.AggregateOutcomes(results)["a.test.js > a"] {
		t.Error("a test with a failed result counts as passed")
	}
}

// Spec: 004/FR-009
func TestMatchIgnoresOtherReports(t *testing.T) {
	s := repo(t, map[string]string{"a.test.js": "// Spec: 001/FR-001\ntest('a', f)"})
	for name, xml := range map[string]string{
		".NET logger, root without attributes": `<testsuites><testsuite name="App.dll"><testcase name="a" classname="App.Tests"/></testsuite></testsuites>`,
		"gotestsum":                            `<testsuites tests="1"><testsuite name="pkg"><testcase name="a" classname="pkg"/></testsuite></testsuites>`,
		"root with attributes":                 `<testsuites name="x"><testcase name="a" classname="test"/></testsuites>`,
	} {
		expect(t, name, match(t, s, entriesOf(t, xml, s.Root)))
	}
}

// reasons returns the unused results as "<test>: <sentence>" lines.
func reasons(t *testing.T, s *Source, entries []core.ReportEntry) []string {
	t.Helper()
	if _, err := s.Tests(); err != nil {
		t.Fatal(err)
	}
	_, unused := s.Match(entries)
	var out []string
	for _, u := range unused {
		out = append(out, u.Test+": "+u.Reason)
	}
	return out
}

func fileCase(title, file string) string {
	return fmt.Sprintf(`<testsuites><testcase name="%s" classname="test" file="%s"/></testsuites>`, title, file)
}

const linkedA = "// Spec: 001/FR-001\ntest('a', f)"

// Spec: 004/FR-011
// Spec: 004/FR-013
func TestMatchPathsThatCanMeanSeveralFiles(t *testing.T) {
	const pass = ": passed"
	for name, c := range map[string]struct {
		files map[string]string
		path  string
		want  []string
	}{
		"relative, one file":             {map[string]string{"p/src/a.test.js": linkedA}, "src/a.test.js", []string{"p/src/a.test.js > a" + pass}},
		"relative with backslashes":      {map[string]string{"p/src/a.test.js": linkedA}, `src\a.test.js`, []string{"p/src/a.test.js > a" + pass}},
		"relative to a neighbor folder":  {map[string]string{"p/src/a.test.js": linkedA}, "../src/a.test.js", []string{"p/src/a.test.js > a" + pass}},
		"part of a folder name":          {map[string]string{"p/mysrc/a.test.js": linkedA}, "src/a.test.js", nil},
		"another machine":                {map[string]string{"src/a.test.js": linkedA}, "/ci/work/src/a.test.js", []string{"src/a.test.js > a" + pass}},
		"another Windows machine":        {map[string]string{"src/a.test.js": linkedA}, `E:\ci\src\a.test.js`, []string{"src/a.test.js > a" + pass}},
		"another machine, two files":     {map[string]string{"src/a.test.js": linkedA, "p/src/a.test.js": linkedA}, "/ci/p/src/a.test.js", nil},
		"titles decide":                  {map[string]string{"p/a.test.js": linkedA, "q/a.test.js": "test('b', f)"}, "a.test.js", []string{"p/a.test.js > a" + pass}},
		"both have the titles":           {map[string]string{"p/a.test.js": linkedA, "q/a.test.js": "test('a', f)"}, "a.test.js", nil},
		"an exact path is not preferred": {map[string]string{"a.test.js": linkedA, "q/a.test.js": "test('a', f)"}, "a.test.js", nil},
		"exact, and titles decide":       {map[string]string{"a.test.js": "test('b', f)", "q/a.test.js": linkedA}, "a.test.js", []string{"q/a.test.js > a" + pass}},
		"excluded candidate":             {map[string]string{"p/a.test.js": linkedA, "skip/a.test.js": "test('b', f)"}, "a.test.js", nil},
		"candidate that cannot be read":  {map[string]string{"p/a.test.js": linkedA, "q/a.test.js": "test('b', f"}, "a.test.js", nil},
		"never searched folder":          {map[string]string{"p/a.test.js": linkedA, "node_modules/a.test.js": "test('a', f)"}, "a.test.js", []string{"p/a.test.js > a" + pass}},
		"file under another name":        {map[string]string{"__tests__/a.js": linkedA, "lib/a.js": "test('b', f)"}, "a.js", []string{"__tests__/a.js > a" + pass}},
		"same, with the titles in both":  {map[string]string{"__tests__/a.js": linkedA, "lib/a.js": "test('a', f)"}, "a.js", nil},
	} {
		s := repo(t, c.files)
		s.Exclude, _ = core.NewExclusion([]string{"skip"})
		entries := entriesOf(t, fileCase("a", c.path), s.Root)
		expect(t, name, match(t, s, entries), c.want...)
		if got := reasons(t, s, entries); (len(got) == 0) != (len(c.want) > 0) {
			t.Errorf("%s: reasons %v", name, got)
		}
	}
}

// Spec: 004/FR-013
// Spec: 004/FR-014
func TestMatchReasons(t *testing.T) {
	const (
		of     = `a.test.js > a: Result of "a.test.js > a" (a.test.js:2) not used: `
		noFile = "has a test with the same titles and the report does not name files; rename one of them or use Node 24.11.1 or later."
		notOne = ", which is not read as a test file; if it was compiled from this test, compile with source maps and run Node with --enable-source-maps."
		hidden = "the report shows only its subtests, not its own outcome; use a group of tests, each with its own link."
		none   = "No report has results of JavaScript or TypeScript tests; run them with the JUnit report settings that Aprumo documents for the test runner."
	)
	parent := `<testsuites><testsuite name="a"><testcase name="s" classname="test"%s/></testsuite></testsuites>`
	for _, c := range []struct {
		name  string
		files map[string]string
		xml   string
		want  []string
	}{
		{"passed", nil, nodeCase("a"), nil},
		{"failed", nil, `<testsuites><testcase name="a" classname="test"><failure/></testcase></testsuites>`, nil},
		{"repeated titles", map[string]string{"c.test.js": "test('a', f)", "b.mjs": "\ntest('a', f)"}, nodeCase("a"), []string{of + "b.mjs:2 " + noFile}},
		{"ambiguous file", map[string]string{"q/a.test.js": "test('a', f)", "r/a.test.js": ""}, fileCase("a", "a.test.js"),
			[]string{of + `the path "a.test.js" in the report can mean a.test.js or q/a.test.js; use a report with absolute paths or give the tests different titles.`}},
		{"compiled file", nil, fileCase("a", "/repo/dist/a.test.js"), []string{of + "the report names dist/a.test.js" + notOne}},
		{"file outside the repository", nil, fileCase("a", "/x/b.js"), []string{of + "the report names /x/b.js" + notOne}},
		{"file with another name", map[string]string{"b.mjs": "test('a', f)"}, fileCase("a", "/repo/b.mjs"), []string{of + "the report names b.mjs" + notOne}},
		{"another test file has it too", map[string]string{"b.test.js": "test('a', f)"}, fileCase("a", "/repo/b.test.js"),
			[]string{`a.test.js > a: No result of "a.test.js > a" (a.test.js:2) was found in any report; run the tests again, with the report settings that Aprumo documents for the test runner.`}},
		{"hidden by subtests", nil, fmt.Sprintf(parent, ""), []string{of + hidden}},
		{"hidden by subtests, with a file", nil, fmt.Sprintf(parent, ` file="/repo/a.test.js"`), []string{of + hidden}},
		{"no result", nil, nodeCase("b"), []string{`a.test.js > a: No result of "a.test.js > a" (a.test.js:2) was found in any report; run the tests again, with the report settings that Aprumo documents for the test runner.`}},
		{"another file's group", nil, fmt.Sprintf(parent, ` file="/repo/b.test.js"`), []string{`a.test.js > a: No result of "a.test.js > a" (a.test.js:2) was found in any report; run the tests again, with the report settings that Aprumo documents for the test runner.`}},
		{"no JavaScript results", map[string]string{"b.test.js": "test('[001/FR-001] b', f)"}, `<testsuites><testsuite name="a"><testcase name="s" classname="App.Tests"/></testsuite></testsuites>`,
			[]string{"a.test.js > a: " + none, "b.test.js > [001/FR-001] b: " + none}},
	} {
		files := map[string]string{"a.test.js": linkedA}
		for k, v := range c.files {
			files[k] = v
		}
		s := repo(t, files)
		expect(t, c.name, reasons(t, s, entriesOf(t, c.xml, s.Root)), c.want...)
	}

	// Several reasons for one test, sorted; a usable result makes them pointless.
	s := repo(t, map[string]string{"a.test.js": linkedA})
	entries := append(entriesOf(t, fileCase("a", "/repo/x.js"), s.Root), entriesOf(t, fmt.Sprintf(parent, ""), s.Root)...)
	entries = append(entries, entries...)
	expect(t, "two reasons", reasons(t, s, entries), of+"the report names x.js"+notOne, of+hidden)
	expect(t, "and a usable result", reasons(t, s, append(entries, entriesOf(t, nodeCase("a"), s.Root)...)))
}

// Spec: 004/FR-009
// Spec: 004/FR-010
// Spec: 004/FR-012
func TestMatchVitestAndJestReports(t *testing.T) {
	for _, c := range []struct{ report, folder, ext string }{
		{"vitest-3.2.7", "vitest", "ts"}, {"vitest-4.1.12", "vitest", "ts"}, {"vitest-5.1.2", "vitest", "ts"},
		{"jest-29.7.0", "jest", "js"}, {"jest-30.5.2", "jest", "js"},
	} {
		// The package is in a folder of the repository; reports are relative to it.
		o, p := "p/src/orders.test."+c.ext, "p/src/other.test."+c.ext
		s := repo(t, map[string]string{
			o: linkEveryTest(readFile(t, "source/"+c.folder+"/src/orders.test."+c.ext)),
			p: linkEveryTest(readFile(t, "source/"+c.folder+"/src/other.test."+c.ext)),
		})
		entries := entriesOf(t, readFile(t, c.report+".xml"), s.Root)
		expect(t, c.report, match(t, s, entries),
			o+` > orders > accepts "quoted" & 'single' <names>: passed`,
			o+" > orders > fails on purpose: failed",
			o+" > orders > line one line two: passed",
			o+" > orders > skipped: skipped",
			o+" > orders > totals (net/gross) > a > b keeps order: passed",
			o+" > orders > totals (net/gross) > adds, then rounds: passed",
			o+" > preço válido: passed",
			o+" > same title: passed",
			p+" > same title: passed",
		)
		got := reasons(t, s, entries)
		if len(got) != 2 || !strings.Contains(got[0], "is marked as expected to fail") || !strings.Contains(got[1], "is marked as to-do") {
			t.Errorf("%s: reasons %v", c.report, got)
		}
	}
}

// Spec: 004/FR-014
func TestMatchDefaultJestSettings(t *testing.T) {
	for _, version := range []string{"29.7.0", "30.5.2"} {
		s := repo(t, map[string]string{"src/orders.test.js": linkEveryTest(readFile(t, "source/jest/src/orders.test.js"))})
		entries := entriesOf(t, readFile(t, "jest-"+version+"-default.xml"), s.Root)
		expect(t, version, match(t, s, entries))
		got := reasons(t, s, entries)
		if len(got) != 10 {
			t.Errorf("%s: %d reasons, want one per test: %v", version, len(got), got)
		}
		for _, r := range got {
			if !strings.Contains(r, "jest-junit's default settings; set classNameTemplate") && !strings.Contains(r, "is marked as") {
				t.Errorf("%s: %s", version, r)
			}
		}
	}
}

// Spec: 004/FR-012
// Spec: 004/FR-014
func TestMatchMarkedAndPartlySkippedTests(t *testing.T) {
	const (
		file    = "a.test.js"
		todo    = `a.test.js > a: Test "a.test.js > a" (a.test.js:2) is marked as to-do, so it proves nothing; remove the mark when it is written.`
		fails   = `a.test.js > a: Test "a.test.js > a" (a.test.js:2) is marked as expected to fail, so it proves nothing; remove the mark when it passes.`
		partly  = `a.test.js > a: Test "a.test.js > a" (a.test.js:2) passed in one run and was skipped in another; it must pass in every run that reports it.`
		link    = "// Spec: 001/FR-001\n"
		skipped = `<testsuites><testcase name="a" classname="test"><skipped/></testcase></testsuites>`
		failed  = `<testsuites><testcase name="a" classname="test"><failure/></testcase></testsuites>`
	)
	pass := nodeCase("a")
	for _, c := range []struct {
		name, src string
		reports   []string
		want      string
	}{
		{"to-do that passes", link + "test.todo('a')", []string{pass}, todo},
		{"to-do without reports", link + "test.todo('a')", nil, todo},
		{"to-do in another report", link + "test.todo('a')", []string{nodeCase("b")}, todo},
		{"expected to fail", link + "test.fails('a', f)", []string{pass}, fails},
		{"expected to fail, reported as failed", link + "test('a', { expectFailure: true }, f)", []string{failed}, fails},
		{"one of two calls is marked", link + "test('a', f)\ntest.todo('a')", []string{pass}, todo},
		{"passed and skipped", link + "test('a', f)", []string{pass, skipped}, partly},
		{"skipped and passed", link + "test('a', f)", []string{skipped, pass, pass}, partly},
		{"passed, skipped and failed", link + "test('a', f)", []string{pass, skipped, failed}, ""},
		{"skipped", link + "test('a', f)", []string{skipped}, ""},
	} {
		s := repo(t, map[string]string{file: c.src})
		var entries []core.ReportEntry
		for _, xml := range c.reports {
			entries = append(entries, entriesOf(t, xml, s.Root)...)
		}
		if got := strings.Join(reasons(t, s, entries), "\n"); got != c.want {
			t.Errorf("%s:\n got %s\nwant %s", c.name, got, c.want)
		}
		results, _ := s.Match(entries)
		if core.AggregateOutcomes(results)["a.test.js > a"] {
			t.Errorf("%s: counts as passed", c.name)
		}
	}
}
