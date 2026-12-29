package results

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/rafaelltlins/aprumo/internal/core"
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
// Spec: 002/FR-008
func TestDefaultDiscovery(t *testing.T) {
	// *.trx anywhere (but not under bin/), JUnit *.xml and Go *.json streams
	// only under TestResults, other XML and JSON under TestResults ignored.
	got := files(t, New(filepath.Join("testdata", "repo")))
	want := []string{"ci/TestResults/go-test.json", "ci/TestResults/junit.xml", "tests/A/TestResults/run.trx"}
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
	if _, err := s.Results(); err == nil || !strings.Contains(err.Error(), "ci/TestResults/coverage.xml: not a TRX, JUnit XML or Go test JSON") {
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

// Spec: 002/FR-008
// Spec: 002/FR-013
func TestGoJSONFiles(t *testing.T) {
	root := filepath.Join("testdata", "gojson")
	// A .json file with no "{" line is a valid, empty stream.
	s := New(root)
	if res, err := s.Results(); err != nil || len(res) != 0 {
		t.Errorf("Results = %v, %v; want none", res, err)
	}
	if want := []string{"TestResults/empty.json", "TestResults/text.json"}; !reflect.DeepEqual(s.InputFiles(), want) {
		t.Errorf("InputFiles = %v, want %v", s.InputFiles(), want)
	}

	// Selected by tests.results: a Go stream is read, JSON of another kind is an error.
	s = &Source{Root: filepath.Join("testdata", "repo"), Globs: []string{"docs/*.json"}}
	if got := files(t, s); !reflect.DeepEqual(got, []string{"docs/go-elsewhere.json"}) {
		t.Errorf("files = %v", got)
	}
	for glob, want := range map[string]string{
		"**/settings.json": "ci/TestResults/settings.json: not a TRX, JUnit XML or Go test JSON result file",
		"*.txt":            "notes.txt: not a TRX, JUnit XML or Go test JSON result file",
	} {
		r := filepath.Join("testdata", "repo")
		if glob == "*.txt" {
			r = root
		}
		if _, err := (&Source{Root: r, Globs: []string{glob}}).Results(); err == nil || err.Error() != want {
			t.Errorf("%s: err = %v, want %s", glob, err, want)
		}
	}

	// A corrupt stream is an error in both modes.
	for _, globs := range [][]string{nil, {"**/*.json"}} {
		_, err := (&Source{Root: filepath.Join("testdata", "badjson"), Globs: globs}).Results()
		if err == nil || !strings.HasPrefix(err.Error(), "TestResults/corrupt.json:2: ") {
			t.Errorf("globs %v: err = %v, want TestResults/corrupt.json:2: …", globs, err)
		}
	}
}

// Spec: 002/FR-011
func TestExclude(t *testing.T) {
	ex, err := core.NewExclusion([]string{"ci"})
	if err != nil {
		t.Fatal(err)
	}
	s := &Source{Root: filepath.Join("testdata", "repo"), Exclude: ex}
	if got := files(t, s); !reflect.DeepEqual(got, []string{"tests/A/TestResults/run.trx"}) {
		t.Errorf("files = %v", got)
	}
	// Exclusion wins: a glob that selects only excluded files reads nothing, and
	// the non-result coverage.xml it would have rejected is not even opened.
	s = &Source{Root: filepath.Join("testdata", "repo"), Globs: []string{"ci/**"}, Exclude: ex}
	if res, err := s.Results(); err != nil || len(res) != 0 {
		t.Errorf("Results = %v, %v; want none", res, err)
	}
}

// Spec: 004/FR-018
func TestEntriesOfTheLastRead(t *testing.T) {
	s := New(filepath.Join("testdata", "repo"))
	if got := s.Entries(); got != nil {
		t.Errorf("Entries before Results = %v", got)
	}
	var first int
	for run := 0; run < 2; run++ { // a second call replaces the entries
		if _, err := s.Results(); err != nil {
			t.Fatal(err)
		}
		got := s.Entries()
		if len(got) == 0 {
			t.Fatal("no entries")
		}
		for _, e := range got { // TRX and Go files have none
			if e.Source.Path != "ci/TestResults/junit.xml" {
				t.Errorf("entry from %s", e.Source.Path)
			}
		}
		if run == 0 {
			first = len(got)
		} else if len(got) != first {
			t.Errorf("%d entries after a second read, want %d", len(got), first)
		}
	}
}
