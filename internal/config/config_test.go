package config

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// Spec: 001/FR-017
func TestParseDefaults(t *testing.T) {
	for _, src := range []string{"", "# only a comment\n", "{}\n"} {
		got, err := Parse("aprumo.yml", []byte(src))
		if err != nil {
			t.Fatalf("Parse(%q): %v", src, err)
		}
		if !reflect.DeepEqual(got, Default()) {
			t.Errorf("Parse(%q) = %+v, want defaults %+v", src, got, Default())
		}
	}
	if d := Default(); d.Specs != "specs" || d.TestProjects != nil || d.TestResults != nil {
		t.Errorf("Default() = %+v", d)
	}
}

// Spec: 001/FR-017
func TestParseOverrides(t *testing.T) {
	src := "specs: docs/specs/\ntests:\n  projects:\n    - \"tests/**/*.csproj\"\n  results:\n    - \"**/TestResults/*.trx\"\n    - \"**/TestResults/*.xml\"\n"
	got, err := Parse("aprumo.yml", []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	want := Config{
		Specs:        "docs/specs",
		TestProjects: []string{"tests/**/*.csproj"},
		TestResults:  []string{"**/TestResults/*.trx", "**/TestResults/*.xml"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Parse = %+v, want %+v", got, want)
	}

	// An explicit empty list is kept: it means "no test projects", not the default.
	got, err = Parse("aprumo.yml", []byte("tests:\n  projects: []\n"))
	if err != nil || got.TestProjects == nil || len(got.TestProjects) != 0 {
		t.Errorf("projects: [] → %+v, %v; want an empty, non-nil list", got.TestProjects, err)
	}
}

// Spec: 001/FR-017
func TestParseErrors(t *testing.T) {
	tests := []struct {
		name, src, want string
	}{
		{"unknown top-level key", "spec: specs\n", `aprumo.yml:1: unknown key "spec"`},
		{"unknown nested key", "tests:\n  project: []\n", `aprumo.yml:2: unknown key "project"`},
		{"wrong type for specs", "specs: [a, b]\n", "aprumo.yml:1: wrong type: expected a string, got a list"},
		{"wrong type for projects", "tests:\n  projects: tests/*.csproj\n", "aprumo.yml:2: wrong type: expected a list, got a string"},
		{"wrong type for tests", "tests: 3\n", "aprumo.yml:1: wrong type: expected a mapping, got a number"},
		{"absolute specs", "specs: /abs/specs\n", "absolute paths are not allowed"},
		{"windows absolute specs", "specs: 'C:/specs'\n", "absolute paths are not allowed"},
		{"parent specs", "specs: ../specs\n", `".." is not allowed`},
		{"empty specs", "specs: ''\n", "empty pattern"},
		{"parent glob", "tests:\n  results:\n    - \"../out/*.trx\"\n", `".." is not allowed`},
		{"malformed glob", "tests:\n  projects:\n    - \"tests/[a.csproj\"\n", "invalid glob"},
		{"two documents", "specs: a\n---\nspecs: b\n", "one YAML document"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Parse("aprumo.yml", []byte(tc.src))
			if err == nil || !strings.Contains(err.Error(), tc.want) || !strings.HasPrefix(err.Error(), "aprumo.yml") {
				t.Errorf("error = %v, want it to start with aprumo.yml and contain %q", err, tc.want)
			}
		})
	}
}

// Spec: 001/FR-017
func TestLoad(t *testing.T) {
	dir := t.TempDir()

	// No file at the default location: defaults, no error.
	got, err := Load(filepath.Join(dir, FileName), false)
	if err != nil || !reflect.DeepEqual(got, Default()) {
		t.Errorf("Load(missing, optional) = %+v, %v", got, err)
	}
	// A file named with --config must exist.
	if _, err := Load(filepath.Join(dir, "other.yml"), true); err == nil {
		t.Error("Load(missing, required) succeeded")
	}

	path := filepath.Join(dir, FileName)
	if err := os.WriteFile(path, []byte("\ufeffspecs: features\r\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err = Load(path, false)
	if err != nil || got.Specs != "features" {
		t.Errorf("Load(BOM, CRLF) = %+v, %v", got, err)
	}
}

// Spec: 002/FR-011
func TestParseExclude(t *testing.T) {
	got, err := Parse("aprumo.yml", []byte("exclude:\n  - \"**/testdata\"\n  - samples\n"))
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"**/testdata", "samples"}; !reflect.DeepEqual(got.Exclude, want) {
		t.Errorf("Exclude = %v, want %v", got.Exclude, want)
	}
	if got, err := Parse("aprumo.yml", []byte("exclude: []\n")); err != nil || got.Exclude == nil || len(got.Exclude) != 0 {
		t.Errorf("exclude: [] → %+v, %v", got.Exclude, err)
	}
	if got, _ := Parse("aprumo.yml", nil); got.Exclude != nil {
		t.Errorf("no exclude key → %v, want nil", got.Exclude)
	}
}

// Spec: 002/FR-011
// Spec: 002/FR-013
func TestParseExcludeErrors(t *testing.T) {
	tests := []struct {
		name, src, want string
	}{
		{"absolute", "exclude:\n  - samples\n  - /abs\n", "aprumo.yml:3: exclude: invalid glob \"/abs\": absolute paths are not allowed"},
		{"windows absolute", "exclude:\n  - 'C:/x'\n", "aprumo.yml:2: exclude: invalid glob \"C:/x\": absolute paths are not allowed"},
		{"parent", "\nexclude:\n  - \"../x\"\n", "aprumo.yml:3: exclude: invalid glob \"../x\": \"..\" is not allowed"},
		{"empty", "exclude:\n  - ''\n", "aprumo.yml:2: exclude: invalid glob \"\": empty pattern"},
		{"malformed", "exclude:\n  - \"a/[\"\n", "aprumo.yml:2: exclude: invalid glob"},
		{"not a list", "exclude: samples\n", "aprumo.yml:1: wrong type: expected a list, got a string"},
		{"not a string", "exclude:\n  - [a]\n", "aprumo.yml:2: wrong type: expected a string, got a list"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Parse("aprumo.yml", []byte(tc.src))
			if err == nil || !strings.HasPrefix(err.Error(), tc.want) {
				t.Errorf("error = %v, want it to start with %q", err, tc.want)
			}
		})
	}
}
