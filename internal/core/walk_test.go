package core

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func writeFiles(t *testing.T, root string, files ...string) {
	t.Helper()
	for _, f := range files {
		p := filepath.Join(root, filepath.FromSlash(f))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestWalkFilesOrderAndSkips(t *testing.T) {
	root := t.TempDir()
	writeFiles(t, root,
		"b/z.cs", "a/y.cs", "a/b/x.cs", "README.md",
		".git/config", "src/bin/Debug/a.dll", "src/obj/x.cs", "node_modules/p/i.js",
	)
	var got []string
	if err := WalkFiles(root, func(rel string) error {
		got = append(got, rel)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	want := []string{"README.md", "a/b/x.cs", "a/y.cs", "b/z.cs"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("WalkFiles = %v, want %v", got, want)
	}
}

func TestMatchGlob(t *testing.T) {
	tests := []struct {
		pattern, name string
		want          bool
	}{
		{"**/*.trx", "a.trx", true},
		{"**/*.trx", "x/y/TestResults/a.trx", true},
		{"**/TestResults/*.xml", "tests/App/TestResults/junit.xml", true},
		{"**/TestResults/*.xml", "tests/App/junit.xml", false},
		{"tests/**/*.csproj", "tests/App.Tests/App.Tests.csproj", true},
		{"tests/**/*.csproj", "src/App/App.csproj", false},
		{"specs", "specs", true},
		{"specs/*", "specs/001-x", true},
		{"specs/*", "specs/001-x/spec.md", false},
		{"**", "anything/at/all", true},
	}
	for _, tc := range tests {
		got, err := MatchGlob(tc.pattern, tc.name)
		if err != nil {
			t.Fatalf("MatchGlob(%q, %q): %v", tc.pattern, tc.name, err)
		}
		if got != tc.want {
			t.Errorf("MatchGlob(%q, %q) = %v, want %v", tc.pattern, tc.name, got, tc.want)
		}
	}
}

func TestValidateGlob(t *testing.T) {
	for _, ok := range []string{"**/*.trx", "tests/**/*.csproj", "specs"} {
		if err := ValidateGlob(ok); err != nil {
			t.Errorf("ValidateGlob(%q) = %v, want nil", ok, err)
		}
	}
	for _, bad := range []string{"", "/abs/*.trx", "C:/x/*.trx", "../up/*.trx", "a/[/b"} {
		if err := ValidateGlob(bad); err == nil {
			t.Errorf("ValidateGlob(%q) = nil, want error", bad)
		}
	}
}
