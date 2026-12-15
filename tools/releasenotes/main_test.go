package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const changelog = `# Changelog

Intro text.

## [Unreleased]

### Added

- Something not released yet.

## [0.2.0] - 2027-02-01 [YANKED]

### Fixed

- A fix that may add findings.

## [0.1.0] - 2027-01-10

### Breaking

- Renamed a key. Migration: rename it in aprumo.yml.

### Added

- First release.

## [0.0.9] - 2026-12-01
`

// notes runs the tool on the given changelog text and returns its exit code
// and outputs.
func notes(t *testing.T, text string, args ...string) (int, string, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "CHANGELOG.md")
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	code := run(append(args, path), &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

func TestSectionByExactVersion(t *testing.T) {
	code, out, errOut := notes(t, changelog, "0.1.0")
	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, errOut)
	}
	want := "### Breaking\n\n- Renamed a key. Migration: rename it in aprumo.yml.\n\n### Added\n\n- First release.\n"
	if out != want {
		t.Errorf("stdout = %q, want %q", out, want)
	}
}

func TestPreReleaseFallsBackToBase(t *testing.T) {
	_, base, _ := notes(t, changelog, "0.1.0")
	code, out, errOut := notes(t, changelog, "0.1.0-rc.1")
	if code != 0 || out != base {
		t.Errorf("exit %d, stdout %q, stderr %q; want the 0.1.0 section", code, out, errOut)
	}
}

func TestPreReleaseOwnSectionWins(t *testing.T) {
	text := strings.Replace(changelog, "## [0.1.0] - 2027-01-10",
		"## [0.1.0-rc.1] - 2027-01-05\n\n- Only in rc.1.\n\n## [0.1.0] - 2027-01-10", 1)
	code, out, _ := notes(t, text, "0.1.0-rc.1")
	if code != 0 || out != "- Only in rc.1.\n" {
		t.Errorf("exit %d, stdout %q; want the rc.1 section", code, out)
	}
}

func TestYankedHeading(t *testing.T) {
	code, out, _ := notes(t, changelog, "0.2.0")
	if code != 0 || out != "### Fixed\n\n- A fix that may add findings.\n" {
		t.Errorf("exit %d, stdout %q", code, out)
	}
}

func TestVersionPrefixNotMatched(t *testing.T) {
	// "0.1" must not match "0.1.0", and "1.0" must not match "0.1.0".
	for _, v := range []string{"0.1", "1.0"} {
		if code, _, _ := notes(t, changelog, v); code == 0 {
			t.Errorf("%s: exit 0, want an error", v)
		}
	}
}

func TestUnreleasedNeverUsed(t *testing.T) {
	for _, v := range []string{"Unreleased", "unreleased"} {
		code, out, errOut := notes(t, changelog, v)
		if code == 0 || out != "" || errOut == "" {
			t.Errorf("%s: exit %d, stdout %q, stderr %q; want an error", v, code, out, errOut)
		}
	}
}

func TestMissingSection(t *testing.T) {
	code, out, errOut := notes(t, changelog, "9.9.9")
	if code == 0 || out != "" || !strings.Contains(errOut, "9.9.9") {
		t.Errorf("exit %d, stdout %q, stderr %q; want an error naming 9.9.9", code, out, errOut)
	}
}

func TestEmptySection(t *testing.T) {
	code, out, errOut := notes(t, changelog, "0.0.9")
	if code == 0 || out != "" || !strings.Contains(errOut, "empty") {
		t.Errorf("exit %d, stdout %q, stderr %q; want an 'empty' error", code, out, errOut)
	}
}

func TestPreReleaseWithoutAnySection(t *testing.T) {
	code, _, errOut := notes(t, changelog, "0.3.0-rc.1")
	if code == 0 || !strings.Contains(errOut, "0.3.0") {
		t.Errorf("exit %d, stderr %q; want an error naming 0.3.0", code, errOut)
	}
}

func TestUsageErrors(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run(nil, &stdout, &stderr); code == 0 {
		t.Error("no arguments: exit 0, want an error")
	}
	if code := run([]string{"0.1.0", filepath.Join(t.TempDir(), "missing.md")}, &stdout, &stderr); code == 0 {
		t.Error("missing file: exit 0, want an error")
	}
}
