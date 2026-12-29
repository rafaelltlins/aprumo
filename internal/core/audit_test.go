package core

import (
	"errors"
	"reflect"
	"testing"
)

type fakeSpecs struct {
	set SpecSet
	err error
}

func (f fakeSpecs) Load() (SpecSet, error) { return f.set, f.err }

type fakeTests struct{ tests []Test }

func (f fakeTests) Tests() ([]Test, error) { return f.tests, nil }

type fakeCheck struct {
	id       RuleID
	findings []Finding
}

func (c fakeCheck) ID() RuleID            { return c.id }
func (c fakeCheck) Check(Input) []Finding { return append([]Finding(nil), c.findings...) }

// Spec: 001/FR-016
func TestAuditorSortsFindingsAndCountsEveryRule(t *testing.T) {
	a := Auditor{
		Specs: fakeSpecs{set: SpecSet{DetectedVersion: "1.5.0"}},
		Tests: fakeTests{},
		Checks: []Check{
			fakeCheck{RuleOrphanTest, []Finding{
				{Rule: RuleOrphanTest, Where: Location{"b.cs", 3}, Subject: "B"},
			}},
			fakeCheck{RuleRequirementWithoutTest, []Finding{
				{Rule: RuleRequirementWithoutTest, Where: Location{"specs/002/spec.md", 1}, Subject: "002/FR-001"},
				{Rule: RuleRequirementWithoutTest, Where: Location{"specs/001/spec.md", 9}, Subject: "001/FR-002"},
				{Rule: RuleRequirementWithoutTest, Where: Location{"specs/001/spec.md", 4}, Subject: "001/FR-001"},
			}},
		},
		Version:          "test",
		SupportedSpecKit: "1.5.0",
	}
	r, err := a.Run()
	if err != nil {
		t.Fatal(err)
	}
	var subjects []string
	for _, f := range r.Findings {
		subjects = append(subjects, f.Subject)
	}
	if want := []string{"001/FR-001", "001/FR-002", "002/FR-001", "B"}; !reflect.DeepEqual(subjects, want) {
		t.Errorf("order = %v, want %v", subjects, want)
	}
	wantCounts := map[RuleID]int{RuleRequirementWithoutTest: 3, RuleOrphanTest: 1, RuleTaskDoneWithoutPassingTest: 0}
	if !reflect.DeepEqual(r.Counts, wantCounts) {
		t.Errorf("counts = %v, want %v", r.Counts, wantCounts)
	}
	if r.ExitCode != 1 || r.Tool != "aprumo" || r.SchemaVersion != 1 || r.SpecKit.Detected != "1.5.0" {
		t.Errorf("report header = %+v", r)
	}
}

// Spec: 001/FR-013
func TestAuditorNoFindingsExitsZero(t *testing.T) {
	r, err := Auditor{Specs: fakeSpecs{}, Tests: fakeTests{}}.Run()
	if err != nil || r.ExitCode != 0 || len(r.Findings) != 0 {
		t.Errorf("Run = %+v, %v; want exit 0 with no findings", r, err)
	}
}

// Spec: 001/FR-013
func TestAuditorStopsOnSourceError(t *testing.T) {
	boom := errors.New("boom")
	if _, err := (Auditor{Specs: fakeSpecs{err: boom}, Tests: fakeTests{}}).Run(); !errors.Is(err, boom) {
		t.Errorf("err = %v, want %v", err, boom)
	}
}

type callLog struct{ calls []string }

type loggedTests struct {
	log   *callLog
	tests []Test
}

func (l loggedTests) Tests() ([]Test, error) {
	l.log.calls = append(l.log.calls, "tests")
	return l.tests, nil
}

// loggedResults is both the result source and the entry source, like results.Source.
type loggedResults struct {
	log     *callLog
	results []TestResult
	entries []ReportEntry
}

func (l loggedResults) Results() ([]TestResult, error) {
	l.log.calls = append(l.log.calls, "results")
	return l.results, nil
}

func (l loggedResults) Entries() []ReportEntry {
	l.log.calls = append(l.log.calls, "entries")
	return l.entries
}

type fakeMatcher struct {
	log     *callLog
	got     *[]ReportEntry
	results []TestResult
	unused  []UnusedResult
}

func (m fakeMatcher) Match(entries []ReportEntry) ([]TestResult, []UnusedResult) {
	m.log.calls = append(m.log.calls, "match")
	*m.got = entries
	return m.results, m.unused
}

type captureCheck struct{ in *Input }

func (c captureCheck) ID() RuleID { return RuleOrphanTest }
func (c captureCheck) Check(in Input) []Finding {
	*c.in = in
	return nil
}

// Spec: 004/FR-018
func TestAuditorMatchersAddToTheResults(t *testing.T) {
	log := &callLog{}
	var in Input
	var got []ReportEntry
	own := TestResult{Name: "N.A", Outcome: OutcomePassed}
	matched := TestResult{Name: "a.test.js > x", Outcome: OutcomeFailed}
	unused := UnusedResult{Test: "a.test.js > y", Reason: "Because."}
	entries := []ReportEntry{{Title: "x"}}
	res := loggedResults{log: log, results: []TestResult{own}, entries: entries}
	a := Auditor{
		Specs:    fakeSpecs{},
		Tests:    loggedTests{log: log},
		Results:  res,
		Entries:  res,
		Matchers: []ResultMatcher{fakeMatcher{log, &got, []TestResult{matched}, []UnusedResult{unused}}},
		Checks:   []Check{captureCheck{&in}},
	}
	if _, err := a.Run(); err != nil {
		t.Fatal(err)
	}
	if want := []string{"tests", "results", "entries", "match"}; !reflect.DeepEqual(log.calls, want) {
		t.Errorf("calls = %v, want %v", log.calls, want)
	}
	if !reflect.DeepEqual(got, entries) {
		t.Errorf("entries = %v, want %v", got, entries)
	}
	if want := []TestResult{own, matched}; !reflect.DeepEqual(in.Results, want) {
		t.Errorf("results = %v, want %v", in.Results, want)
	}
	if want := []UnusedResult{unused}; !reflect.DeepEqual(in.Unused, want) {
		t.Errorf("unused = %v, want %v", in.Unused, want)
	}
}

// Spec: 004/FR-018
func TestAuditorWithoutMatchersOrEntries(t *testing.T) {
	log := &callLog{}
	var in Input
	own := []TestResult{{Name: "N.A", Outcome: OutcomePassed}}
	res := loggedResults{log: log, results: own, entries: []ReportEntry{{Title: "x"}}}
	a := Auditor{Specs: fakeSpecs{}, Tests: fakeTests{}, Results: res, Entries: res, Checks: []Check{captureCheck{&in}}}
	if _, err := a.Run(); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(in.Results, own) || in.Unused != nil {
		t.Errorf("input = %+v, want only the source's results", in)
	}

	// Without an entry source a matcher is still asked: it explains missing results.
	got := []ReportEntry{{}}
	a.Entries = nil
	a.Matchers = []ResultMatcher{fakeMatcher{log: log, got: &got}}
	if _, err := a.Run(); err != nil || got != nil {
		t.Errorf("entries = %v, %v; want none", got, err)
	}
}
