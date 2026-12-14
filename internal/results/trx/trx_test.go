package trx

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

// Spec: 001/FR-006
// Spec: 001/FR-011
func TestReadOutcomes(t *testing.T) {
	got, err := read(t, "outcomes.trx")
	if err != nil {
		t.Fatal(err)
	}
	type row struct {
		Name    string
		Outcome core.Outcome
	}
	var rows []row
	for _, r := range got {
		rows = append(rows, row{r.Name, r.Outcome})
		if r.Source != (core.Location{Path: "TestResults/outcomes.trx"}) {
			t.Errorf("%s: Source = %v, want the file with line 0", r.Name, r.Source)
		}
	}
	const c = "App.Tests.OutcomeTests."
	want := []row{
		{c + "Passes", core.OutcomePassed},
		{c + "Fails", core.OutcomeFailed},
		{c + "Errors", core.OutcomeFailed},
		{c + "TimesOut", core.OutcomeFailed},
		{c + "Aborts", core.OutcomeFailed},
		{c + "Skipped", core.OutcomeSkipped},
		{c + "Inconclusive", core.OutcomeOther},
		{c + "Pending", core.OutcomeOther},
		// Argument lists and the assembly part of className are dropped.
		{c + "Theory", core.OutcomePassed},
		{c + "Theory", core.OutcomeFailed},
		{"App.Tests.Outer+Nested.Inner", core.OutcomePassed},
		// A data-driven parent and each of its rows.
		{c + "Rows", core.OutcomeFailed},
		{c + "Rows", core.OutcomePassed},
		{c + "Rows", core.OutcomeFailed},
	}
	if !reflect.DeepEqual(rows, want) {
		t.Errorf("results =\n%v\nwant\n%v", rows, want)
	}
}

// Spec: 001/FR-006
func TestReadErrors(t *testing.T) {
	for name, want := range map[string]string{
		"malformed.trx":  "TestResults/malformed.trx:",
		"unknown-id.trx": `no test definition for testId "zz"`,
	} {
		if _, err := read(t, name); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: error = %v, want it to contain %q", name, err, want)
		}
	}
}
