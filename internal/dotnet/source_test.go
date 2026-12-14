package dotnet

import (
	"path/filepath"
	"reflect"
	"testing"
)

// Spec: 001/FR-004
func TestSourceScansTestProjectsOnly(t *testing.T) {
	tests, err := New(filepath.Join("testdata", "projects")).Tests()
	if err != nil {
		t.Fatal(err)
	}
	got := summarize(tests)
	// Files under bin/ and obj/ and the non-test App project are not scanned.
	// The partial class split over two files (an overload in each) is one test,
	// located at its first declaration, with its links merged and de-duplicated.
	want := []summary{
		{"NUnitTests.SplitTests.Shared", 6, []string{"001/FR-002=001/FR-002@5", "001/FR-003=001/FR-003@5"}},
		{"XunitTests.FirstTests.One", 7, []string{"001/FR-001=001/FR-001@6"}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("tests =\n%v\nwant\n%v", got, want)
	}
	if tests[0].Where.Path != "NUnitTests/SplitA.cs" || tests[0].Links[1].Where.Path != "NUnitTests/SplitB.cs" {
		t.Errorf("locations: test %v, second link %v", tests[0].Where, tests[0].Links[1].Where)
	}
}
