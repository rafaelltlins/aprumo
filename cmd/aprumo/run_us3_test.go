package main

import (
	"os"
	"path/filepath"
	"testing"
)

// Spec: 001/FR-010
// Spec: 001/FR-011
func TestAuditUS3(t *testing.T) {
	tests := []struct {
		fixture  string
		wantExit int
	}{
		// Only T002 (failing test) is reported; T001 passes, T003 is pending, T004 cites nothing.
		{"task-failing-test", 1},
		// T005 is reported for FR-004 only (its test was skipped).
		{"task-partial-evidence", 1},
		// One failed case of a theory means the test did not pass.
		{"theory-one-case-fails", 1},
		// Passed in TRX, failed in JUnit: not passed.
		{"trx-and-junit", 1},
	}
	for _, tc := range tests {
		t.Run(tc.fixture, func(t *testing.T) { auditGolden(t, tc.fixture, tc.wantExit) })
	}
}

// Spec: 001/FR-010
// Spec: 001/FR-015
func TestJSONTaskFinding(t *testing.T) {
	// The JSON report carries the task description as a field of its own.
	out := filepath.Join(t.TempDir(), "report.json")
	if r := runArgs("audit", "--json", out, fixture("task-partial-evidence")); r.code != 1 {
		t.Fatalf("%+v, want exit 1", r)
	}
	got, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	golden(t, "task-partial-evidence.json", got)
}
