package main

import (
	"testing"
)

// Spec: 001/FR-012
func TestAuditFromCurrentDirectory(t *testing.T) {
	// The repository path is optional: without it, the current directory is audited.
	want := runArgs("audit", fixture("go-clean"))
	t.Chdir(fixture("go-clean"))
	got := runArgs("audit")
	if got.code != 0 || got.stdout != want.stdout || got.stderr != "" {
		t.Errorf("audit from the repository root = %+v, want exit 0 and the report %q", got, want.stdout)
	}
}
