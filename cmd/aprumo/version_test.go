package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"testing"
)

// buildInfo returns build information whose main module has the given
// version, as the Go tool records it.
func buildInfo(v string) *debug.BuildInfo {
	return &debug.BuildInfo{Main: debug.Module{Path: "github.com/rafaelltlins/aprumo", Version: v}}
}

// TestResolveVersion covers every row of contracts/version.md.
//
// Spec: 003/FR-003
// Spec: 003/FR-004
// Spec: 003/FR-005
func TestResolveVersion(t *testing.T) {
	cases := []struct {
		name string
		set  string // value given with -ldflags "-X main.version=..."
		info *debug.BuildInfo
		ok   bool // whether build information is available
		want string
	}{
		// FR-003: a version set at build time wins, without a leading v.
		{"set by the release", "0.1.0", buildInfo("v0.1.1-0.20261214120000-abcdef123456"), true, "0.1.0"},
		{"set with a leading v", "v0.1.0-rc.1", nil, false, "0.1.0-rc.1"},
		{"set pre-release", "0.1.0-rc.1", buildInfo("(devel)"), true, "0.1.0-rc.1"},

		// FR-004: not set (empty or the placeholder dev) and Go recorded a clean release.
		{"go install at a tag", "", buildInfo("v0.1.0"), true, "0.1.0"},
		{"dev placeholder, clean tag", "dev", buildInfo("v0.1.0"), true, "0.1.0"},
		{"clean pre-release tag", "dev", buildInfo("v0.1.0-rc.1"), true, "0.1.0-rc.1"},

		// FR-005: commits after a stable tag or local changes give the next patch with -dev.
		{"dirty at a stable tag", "dev", buildInfo("v0.1.0+dirty"), true, "0.1.1-dev"},
		{"commits after a stable tag", "dev", buildInfo("v0.1.1-0.20261214120000-abcdef123456"), true, "0.1.1-dev"},
		{"commits after a stable tag, dirty", "dev", buildInfo("v0.1.1-0.20261214120000-abcdef123456+dirty"), true, "0.1.1-dev"},
		{"commits after 1.9.9", "", buildInfo("v1.9.10-0.20261214120000-abcdef123456"), true, "1.9.10-dev"},

		// FR-005: after a pre-release, the pre-release gets .dev.
		{"commits after a pre-release", "dev", buildInfo("v0.1.0-rc.1.0.20261214120000-abcdef123456"), true, "0.1.0-rc.1.dev"},
		{"commits after a pre-release, dirty", "dev", buildInfo("v0.1.0-rc.1.0.20261214120000-abcdef123456+dirty"), true, "0.1.0-rc.1.dev"},
		{"dirty at a pre-release tag", "dev", buildInfo("v0.1.0-rc.1+dirty"), true, "0.1.0-rc.1.dev"},
		{"pre-release ending in 0", "dev", buildInfo("v0.1.0-rc.0.0.20261214120000-abcdef123456"), true, "0.1.0-rc.0.dev"},

		// FR-005: nothing to start from gives 0.0.0-dev.
		{"no tag yet", "dev", buildInfo("v0.0.0-20261214120000-abcdef123456"), true, "0.0.0-dev"},
		{"no tag yet, dirty", "dev", buildInfo("v0.0.0-20261214120000-abcdef123456+dirty"), true, "0.0.0-dev"},
		{"devel", "dev", buildInfo("(devel)"), true, "0.0.0-dev"},
		{"empty recorded version", "", buildInfo(""), true, "0.0.0-dev"},
		{"no build information", "dev", nil, false, "0.0.0-dev"},
		{"not a version", "dev", buildInfo("main"), true, "0.0.0-dev"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := resolveVersion(c.set, c.info, c.ok); got != c.want {
				t.Errorf("resolveVersion(%q, %v) = %q, want %q", c.set, c.info, got, c.want)
			}
		})
	}
}

// TestResolveVersionSetNeverDev checks that a version given at build time is
// reported as given, never turned into a development version.
//
// Spec: 003/FR-003
func TestResolveVersionSetNeverDev(t *testing.T) {
	for _, set := range []string{"0.1.0", "1.2.3", "0.1.0-rc.1", "2.0.0-beta.3"} {
		for _, info := range []*debug.BuildInfo{nil, buildInfo("(devel)"), buildInfo("v9.9.9+dirty")} {
			got := resolveVersion(set, info, info != nil)
			if got != set || strings.HasSuffix(got, "-dev") || strings.HasSuffix(got, ".dev") {
				t.Errorf("resolveVersion(%q, %v) = %q, want %q", set, info, got, set)
			}
		}
	}
}

// TestVersionCommand checks the output of `aprumo version`.
//
// Spec: 003/FR-001
func TestVersionCommand(t *testing.T) {
	defer func(v string) { version = v }(version)
	version = "1.2.3"

	var stdout, stderr bytes.Buffer
	code := run([]string{"version"}, &stdout, &stderr)
	if code != exitOK {
		t.Errorf("exit code = %d, want %d", code, exitOK)
	}
	if got, want := stdout.String(), "aprumo 1.2.3\n"; got != want {
		t.Errorf("stdout = %q, want %q", got, want)
	}
	if stderr.Len() != 0 {
		t.Errorf("stderr = %q, want nothing", stderr.String())
	}
}

// TestVersionInReport checks that the audit report shows the same version as
// `aprumo version`, in the text header and in the JSON report.
//
// Spec: 003/FR-002
func TestVersionInReport(t *testing.T) {
	defer func(v string) { version = v }(version)
	version = "1.2.3"

	var out, errOut bytes.Buffer
	run([]string{"version"}, &out, &errOut)
	shown := strings.TrimPrefix(strings.TrimSpace(out.String()), "aprumo ")

	jsonPath := filepath.Join(t.TempDir(), "report.json")
	var stdout, stderr bytes.Buffer
	code := run([]string{"audit", "--json", jsonPath, fixture("clean")}, &stdout, &stderr)
	if code != exitOK {
		t.Fatalf("exit code = %d, stderr = %s", code, stderr.String())
	}
	if header := strings.SplitN(stdout.String(), "\n", 2)[0]; !strings.HasPrefix(header, "Aprumo "+shown+" ") {
		t.Errorf("text header = %q, want it to start with %q", header, "Aprumo "+shown+" ")
	}
	data, err := os.ReadFile(jsonPath)
	if err != nil {
		t.Fatal(err)
	}
	var rep struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal(data, &rep); err != nil {
		t.Fatal(err)
	}
	if rep.Version != shown {
		t.Errorf("JSON version = %q, want %q", rep.Version, shown)
	}
}
