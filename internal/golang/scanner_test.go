package golang

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func scanned(t *testing.T, src string) map[string][]string {
	t.Helper()
	tests, err := scanFile("x_test.go", src)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string][]string{}
	for _, ft := range tests {
		for _, l := range ft.Links {
			got[ft.Func] = append(got[ft.Func], l.Raw)
		}
	}
	return got
}

// Spec: 002/FR-001
func TestScanTestDetection(t *testing.T) {
	src := `package x

import (
	"testing"
	tt "testing"
)

// Spec: 001/FR-001
func Test(t *testing.T) {}

// Spec: 001/FR-001
func TestUpper(t *testing.T) {}

// Spec: 001/FR-001
func Test_underscore(t *testing.T) {}

// Spec: 001/FR-001
func Test1(t *testing.T) {}

// Spec: 001/FR-001
func TestÉcole(t *testing.T) {}

// Spec: 001/FR-001
func TestAlias(t *tt.T) {}

// Spec: 001/FR-001
func TestUnnamed(*testing.T) {}
`
	got := scanned(t, src)
	for _, name := range []string{"Test", "TestUpper", "Test_underscore", "Test1", "TestÉcole", "TestAlias", "TestUnnamed"} {
		if _, ok := got[name]; !ok {
			t.Errorf("%s is a test but was not found (got %v)", name, got)
		}
	}

	dot := "package x\n\nimport . \"testing\"\n\n// Spec: 001/FR-001\nfunc TestDot(t *T) {}\n"
	if _, ok := scanned(t, dot)["TestDot"]; !ok {
		t.Error("a test with a dot-imported testing package was not found")
	}
}

// Spec: 002/FR-001
// Spec: 002/FR-003
func TestScanNonTestsWithSpecAreErrors(t *testing.T) {
	head := "package x\n\nimport \"testing\"\n\n"
	tests := []struct {
		name, decl, what string
	}{
		{"lower-case after Test", "func Testlower(t *testing.T) {}", "Testlower"},
		{"helper", "func helper(t *testing.T) {}", "helper"},
		{"TestMain", "func TestMain(m *testing.M) {}", "TestMain"},
		{"benchmark", "func BenchmarkX(b *testing.B) {}", "BenchmarkX"},
		{"fuzz target", "func FuzzX(f *testing.F) {}", "FuzzX"},
		{"example", "func ExampleX() {}", "ExampleX"},
		{"two parameters", "func TestTwo(t *testing.T, n int) {}", "TestTwo"},
		{"a result", "func TestResult(t *testing.T) error { return nil }", "TestResult"},
		{"type parameters", "func TestGeneric[T any](t *testing.T) {}", "TestGeneric"},
		{"method", "func (s) TestMethod(t *testing.T) {}\n\ntype s struct{}", "TestMethod"},
		{"not testing.T", "func TestOther(t *T) {}\n\ntype T struct{}", "TestOther"},
		{"type", "type Fixture struct{}", "Fixture"},
		{"variable", "var cases = 1", "cases"},
		{"constant in a group", "const (\n\tone = 1\n)", "one"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			src := head + "var _ = testing.Short\n\n// Spec: 001/FR-001\n" + tc.decl + "\n"
			if tc.name == "constant in a group" {
				src = head + "var _ = testing.Short\n\nconst (\n\t// Spec: 001/FR-001\n\tone = 1\n)\n"
			}
			_, err := scanFile("pkg/x_test.go", src)
			want := `"// Spec:" is on ` + tc.what + ", which is not a test function"
			if err == nil || !strings.HasPrefix(err.Error(), "pkg/x_test.go:") || !strings.Contains(err.Error(), want) {
				t.Errorf("err = %v, want pkg/x_test.go:<line>: %s", err, want)
			}
		})
	}

	pkgClause := "// Spec: 001/FR-001\npackage x\n"
	if _, err := scanFile("p_test.go", pkgClause); err == nil || err.Error() != `p_test.go:1: "// Spec:" is on the package clause, which is not a test function` {
		t.Errorf("package clause: err = %v", err)
	}
}

// Spec: 002/FR-002
func TestScanLinks(t *testing.T) {
	src := `package x

import "testing"

// TestA has other doc text around its links.
// Spec: 001/FR-002
//Spec:001/FR-001
// Spec:   20260319-143022/FR-010
// Spec: 001/FR-001
func TestA(t *testing.T) {
	// Spec: 001/FR-009
}

// Spec: 001/FR-008

func TestBlankLineAbove(t *testing.T) {}

/* Spec: 001/FR-007 */
func TestBlockComment(t *testing.T) {}

// spec: 001/FR-006
// Spec: 001/FR-001, 001/FR-002
// Spec: FR-003
func TestMalformed(t *testing.T) {}

func TestNoLinks(t *testing.T) {
	t.Run("sub", func(t *testing.T) {
		// Spec: 001/FR-005
	})
}
`
	got := scanned(t, src)
	want := map[string][]string{
		"TestA":         {"001/FR-001", "001/FR-002", "20260319-143022/FR-010"},
		"TestMalformed": {"001/FR-001, 001/FR-002", "FR-003"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("links = %v, want %v", got, want)
	}

	tests, _ := scanFile("x_test.go", src)
	for _, ft := range tests {
		if ft.Func == "TestMalformed" {
			for _, l := range ft.Links {
				if l.Key != "" {
					t.Errorf("malformed link %q has key %q", l.Raw, l.Key)
				}
			}
			if ft.Links[1].Where.Line != 23 {
				t.Errorf("link line = %d, want 23", ft.Links[1].Where.Line)
			}
		}
		if ft.Func == "TestA" && ft.Line != 10 {
			t.Errorf("TestA line = %d, want 10", ft.Line)
		}
	}
}

// Spec: 002/FR-013
func TestScanUnparseableSource(t *testing.T) {
	// Written to a temporary directory: an unparseable .go file in the
	// repository would break gofmt (research R13).
	dir := t.TempDir()
	p := filepath.Join(dir, "broken_test.go")
	if err := os.WriteFile(p, []byte("package x\n\nfunc TestX(t *testing.T) {\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	src, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	_, err = scanFile("pkg/broken_test.go", string(src))
	if err == nil || !strings.HasPrefix(err.Error(), "pkg/broken_test.go:3:28: ") {
		t.Errorf("err = %v, want pkg/broken_test.go:3:28: …", err)
	}
}
