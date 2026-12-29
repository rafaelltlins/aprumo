package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Spec: 004/FR-001
// Spec: 004/FR-005
// Spec: 004/FR-009
func TestAuditJavaScriptNode(t *testing.T) {
	tests := []struct {
		fixture  string
		wantExit int
	}{
		// Both link forms, nested groups, a loop, and titles with ( / , > quotes and accents.
		{"js-node-clean", 0},
		// FR-003 without test, a test linking 001/FR-099, a done task whose test failed.
		{"js-node-drift", 1},
		// A done task whose only test skipped itself.
		{"js-skipped", 1},
		// Three malformed links; prose and [EN/FR] are ignored.
		{"js-malformed-link", 1},
		// The link of a commented-out test does not move to the next one.
		{"js-commented-out", 1},
	}
	for _, tc := range tests {
		t.Run(tc.fixture, func(t *testing.T) { auditGolden(t, tc.fixture, tc.wantExit) })
	}
}

// 150 older tests without links, in many styles, one of them in a file that is
// not valid code, and with failing results, add nothing to the audit.
//
// Spec: 004/FR-015
// Spec: 004/FR-018
func TestAuditJavaScriptAdoption(t *testing.T) { auditGolden(t, "js-adoption", 0) }

// Spec: 004/FR-011
// Spec: 004/FR-013
// Spec: 004/FR-014
func TestAuditJavaScriptUnusedResults(t *testing.T) {
	tests := []struct {
		fixture  string
		wantExit int
	}{
		// Node 22 names no files: the finding names the other test.
		{"js-repeated-title", 1},
		// The same tests with Node 24: each file has its own result.
		{"js-repeated-title-files", 0},
		// A file that is not a test file has the same titles and passed.
		{"js-repeated-title-other-file", 1},
		// The report shows only the subtests of the linked test.
		{"js-hidden-parent", 1},
		// The test was renamed after the report was written.
		{"js-no-result", 1},
		// The report names dist/tests/name.test.js.
		{"js-compiled", 1},
	}
	for _, tc := range tests {
		t.Run(tc.fixture, func(t *testing.T) { auditGolden(t, tc.fixture, tc.wantExit) })
	}

	// With source maps the report names the TypeScript file.
	r := runArgs("audit", "--config", filepath.Join(fixture("js-compiled"), "source-maps.yml"), fixture("js-compiled"))
	if r.code != 0 {
		t.Errorf("with source maps: %+v, want exit 0", r)
	}
}

// Spec: 004/FR-009
// Spec: 004/FR-011
// Spec: 004/FR-012
// Spec: 004/FR-014
func TestAuditVitestAndJest(t *testing.T) {
	tests := []struct {
		fixture  string
		wantExit int
	}{
		// The three planted findings, in TypeScript sources.
		{"js-vitest", 1},
		// The same three; the unproven task has a to-do test that the report shows as passed.
		{"js-jest", 1},
		// The finding tells which jest-junit settings are missing.
		{"js-jest-default", 1},
		// Two packages have src/name.test.ts; the titles tell them apart.
		{"js-monorepo", 0},
		// The excluded package's result does not prove the other package's test.
		{"js-monorepo-excluded", 1},
		// Passed in one Vitest project, skipped in the other.
		{"js-partly-skipped", 1},
		// test.fails, reported as passed.
		{"js-expected-failure", 1},
	}
	for _, tc := range tests {
		t.Run(tc.fixture, func(t *testing.T) { auditGolden(t, tc.fixture, tc.wantExit) })
	}
}

// Spec: 004/FR-006
// Spec: 004/FR-007
func TestAuditJavaScriptLinkErrors(t *testing.T) {
	wantFailure(t, runArgs("audit", fixture("js-runtime-title")),
		"tests/name.test.mjs:8: a linked test needs a fixed title; this title is built at run time")
	wantFailure(t, runArgs("audit", fixture("js-link-on-group")),
		`tests/name.test.mjs:3: "// Spec:" is on describe, which is not a test`)
}

// Spec: 004/FR-020
func TestAuditJavaScriptLinkMismatch(t *testing.T) {
	r := runArgs("audit", fixture("js-link-mismatch"))
	wantFailure(t, r, "tests/name.test.mjs:6: the comment links to 001/FR-003 but the title links to 001/FR-004; make both equal or keep only one")
}

// Spec: 004/FR-009
func TestAuditJavaScriptJSON(t *testing.T) {
	out := filepath.Join(t.TempDir(), "report.json")
	if r := runArgs("audit", "--json", out, fixture("js-node-drift")); r.code != 1 {
		t.Fatalf("%+v, want exit 1", r)
	}
	got, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	golden(t, "js-node-drift.json", got)

	// Test files, and other JavaScript files read to look for repeated titles, are audit inputs.
	for _, in := range []string{"tests/name.test.mjs", "name.mjs"} {
		r := runArgs("audit", "--json", filepath.Join(fixture("js-node-clean"), filepath.FromSlash(in)), fixture("js-node-clean"))
		wantFailure(t, r, "is an audit input")
	}
}

// Spec: 004/FR-016
// Spec: 004/FR-017
func TestAuditThreeLanguages(t *testing.T) {
	// FR-001 is covered only in .NET, FR-002 only in Go, FR-003 only in JavaScript.
	auditGolden(t, "mixed-three-languages", 0)

	r := runArgs("audit", "--config", filepath.Join(fixture("mixed-three-languages"), "js-off.yml"), fixture("mixed-three-languages"))
	if r.code != 1 {
		t.Fatalf("with js-off.yml: %+v, want exit 1", r)
	}
	golden(t, "mixed-three-languages-js-off.txt", []byte(r.stdout))

	auditGolden(t, "js-custom-files", 0)
}

// A .NET or Go repository with a JavaScript front end that knows nothing about
// Aprumo gets the same report as without it.
//
// Spec: 004/FR-018
func TestAuditUnlinkedFrontEndChangesNothing(t *testing.T) {
	for _, name := range []string{"clean", "task-failing-test", "go-drift", "mixed-dotnet-go"} {
		root := t.TempDir()
		if err := os.CopyFS(root, os.DirFS(fixture(name))); err != nil {
			t.Fatal(err)
		}
		want := runArgs("audit", root)
		front := filepath.Join(root, "front")
		if err := os.CopyFS(front, os.DirFS(filepath.Join(fixture("js-adoption"), "tests", "old"))); err != nil {
			t.Fatal(err)
		}
		report := filepath.Join(front, "TestResults")
		if err := os.CopyFS(report, os.DirFS(filepath.Join(fixture("js-adoption"), "TestResults"))); err != nil {
			t.Fatal(err)
		}
		if got := runArgs("audit", root); got != want || strings.Contains(want.stderr, "error") {
			t.Errorf("%s:\n got %+v\nwant %+v", name, got, want)
		}
	}
}
