package results

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func files(t *testing.T, s *Source) []string {
	t.Helper()
	res, err := s.Results()
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	var out []string
	for _, r := range res {
		if !seen[r.Source.Path] {
			seen[r.Source.Path] = true
			out = append(out, r.Source.Path)
		}
	}
	if !reflect.DeepEqual(out, s.InputFiles()) {
		t.Errorf("InputFiles = %v, want %v", s.InputFiles(), out)
	}
	return out
}

// Spec: 001/FR-006
func TestDefaultDiscovery(t *testing.T) {
	// *.trx anywhere (but not under bin/), JUnit *.xml only under TestResults,
	// other XML under TestResults ignored.
	got := files(t, New(filepath.Join("testdata", "repo")))
	want := []string{"ci/TestResults/junit.xml", "tests/A/TestResults/run.trx"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("files = %v, want %v", got, want)
	}
}

// Spec: 001/FR-006
func TestGlobs(t *testing.T) {
	s := &Source{Root: filepath.Join("testdata", "repo"), Globs: []string{"docs/*.xml"}}
	if got := files(t, s); !reflect.DeepEqual(got, []string{"docs/junit-elsewhere.xml"}) {
		t.Errorf("files = %v", got)
	}

	// With globs, every matched file must be a result file.
	s = &Source{Root: filepath.Join("testdata", "repo"), Globs: []string{"**/coverage.xml"}}
	if _, err := s.Results(); err == nil || !strings.Contains(err.Error(), "ci/TestResults/coverage.xml: not a TRX or JUnit XML") {
		t.Errorf("error = %v", err)
	}

	// No file found is not an error.
	s = &Source{Root: filepath.Join("testdata", "repo"), Globs: []string{"none/*.trx"}}
	if res, err := s.Results(); err != nil || len(res) != 0 {
		t.Errorf("Results = %v, %v; want none", res, err)
	}
}

// Spec: 001/FR-006
func TestUnparsableFileIsAnError(t *testing.T) {
	_, err := New(filepath.Join("testdata", "bad")).Results()
	if err == nil || !strings.Contains(err.Error(), "TestResults/broken.xml") {
		t.Errorf("error = %v, want one naming TestResults/broken.xml", err)
	}
}
