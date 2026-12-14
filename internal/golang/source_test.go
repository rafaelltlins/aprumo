package golang

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/rafaelltlins/aprumo/internal/core"
)

type testRow struct {
	Name  string
	Links []string
	Where string
}

func testRows(tests []core.Test) []testRow {
	var out []testRow
	for _, t := range tests {
		var links []string
		for _, l := range t.Links {
			links = append(links, l.Raw)
		}
		out = append(out, testRow{t.Name, links, t.Where.Path})
	}
	return out
}

// Spec: 002/FR-004
// Spec: 002/FR-005
func TestSourceIdentities(t *testing.T) {
	s := New(filepath.Join("testdata", "repo"))
	tests, err := s.Tests()
	if err != nil {
		t.Fatal(err)
	}
	want := []testRow{
		{"example.com/app.TestRoot", []string{"001/FR-005"}, "app/root_test.go"},
		// The external test package shares the identity; its function with the same name is merged.
		{"example.com/app/name.TestExternal", []string{"001/FR-004"}, "app/name/name_ext_test.go"},
		{"example.com/app/name.TestRejectsEmpty", []string{"001/FR-001"}, "app/name/name_test.go"},
		{"example.com/app/name.TestShared", []string{"001/FR-002", "001/FR-003"}, "app/name/name_ext_test.go"},
		// A nested module uses its own (quoted) module path.
		{"example.com/nested/inner.TestNested", []string{"001/FR-006"}, "app/nested/inner/inner_test.go"},
	}
	if got := testRows(tests); !reflect.DeepEqual(got, want) {
		t.Errorf("tests =\n%v\nwant\n%v", got, want)
	}

	wantInputs := []string{
		"app/go.mod", "app/name/name_ext_test.go", "app/name/name_test.go", "app/root_test.go",
		"app/nested/go.mod", "app/nested/inner/inner_test.go",
	}
	if got := s.InputFiles(); !reflect.DeepEqual(got, wantInputs) {
		t.Errorf("InputFiles = %v, want %v", got, wantInputs)
	}
}

// Spec: 002/FR-005
func TestSourceSelectedModules(t *testing.T) {
	s := &Source{Root: filepath.Join("testdata", "repo"), Modules: []string{"app/nested/go.mod"}}
	tests, err := s.Tests()
	if err != nil {
		t.Fatal(err)
	}
	if got := testRows(tests); len(got) != 1 || got[0].Name != "example.com/nested/inner.TestNested" {
		t.Errorf("tests = %v, want only the nested module's test", got)
	}
	none := &Source{Root: filepath.Join("testdata", "repo"), Modules: []string{}}
	if tests, err := none.Tests(); err != nil || len(tests) != 0 {
		t.Errorf("empty module list = %v, %v; want no tests", tests, err)
	}
}

// Spec: 002/FR-005
func TestFindModules(t *testing.T) {
	got, err := FindModules(filepath.Join("testdata", "repo"), core.Exclusion{})
	if err != nil {
		t.Fatal(err)
	}
	// testdata/mod/go.mod is inside a directory the go tool ignores.
	if want := []string{"app/go.mod", "app/nested/go.mod"}; !reflect.DeepEqual(got, want) {
		t.Errorf("FindModules = %v, want %v", got, want)
	}
}

// Spec: 002/FR-004
// Spec: 002/FR-013
func TestParseModule(t *testing.T) {
	tests := []struct {
		content, want string
	}{
		{"module example.com/app\n", "example.com/app"},
		{"// comment\nmodule example.com/app // trailing\n\ngo 1.22\n", "example.com/app"},
		{"module \"example.com/quoted\"\n", "example.com/quoted"},
		{"module `example.com/raw`\n", "example.com/raw"},
		{"go 1.22\nmodule\texample.com/tab\n", "example.com/tab"},
	}
	for _, tc := range tests {
		m, err := parseModule("sub/go.mod", tc.content)
		if err != nil || m.Path != tc.want || m.Dir != "sub" || m.File != "sub/go.mod" {
			t.Errorf("parseModule(%q) = %+v, %v; want path %q", tc.content, m, err, tc.want)
		}
	}
	for _, bad := range []string{"", "go 1.22\n", "// module example.com/commented\n", "modules x\n"} {
		if _, err := parseModule("sub/go.mod", bad); err == nil || !strings.HasPrefix(err.Error(), "sub/go.mod: ") {
			t.Errorf("parseModule(%q) err = %v, want sub/go.mod: …", bad, err)
		}
	}
	if got := (Module{Path: "example.com/app", Dir: "."}).importPath("a/b"); got != "example.com/app/a/b" {
		t.Errorf("importPath = %q", got)
	}
	if got := (Module{Path: "example.com/app", Dir: "."}).importPath("."); got != "example.com/app" {
		t.Errorf("importPath(.) = %q", got)
	}
}

// Spec: 002/FR-013
func TestSourceErrors(t *testing.T) {
	root := t.TempDir()
	write := func(rel, content string) {
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("go.mod", "go 1.22\n")
	if _, err := New(root).Tests(); err == nil || err.Error() != "go.mod: no module directive" {
		t.Errorf("err = %v, want go.mod: no module directive", err)
	}
	write("go.mod", "module example.com/x\n")
	write("a/broken_test.go", "package a\n\nfunc TestX(\n")
	if _, err := New(root).Tests(); err == nil || !strings.HasPrefix(err.Error(), "a/broken_test.go:3:13: ") {
		t.Errorf("err = %v, want a/broken_test.go:3:13: …", err)
	}
}

// Spec: 002/FR-011
func TestSourceExclude(t *testing.T) {
	ex, err := core.NewExclusion([]string{"app/nested", "app/name/name_ext_test.go"})
	if err != nil {
		t.Fatal(err)
	}
	s := &Source{Root: filepath.Join("testdata", "repo"), Exclude: ex}
	tests, err := s.Tests()
	if err != nil {
		t.Fatal(err)
	}
	want := []testRow{
		{"example.com/app.TestRoot", []string{"001/FR-005"}, "app/root_test.go"},
		{"example.com/app/name.TestRejectsEmpty", []string{"001/FR-001"}, "app/name/name_test.go"},
		{"example.com/app/name.TestShared", []string{"001/FR-002"}, "app/name/name_test.go"},
	}
	if got := testRows(tests); !reflect.DeepEqual(got, want) {
		t.Errorf("tests =\n%v\nwant\n%v", got, want)
	}
}

// Spec: 002/FR-010
func TestMatchModules(t *testing.T) {
	root := filepath.Join("testdata", "repo")
	ex, err := core.NewExclusion([]string{"app/nested"})
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		globs   []string
		exclude core.Exclusion
		want    []string
	}{
		{[]string{"app/go.mod"}, core.Exclusion{}, []string{"app/go.mod"}},
		{[]string{"**/go.mod"}, core.Exclusion{}, []string{"app/go.mod", "app/nested/go.mod"}},
		// Exclusion wins over a glob that selects the module.
		{[]string{"**/go.mod"}, ex, []string{"app/go.mod"}},
		// A go.mod inside testdata never matches.
		{[]string{"app/testdata/**"}, core.Exclusion{}, []string{}},
	}
	for _, tc := range tests {
		got, err := MatchModules(root, tc.globs, tc.exclude)
		if err != nil || !reflect.DeepEqual(got, tc.want) {
			t.Errorf("MatchModules(%v) = %v, %v; want %v", tc.globs, got, err, tc.want)
		}
	}
}
