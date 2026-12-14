package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type result struct {
	code           int
	stdout, stderr string
}

func runArgs(args ...string) result {
	var stdout, stderr bytes.Buffer
	code := run(args, &stdout, &stderr)
	return result{code, stdout.String(), stderr.String()}
}

// wantFailure checks the exit-2 contract: no stdout, one "aprumo: error:" message.
func wantFailure(t *testing.T, r result, contains string) {
	t.Helper()
	if r.code != 2 {
		t.Errorf("exit = %d, want 2 (stderr: %s)", r.code, r.stderr)
	}
	if r.stdout != "" {
		t.Errorf("stdout = %q, want empty", r.stdout)
	}
	if !strings.HasPrefix(r.stderr, "aprumo: error: ") || !strings.Contains(r.stderr, contains) {
		t.Errorf("stderr = %q, want aprumo: error: … containing %q", r.stderr, contains)
	}
}

// Spec: 001/FR-013
func TestExitCodes(t *testing.T) {
	if r := runArgs("audit", fixture("clean")); r.code != 0 || r.stdout == "" || r.stderr != "" {
		t.Errorf("clean: %+v, want exit 0 with a report", r)
	}
	if r := runArgs("audit", fixture("uncovered-requirement")); r.code != 1 || r.stdout == "" || r.stderr != "" {
		t.Errorf("uncovered-requirement: %+v, want exit 1 with a report", r)
	}

	tests := []struct {
		name     string
		args     []string
		contains string
	}{
		{"invalid config", []string{"audit", fixture("invalid-config")}, `aprumo.yml:3: unknown key "project"`},
		{"class-level Spec", []string{"audit", fixture("class-level-spec")}, "Spec attribute must be on a test method"},
		{"no specs directory", []string{"audit", fixture("no-specs")}, `specs directory "specs" not found`},
		{"missing repository", []string{"audit", filepath.Join(t.TempDir(), "missing")}, "not a directory"},
		{"unknown flag", []string{"audit", "--frobnicate", fixture("clean")}, "frobnicate"},
		{"two repositories", []string{"audit", fixture("clean"), fixture("clean")}, "at most one repository"},
		{"missing --config file", []string{"audit", "--config", filepath.Join(t.TempDir(), "none.yml"), fixture("clean")}, "none.yml"},
		{"flag without value", []string{"audit", "--json"}, "json"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) { wantFailure(t, runArgs(tc.args...), tc.contains) })
	}
}

// Spec: 001/FR-013
func TestUnknownCommandPrintsUsage(t *testing.T) {
	r := runArgs("frob")
	wantFailure(t, r, `unknown command "frob"`)
	if !strings.Contains(r.stderr, "Usage:") {
		t.Errorf("stderr has no usage: %q", r.stderr)
	}
	for _, args := range [][]string{{}, {"help"}, {"--help"}} {
		if r := runArgs(args...); r.code != 0 || !strings.Contains(r.stdout, "Usage:") || r.stderr != "" {
			t.Errorf("%v: %+v, want usage on stdout and exit 0", args, r)
		}
	}
	if r := runArgs("version"); r.code != 0 || r.stdout != "aprumo test\n" {
		t.Errorf("version: %+v", r)
	}
}

// Spec: 001/FR-015
func TestJSONFile(t *testing.T) {
	out := filepath.Join(t.TempDir(), "report.json")
	r := runArgs("audit", "--json", out, fixture("uncovered-requirement"))
	if r.code != 1 || r.stderr != "" {
		t.Fatalf("%+v, want exit 1", r)
	}
	got, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	golden(t, "uncovered-requirement.json", got)

	// The flag can also follow the repository argument.
	out2 := filepath.Join(t.TempDir(), "report.json")
	if r := runArgs("audit", fixture("uncovered-requirement"), "--json", out2); r.code != 1 {
		t.Fatalf("flag after repository: %+v", r)
	}
	if again, _ := os.ReadFile(out2); !bytes.Equal(again, got) {
		t.Error("flag after repository wrote a different JSON report")
	}
}

// Spec: 001/FR-013
// Spec: 001/FR-015
func TestJSONNotWrittenOnFailure(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "report.json")
	wantFailure(t, runArgs("audit", "--json", out, fixture("invalid-config")), "aprumo.yml")
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Errorf("JSON file exists after exit 2 (stat error: %v)", err)
	}

	// A directory cannot be written as a file.
	wantFailure(t, runArgs("audit", "--json", dir, fixture("clean")), "json")
}

// Spec: 001/FR-007
// Spec: 001/FR-013
func TestJSONRefusesInputFiles(t *testing.T) {
	// Copy a fixture so a bug cannot damage the shared one.
	repo := copyFixture(t, "uncovered-requirement")
	cfg := filepath.Join(repo, "aprumo.yml")
	if err := os.WriteFile(cfg, []byte("specs: specs\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	for _, target := range []string{
		filepath.Join(repo, "specs", "001-sample", "spec.md"),
		filepath.Join(repo, "specs", "001-sample", "tasks.md"),
		filepath.Join(repo, "tests", "Sample.Tests", "NameTests.cs"),
		filepath.Join(repo, "tests", "Sample.Tests", "Sample.Tests.csproj"),
		filepath.Join(repo, ".specify", "init-options.json"),
		cfg,
	} {
		t.Run(filepath.Base(target), func(t *testing.T) {
			before, err := os.ReadFile(target)
			if err != nil {
				t.Fatal(err)
			}
			wantFailure(t, runArgs("audit", "--json", target, repo), "audit input")
			if after, _ := os.ReadFile(target); !bytes.Equal(before, after) {
				t.Error("the input file was changed")
			}
		})
	}
}

// Spec: 001/FR-017
func TestConfigOverrides(t *testing.T) {
	// tests.dotnet.projects: [] turns .NET off: every requirement is uncovered.
	cfg := filepath.Join(t.TempDir(), "custom.yml")
	if err := os.WriteFile(cfg, []byte("tests:\n  dotnet:\n    projects: []\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := runArgs("audit", "--config", cfg, fixture("clean"))
	if r.code != 1 || !strings.Contains(r.stdout, "requirement-without-test (3)") {
		t.Errorf("--config with no projects: %+v", r)
	}

	// specs pointing to a missing directory is an error.
	if err := os.WriteFile(cfg, []byte("specs: features\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	wantFailure(t, runArgs("audit", "--config", cfg, fixture("clean")), `specs directory "features" not found`)

	// tests.dotnet.projects selects projects by glob, without the test-project detection.
	if err := os.WriteFile(cfg, []byte("tests:\n  dotnet:\n    projects:\n      - \"tests/**/*.csproj\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if r := runArgs("audit", "--config", cfg, fixture("clean")); r.code != 0 {
		t.Errorf("--config with a projects glob: %+v", r)
	}
}

// copyFixture copies testdata/fixtures/<name> to a temporary directory.
func copyFixture(t *testing.T, name string) string {
	t.Helper()
	src := fixture(name)
	dst := filepath.Join(t.TempDir(), name)
	err := filepath.WalkDir(src, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(target, b, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
	return dst
}
