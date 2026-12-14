package main

import (
	"bytes"
	"flag"
	"os"
	"path/filepath"
	"testing"
)

// -update rewrites the golden files from the current output:
//
//	go test ./cmd/aprumo -update
var update = flag.Bool("update", false, "rewrite golden files")

func init() { version = "test" }

// golden compares got with testdata/golden/<name>, or rewrites it with -update.
func golden(t *testing.T, name string, got []byte) {
	t.Helper()
	path := filepath.Join("..", "..", "testdata", "golden", name)
	if *update {
		if err := os.WriteFile(path, got, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("%v (run with -update to create it)", err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("output differs from %s\n--- got\n%s\n--- want\n%s", path, got, want)
	}
}

func fixture(name string) string { return filepath.Join("..", "..", "testdata", "fixtures", name) }

// Spec: 001/FR-008
// Spec: 001/FR-014
func TestAuditUS1(t *testing.T) {
	tests := []struct {
		fixture  string
		wantExit int
	}{
		{"clean", 0},
		{"uncovered-requirement", 1},
		{"same-id-two-features", 1},
		{"no-test-project", 1},
	}
	for _, tc := range tests {
		t.Run(tc.fixture, func(t *testing.T) { auditGolden(t, tc.fixture, tc.wantExit) })
	}
}

// auditGolden audits a fixture, checks the exit code, compares the text report
// with its golden file and checks that a second run gives the same bytes.
func auditGolden(t *testing.T, name string, wantExit int) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := run([]string{"audit", fixture(name)}, &stdout, &stderr)
	if code != wantExit {
		t.Errorf("exit = %d, want %d (stderr: %s)", code, wantExit, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Errorf("stderr = %q, want empty", stderr.String())
	}
	golden(t, name+".txt", stdout.Bytes())

	var again bytes.Buffer
	run([]string{"audit", fixture(name)}, &again, &bytes.Buffer{})
	if !bytes.Equal(stdout.Bytes(), again.Bytes()) {
		t.Error("second run produced a different report")
	}
}

// Spec: 001/FR-013
func TestAuditCannotRun(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"audit", filepath.Join(t.TempDir(), "missing")}, &stdout, &stderr)
	if code != 2 || stdout.Len() != 0 || !bytes.HasPrefix(stderr.Bytes(), []byte("aprumo: error: ")) {
		t.Errorf("exit=%d stdout=%q stderr=%q; want 2, empty, aprumo: error: …", code, stdout.String(), stderr.String())
	}
}
