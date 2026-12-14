package main

import (
	"os"
	"path/filepath"
	"testing"
)

// Spec: 002/FR-001
// Spec: 002/FR-002
// Spec: 002/FR-004
// Spec: 002/FR-005
// Spec: 002/FR-006
// Spec: 002/FR-007
// Spec: 002/FR-008
func TestAuditGo(t *testing.T) {
	tests := []struct {
		fixture  string
		wantExit int
	}{
		// Tests linked by "// Spec:"; an unrelated TestResults/settings.json is ignored.
		{"go-clean", 0},
		// FR-003 without test, a test linking 001/FR-099, a done task whose test has a failing subtest.
		{"go-drift", 1},
		// Results only in JUnit, with subtests named "TestX/case": one failing case fails TestX.
		{"go-junit-subtests", 1},
		// Tests in "package name_test" match their results.
		{"go-external-package", 0},
		// Each module uses its own path; testdata, vendor, "." and "_" directories are not read.
		{"go-nested-modules", 0},
	}
	for _, tc := range tests {
		t.Run(tc.fixture, func(t *testing.T) { auditGolden(t, tc.fixture, tc.wantExit) })
	}
}

// Spec: 002/FR-003
func TestAuditGoMisplacedSpec(t *testing.T) {
	r := runArgs("audit", fixture("go-misplaced-spec"))
	wantFailure(t, r, `name/name_test.go:9: "// Spec:" is on check, which is not a test function`)
}

// Spec: 002/FR-001
// Spec: 002/FR-006
func TestAuditGoJSON(t *testing.T) {
	out := filepath.Join(t.TempDir(), "report.json")
	if r := runArgs("audit", "--json", out, fixture("go-drift")); r.code != 1 {
		t.Fatalf("%+v, want exit 1", r)
	}
	got, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	golden(t, "go-drift.json", got)

	// The Go inputs (go.mod, test files, the JSON stream) are audit inputs too.
	for _, in := range []string{"go.mod", "name/name_test.go", "TestResults/go-test.json"} {
		r := runArgs("audit", "--json", filepath.Join(fixture("go-drift"), filepath.FromSlash(in)), fixture("go-drift"))
		wantFailure(t, r, "is an audit input")
	}
}
