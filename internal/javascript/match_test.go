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
			o + "orders > expected to fail: " + map[bool]string{true: "passed", false: "failed"}[version >= "24.2" && version != "24.11.1"],
			o + "orders > fails on purpose: failed",
			o + "orders > line one line two: passed",
			o + "orders > skipped by option: skipped",
			o + "orders > to do by option: skipped",
			o + "orders > to do that fails: failed",
			o + "orders > totals (net/gross) > a > b keeps order: passed",
			o + "orders > totals (net/gross) > adds, then rounds: passed",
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
