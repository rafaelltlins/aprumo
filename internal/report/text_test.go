package report

import (
	"bytes"
	"strings"
	"testing"
)

// Spec: 001/FR-018
func TestTextSpecKitNotice(t *testing.T) {
	tests := []struct {
		detected, wantHeader, wantNotice string
	}{
		{"1.5.0", "(detected: 1.5.0)", ""},
		{"", "(detected: unknown)", ""},
		{"1.6.0", "(detected: 1.6.0)", "Notice: Spec Kit 1.6.0 is not verified; supported version is 1.5.0.\n"},
	}
	for _, tc := range tests {
		r := emptyReport()
		r.SpecKit.Detected = tc.detected
		var buf bytes.Buffer
		if err := WriteText(&buf, r); err != nil {
			t.Fatal(err)
		}
		lines := strings.SplitAfter(buf.String(), "\n")
		if !strings.HasSuffix(strings.TrimSuffix(lines[0], "\n"), tc.wantHeader) {
			t.Errorf("detected %q: header = %q", tc.detected, lines[0])
		}
		gotNotice := ""
		if strings.HasPrefix(lines[1], "Notice:") {
			gotNotice = lines[1]
		}
		if gotNotice != tc.wantNotice {
			t.Errorf("detected %q: notice = %q, want %q", tc.detected, gotNotice, tc.wantNotice)
		}
	}
}

// Spec: 001/FR-014
func TestTextReport(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteText(&buf, sampleReport()); err != nil {
		t.Fatal(err)
	}
	want := "Aprumo test — Spec Kit 1.5.0 (detected: 1.6.0)\n" +
		"Notice: Spec Kit 1.6.0 is not verified; supported version is 1.5.0.\n" +
		"\n" +
		"requirement-without-test (1)\n" +
		"  specs/001-sample/spec.md:9  001/FR-003  Requirement 001/FR-003 has no linked test.\n" +
		"\n" +
		"orphan-test (1)\n" +
		"  tests/NameTests.cs:14  App.Tests.NameTests.Rejects_empty  Test links to 001/FR-099, which does not exist.\n" +
		"\n" +
		"task-done-without-passing-test (1)\n" +
		"  specs/001-sample/tasks.md:4  001/T002  Task 001/T002 \"Accept valid names\" is done, but 001/FR-002 has no passing test.\n" +
		"\n" +
		"Result: 3 findings (requirement-without-test: 1, orphan-test: 1, task-done-without-passing-test: 1)\n"
	if buf.String() != want {
		t.Errorf("text =\n%s\nwant\n%s", buf.String(), want)
	}
}
