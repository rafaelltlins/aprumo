package main

import (
	"strings"
	"testing"
)

// Spec: 002/FR-011
// Spec: 002/FR-012
func TestAuditExclude(t *testing.T) {
	tests := []struct {
		fixture  string
		wantExit int
	}{
		// The sample project (a link to 001/FR-099) and the malformed TRX under samples/ are not read.
		{"exclude-fixtures", 0},
		// exclude: ["**"] leaves no test source or result, but specs and aprumo.yml are still read.
		{"exclude-everything", 1},
	}
	for _, tc := range tests {
		t.Run(tc.fixture, func(t *testing.T) { auditGolden(t, tc.fixture, tc.wantExit) })
	}
}

// Spec: 002/FR-011
// Spec: 002/FR-013
func TestAuditExcludeInvalid(t *testing.T) {
	r := runArgs("audit", fixture("exclude-invalid"))
	wantFailure(t, r, `aprumo.yml:3: exclude: invalid glob "../outside": ".." is not allowed`)
}

// Spec: 002/FR-012
func TestExcludeEverythingStillReadsSpecs(t *testing.T) {
	r := runArgs("audit", fixture("exclude-everything"))
	if !strings.Contains(r.stdout, "requirement-without-test (3)") {
		t.Errorf("stdout = %q, want every requirement reported", r.stdout)
	}
}
