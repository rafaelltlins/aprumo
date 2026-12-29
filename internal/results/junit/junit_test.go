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
	res, _, err := Read("TestResults/"+name, f)
	return res, err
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

// Spec: 004/FR-018
func TestReadEntriesAsWritten(t *testing.T) {
	const node = `<testsuites>
  <testcase name="first" classname="test"/>
  <testsuite name="a (b/c)">
    <testsuite name="deep"><testcase name="x > y (z), &quot;q&quot;" classname="a (b/c).deep" file="/repo/a.test.js"/></testsuite>
    <testcase name="two&#10;lines" classname="a (b/c)"><skipped type="todo"/><failure/></testcase>
    <testcase name="later"><skipped/></testcase>
  </testsuite>
  <testsuite name="b"><properties><testcase name="not a test"/></properties></testsuite>
</testsuites>`
	src := core.Location{Path: "r.xml"}
	want := []core.ReportEntry{
		{Class: "test", Title: "first", Outcome: core.OutcomePassed},
		{Title: "a (b/c)", Group: true, Outcome: core.OutcomeOther},
		{Title: "deep", Suites: []string{"a (b/c)"}, Group: true, Outcome: core.OutcomeOther},
		{Class: "a (b/c).deep", Title: `x > y (z), "q"`, File: "/repo/a.test.js", Suites: []string{"a (b/c)", "deep"}, Outcome: core.OutcomePassed},
		{Class: "a (b/c)", Title: "two\nlines", Suites: []string{"a (b/c)"}, Outcome: core.OutcomeFailed},
		{Title: "later", Suites: []string{"a (b/c)"}, Outcome: core.OutcomeSkipped},
		{Title: "b", Group: true, Outcome: core.OutcomeOther},
	}
	for i := range want {
		want[i].PlainRoot, want[i].Source = true, src
	}
	_, got, err := Read("r.xml", strings.NewReader(node))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != len(want) {
		t.Fatalf("%d entries, want %d: %+v", len(got), len(want), got)
	}
	for i := range want {
		if !reflect.DeepEqual(got[i], want[i]) {
			t.Errorf("entry %d =\n%+v\nwant\n%+v", i, got[i], want[i])
		}
	}
}

// Spec: 004/FR-018
func TestReadEntriesRoot(t *testing.T) {
	for xml, want := range map[string]core.ReportEntry{
		`<testsuites tests="1"><testcase name="x"/></testsuites>`: {Title: "x", Outcome: core.OutcomePassed},
		`<testsuites name="n"><testcase name="x"/></testsuites>`:  {Title: "x", Outcome: core.OutcomePassed},
		`<testsuite><testcase name="x"/></testsuite>`:             {Title: "x", Suites: []string{""}, PlainRoot: true, Outcome: core.OutcomePassed},
	} {
		_, got, err := Read("r.xml", strings.NewReader(xml))
		want.Source = core.Location{Path: "r.xml"}
		if err != nil || len(got) == 0 || !reflect.DeepEqual(got[len(got)-1], want) {
			t.Errorf("%s: entries = %+v, %v; want last %+v", xml, got, err, want)
		}
	}
}
