package junit

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/rafaelltlins/aprumo/internal/core"
)

func read(t *testing.T, name string) ([]core.TestResult, error) {
	t.Helper()
	f, err := os.Open(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	return Read("TestResults/"+name, f)
}

type row struct {
	Name    string
	Outcome core.Outcome
}

func rows(t *testing.T, name string) []row {
	t.Helper()
	got, err := read(t, name)
	if err != nil {
		t.Fatal(err)
	}
	var out []row
	for _, r := range got {
		out = append(out, row{r.Name, r.Outcome})
		if r.Source != (core.Location{Path: "TestResults/" + name}) {
			t.Errorf("%s: Source = %v", r.Name, r.Source)
		}
	}
	return out
}

// Spec: 001/FR-006
// Spec: 001/FR-011
func TestReadTestsuites(t *testing.T) {
	const c = "App.Tests.OutcomeTests."
	want := []row{
		{c + "Passes", core.OutcomePassed},
		{c + "Fails", core.OutcomeFailed},
		{c + "Errors", core.OutcomeFailed},
		{c + "Skipped", core.OutcomeSkipped},
		{c + "Theory", core.OutcomePassed},
		{c + "Theory", core.OutcomeFailed},
		// A name that already starts with the class is not doubled.
		{"App.Tests.Outer+Nested.Inner", core.OutcomePassed},
		// Suites nested in suites are read too.
		{"App.Tests.Deep.Down", core.OutcomePassed},
	}
	if got := rows(t, "testsuites.xml"); !reflect.DeepEqual(got, want) {
		t.Errorf("results =\n%v\nwant\n%v", got, want)
	}
}

// Spec: 001/FR-006
func TestReadTestsuiteRoot(t *testing.T) {
	want := []row{
		{"App.Tests.OutcomeTests.Passes", core.OutcomePassed},
		{"App.Tests.OutcomeTests.Fails", core.OutcomeFailed},
	}
	if got := rows(t, "testsuite.xml"); !reflect.DeepEqual(got, want) {
		t.Errorf("results = %v, want %v", got, want)
	}
}

// Spec: 001/FR-006
func TestReadErrors(t *testing.T) {
	for name, want := range map[string]string{
		"malformed.xml": "TestResults/malformed.xml:",
		"not-junit.xml": `root element <project> is not <testsuites> or <testsuite>`,
	} {
		if _, err := read(t, name); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: error = %v, want it to contain %q", name, err, want)
		}
	}
}

// Spec: 002/FR-007
func TestReadGoSubtests(t *testing.T) {
	// gotestsum writes Go subtests as "TestX/case": they count toward TestX.
	const p = "example.com/app/name."
	want := []row{
		{p + "TestParse", core.OutcomeFailed},
		{p + "TestParse", core.OutcomeFailed},
		{p + "TestParse", core.OutcomePassed},
		{p + "TestTrim", core.OutcomePassed},
	}
	if got := rows(t, "gotestsum.xml"); !reflect.DeepEqual(got, want) {
		t.Errorf("rows = %v, want %v", got, want)
	}
}
