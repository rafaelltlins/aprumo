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
