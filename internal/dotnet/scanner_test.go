package dotnet

import (
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/rafaelltlins/aprumo/internal/core"
)

// summary is a compact view of a scanned test, for comparisons.
type summary struct {
	Name  string
	Line  int
	Links []string // "raw=key@line"
}

func summarize(tests []core.Test) []summary {
	var out []summary
	for _, t := range tests {
		s := summary{Name: t.Name, Line: t.Where.Line}
		for _, l := range t.Links {
			s.Links = append(s.Links, l.Raw+"="+l.Key+"@"+strconv.Itoa(l.Where.Line))
		}
		out = append(out, s)
	}
	return out
}

func scanFixture(t *testing.T, name string) []core.Test {
	t.Helper()
	src, err := os.ReadFile(filepath.Join("testdata", "scanner", name))
	if err != nil {
		t.Fatal(err)
	}
	tests, err := ScanFile("tests/"+name, core.NormalizeText(string(src)))
	if err != nil {
		t.Fatalf("ScanFile(%s): %v", name, err)
	}
	return tests
}

// Spec: 001/FR-004
// Spec: 001/FR-005
func TestScanXunit(t *testing.T) {
	got := summarize(scanFixture(t, "XunitTests.cs"))
	// Links inside comments and every string form (regular, verbatim,
	// interpolated, raw) are ignored; Not_linked has no Spec link.
	want := []summary{
		{"App.Tests.NameTests.Rejects_empty_name", 20, []string{"001/FR-001=001/FR-001@19"}},
		{"App.Tests.NameTests.Accepts_valid_name", 29, []string{"001/FR-002=001/FR-002@27", "001/FR-003=001/FR-003@27"}},
		{"App.Tests.NameTests.Malformed_link", 33, []string{"FR-004=@32"}},
		{"App.Tests.NameTests+Nested.Inner_test", 43, []string{"001/FR-005=001/FR-005@42"}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("tests =\n%v\nwant\n%v", got, want)
	}
	if p := scanFixture(t, "XunitTests.cs")[0].Where.Path; p != "tests/XunitTests.cs" {
		t.Errorf("Where.Path = %q", p)
	}
}

// Spec: 001/FR-004
// Spec: 001/FR-005
func TestScanNUnit(t *testing.T) {
	got := summarize(scanFixture(t, "NUnitTests.cs"))
	// File-scoped namespace; duplicate link counted once; generic method name.
	want := []summary{
		{"Shop.Tests.Unit.CartTests.Adds_item", 11, []string{"20260319-143022/FR-010=20260319-143022/FR-010@9"}},
		{"Shop.Tests.Unit.CartTests.Generic", 16, []string{"002/FR-001=002/FR-001@15"}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("tests =\n%v\nwant\n%v", got, want)
	}
}

// Spec: 001/FR-004
// Spec: 001/FR-005
func TestScanMSTest(t *testing.T) {
	got := summarize(scanFixture(t, "MSTestTests.cs"))
	// Nested block namespaces, named arguments, verbatim string value.
	want := []summary{
		{"Billing.Tests.Invoices.InvoiceTests.Totals", 15, []string{"003/FR-001=003/FR-001@13", "003/FR-002=003/FR-002@14"}},
		{"Billing.Tests.Invoices.InvoiceTests.Rounds", 20, []string{"003/FR-003=003/FR-003@19"}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("tests =\n%v\nwant\n%v", got, want)
	}
}

// Spec: 001/FR-004
func TestScanErrors(t *testing.T) {
	tests := []struct {
		name, src, want string
	}{
		{
			"Spec on a class",
			"namespace N;\n[Trait(\"Spec\", \"001/FR-001\")]\npublic class C { }\n",
			"tests/x.cs:2: Spec attribute must be on a test method",
		},
		{
			"Spec on a property",
			"namespace N;\npublic class C {\n  [Trait(\"Spec\", \"001/FR-001\")]\n  public int P { get; }\n}\n",
			"tests/x.cs:3: Spec attribute must be on a test method",
		},
		{
			"constant value",
			"namespace N;\npublic class C {\n  const string R = \"001/FR-001\";\n  [Fact, Trait(\"Spec\", R)]\n  public void T() { }\n}\n",
			"tests/x.cs:4: Spec attribute value must be a string literal",
		},
		{
			"nameof value",
			"namespace N;\npublic class C {\n  [Trait(\"Spec\", nameof(C))]\n  public void T() { }\n}\n",
			"tests/x.cs:3: Spec attribute value must be a string literal",
		},
		{
			"concatenated value",
			"namespace N;\npublic class C {\n  [Trait(\"Spec\", \"001/\" + \"FR-001\")]\n  public void T() { }\n}\n",
			"tests/x.cs:3: Spec attribute value must be a string literal",
		},
		{
			"unterminated string",
			"namespace N;\npublic class C {\n  string s = \"oops;\n}\n",
			"tests/x.cs:3: unterminated string",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ScanFile("tests/x.cs", tc.src)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error = %v, want it to contain %q", err, tc.want)
			}
		})
	}
}

// Spec: 001/FR-004
func TestScanIgnoresNonLiteralKey(t *testing.T) {
	// A key that is not the literal "Spec" cannot be a Spec link.
	src := "namespace N;\npublic class C {\n  const string K = \"Spec\";\n  [Trait(K, \"001/FR-001\")]\n  public void T() { }\n}\n"
	got, err := ScanFile("tests/x.cs", src)
	if err != nil || len(got) != 0 {
		t.Errorf("ScanFile = %v, %v; want no tests and no error", got, err)
	}
}
