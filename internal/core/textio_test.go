package core

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNormalizeText(t *testing.T) {
	tests := []struct {
		name, in, want string
	}{
		{"plain LF", "a\nb\n", "a\nb\n"},
		{"CRLF", "a\r\nb\r\n", "a\nb\n"},
		{"lone CR", "a\rb", "a\nb"},
		{"BOM", "\ufeffa\n", "a\n"},
		{"BOM and CRLF", "\ufeffa\r\nb", "a\nb"},
		{"BOM only at start", "a\ufeffb", "a\ufeffb"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := NormalizeText(tc.in); got != tc.want {
				t.Errorf("NormalizeText(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestReadTextNormalizes(t *testing.T) {
	p := filepath.Join(t.TempDir(), "f.md")
	if err := os.WriteFile(p, []byte("\ufeffline 1\r\nline 2\r\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := ReadText(p)
	if err != nil {
		t.Fatal(err)
	}
	if want := "line 1\nline 2\n"; got != want {
		t.Errorf("ReadText = %q, want %q", got, want)
	}
}

func TestRelPath(t *testing.T) {
	root := t.TempDir()
	got, err := RelPath(root, filepath.Join(root, "specs", "001-x", "spec.md"))
	if err != nil {
		t.Fatal(err)
	}
	if want := "specs/001-x/spec.md"; got != want {
		t.Errorf("RelPath = %q, want %q", got, want)
	}
	if _, err := RelPath(root, filepath.Dir(root)); err == nil {
		t.Error("RelPath outside root: want error, got nil")
	}
}

func TestCompareIDs(t *testing.T) {
	ids := []string{"FR-010", "FR-002", "FR-1000", "FR-999", "FR-001"}
	SortIDs(ids)
	want := []string{"FR-001", "FR-002", "FR-010", "FR-999", "FR-1000"}
	for i := range want {
		if ids[i] != want[i] {
			t.Fatalf("SortIDs = %v, want %v", ids, want)
		}
	}
}

func TestLocationString(t *testing.T) {
	if got := (Location{Path: "a/b.md", Line: 7}).String(); got != "a/b.md:7" {
		t.Errorf("got %q", got)
	}
	if got := (Location{Path: "a/b.trx"}).String(); got != "a/b.trx" {
		t.Errorf("got %q", got)
	}
}
