package javascript

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/rafaelltlins/aprumo/internal/core"
)

// repo writes files (path -> content) to a temporary repository.
func repo(t *testing.T, files map[string]string) *Source {
	t.Helper()
	root := t.TempDir()
	for rel, content := range files {
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return New(root)
}

func names(t *testing.T, s *Source) []string {
	t.Helper()
	tests, err := s.Tests()
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, test := range tests {
		out = append(out, test.Name)
	}
	return out
}

const linkedTest = "test('[001/FR-001] a', f)"

// Spec: 004/FR-001
func TestSourceDefaultFiles(t *testing.T) {
	files := map[string]string{}
	var want []string
	for _, rel := range []string{ // in lexical order
		"__tests__/deep/util.js", "a.spec.js", "a.test.cjs", "a.test.cts", "a.test.js", "a.test.jsx",
		"a.test.mjs", "a.test.mts", "a.test.ts", "a.test.tsx", "dist/a.test.js", "src/b.spec.tsx",
	} {
		files[rel] = linkedTest
		want = append(want, rel)
	}
	for _, rel := range []string{
		"a.js", "test.js", "atest.js", "a.test.json", "a.test.vue", "src/a.tests.js", "tests/a.mjs", "a.test.d/x.js",
		"node_modules/x/a.test.js", "bin/a.test.js", "obj/a.test.js", ".cache/a.test.js", "src/.old/a.test.js",
		"skip/a.test.js",
	} {
		files[rel] = linkedTest
	}
	s := repo(t, files)
	s.Exclude, _ = core.NewExclusion([]string{"skip"})
	var wantNames []string
	for _, rel := range want {
		wantNames = append(wantNames, rel+" > [001/FR-001] a")
	}
	if got := names(t, s); !reflect.DeepEqual(got, wantNames) {
		t.Errorf("tests =\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(wantNames, "\n"))
	}
	if got := s.InputFiles(); !reflect.DeepEqual(got, want) {
		t.Errorf("InputFiles = %v, want %v", got, want)
	}

	// Names have an exact case on every system.
	s = repo(t, map[string]string{"a.TEST.js": linkedTest, "b.test.JS": linkedTest, "__TESTS__/c.js": linkedTest})
	if got := names(t, s); got != nil {
		t.Errorf("tests = %v, want none", got)
	}
}

// Spec: 004/FR-008
func TestSourceIdentities(t *testing.T) {
	s := repo(t, map[string]string{
		"b.test.js": "describe('g', () => { it('[001/FR-001] two\\nlines', f) })\nit('unlinked', f)",
		"a.test.js": "// Spec: 001/FR-002\ntest('same', f)\ntest('same', f)\n// Spec: 001/FR-001\ntest('same', f)",
	})
	got, err := s.Tests()
	if err != nil {
		t.Fatal(err)
	}
	at := func(p string, line int) core.Location { return core.Location{Path: p, Line: line} }
	want := []core.Test{
		{Name: "a.test.js > same", Where: at("a.test.js", 2), Links: []core.Link{
			{Raw: "001/FR-001", Key: "001/FR-001", Where: at("a.test.js", 4)},
			{Raw: "001/FR-002", Key: "001/FR-002", Where: at("a.test.js", 1)},
		}},
		{Name: "b.test.js > g > [001/FR-001] two lines", Where: at("b.test.js", 1), Links: []core.Link{
			{Raw: "001/FR-001", Key: "001/FR-001", Where: at("b.test.js", 1)},
		}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("tests =\n%+v\nwant\n%+v", got, want)
	}
}

// Spec: 004/FR-020
func TestSourceErrorNamesFileAndLine(t *testing.T) {
	s := repo(t, map[string]string{"src/a.test.js": "\n// Spec: 001/FR-003\ntest('[001/FR-004] a', f)"})
	if _, err := s.Tests(); err == nil || !strings.HasPrefix(err.Error(), "src/a.test.js:3: the comment links to") {
		t.Errorf("error = %v", err)
	}
}

// Spec: 004/FR-015
func TestSourceFilesThatCannotBeParsed(t *testing.T) {
	const good = linkedTest
	// Without link text the file is skipped, whatever is wrong with it.
	for name, src := range map[string]string{
		"unterminated string":   "test('a, f)\n",
		"unbalanced bracket":    "test('a', f",
		"merge conflict":        "<<<<<<< ours\ntest('a', f)\n=======\n",
		"prose after Spec":      "// Spec: see the RFC\ntest('a', f",
		"brackets with text":    "// [slow] [EN/FR] [1/2]\ntest('a', f",
		"deeper than 1,000":     strings.Repeat("(", 1001) + strings.Repeat(")", 1001),
		"not JavaScript at all": "\x00\x01\xff`",
	} {
		s := repo(t, map[string]string{"a.test.js": src, "b.test.js": good})
		if got := names(t, s); !reflect.DeepEqual(got, []string{"b.test.js > [001/FR-001] a"}) {
			t.Errorf("%s: tests = %v", name, got)
		}
	}
	// With link text of any kind it stops the audit and says what was wrong.
	for name, src := range map[string]string{
		"comment":                 "\n// Spec: 001/FR-001\ntest('a', f",
		"comment close to a link": "\n// Spec: 003\ntest('a', f",
		"wrong case":              "\n// spec: 001/FR-001\ntest('a', f",
		"title":                   "\n\ntest('[001/FR-001] a', f",
		"title close to a link":   "\n\ntest('[FR-1] a', f",
		"inside a string":         "\nx = \"// Spec: 001/FR-001\"\ntest('a', f",
	} {
		s := repo(t, map[string]string{"a.test.js": src, "b.test.js": good})
		if _, err := s.Tests(); err == nil || err.Error() != "a.test.js:3: '(' is never closed" {
			t.Errorf("%s: error = %v", name, err)
		}
	}
}

// Spec: 004/FR-015
func TestSourceUnlinkedTestsNeverFail(t *testing.T) {
	s := repo(t, map[string]string{
		"a.test.js": "describe(name, () => { for (const x of y) it(`does ${x}`, f) })\n" +
			"test.each([1])('adds %i', f)\n// Spec: see the RFC\ntest(title, f)\ntest(f)\ntest('a', t => { t.test(x, f) })",
		"flow.test.js": "// @flow\nimport type { A } from './a';\ntype B = {| a: ?number, ...A |};\nconst c = (x: any);\ntest('a', () => { (c: B); });",
		"b.test.tsx":   "const x = <T,>(a: T) => a;\nit('renders', () => { render(<Row<string> a={x('b')}>it's</Row>); });",
	})
	if got := names(t, s); got != nil {
		t.Errorf("tests = %v, want none", got)
	}
}

// Spec: 004/FR-019
func TestSourceReportsTheFirstError(t *testing.T) {
	files := map[string]string{
		"a/b.test.js":   "\n\n// Spec: 001/FR-001\ntest(x, f)\n// Spec: 001/FR-001\ndescribe('a', f)",
		"a.test.js":     "test('a', f)",
		"a/c.test.js":   "// Spec: 001/FR-001\ntest('a', f",
		"z/a.test.js":   "// Spec: 001/FR-001\nx()",
		"a-b/z.test.js": linkedTest,
	}
	for i := 0; i < 5; i++ {
		_, err := repo(t, files).Tests()
		if err == nil || !strings.HasPrefix(err.Error(), "a/b.test.js:4: a linked test needs a fixed title") {
			t.Fatalf("error = %v", err)
		}
	}
	files["a-b/z.test.js"] = "\n// Spec: 001/FR-001\nx()"
	if _, err := repo(t, files).Tests(); err == nil || !strings.HasPrefix(err.Error(), "a-b/z.test.js:2: ") {
		t.Errorf("error = %v", err)
	}
}

// Spec: 004/FR-017
func TestSourceConfiguredFiles(t *testing.T) {
	s := repo(t, map[string]string{
		"web/a.mjs": linkedTest, "web/deep/b.ts": linkedTest, "web/c.vue": linkedTest, "web/skip/d.mjs": linkedTest,
		"web/node_modules/e.mjs": linkedTest, "web/.old/f.mjs": linkedTest, "a.test.js": linkedTest, "__tests__/g.js": linkedTest,
	})
	s.Exclude, _ = core.NewExclusion([]string{"web/skip"})
	s.Files = []string{"web/**", "nothing/*.js"}
	want := []string{"web/a.mjs > [001/FR-001] a", "web/deep/b.ts > [001/FR-001] a"}
	if got := names(t, s); !reflect.DeepEqual(got, want) {
		t.Errorf("tests = %v, want %v", got, want)
	}
	// Repeated titles are also looked for in files that are not selected.
	s.Files = []string{"web/a.mjs"}
	expect(t, "repeated titles", match(t, s, entriesOf(t, nodeCase("[001/FR-001] a"), s.Root)))
	s.Files = []string{"nothing/*.js"}
	if got := names(t, s); got != nil {
		t.Errorf("tests = %v, want none", got)
	}
	s.Files = []string{}
	if got := names(t, s); got != nil || s.InputFiles() != nil {
		t.Errorf("an empty list gives tests %v and reads %v", got, s.InputFiles())
	}
}
