package rules

import (
	"reflect"
	"testing"

	"github.com/rafaelltlins/aprumo/internal/core"
)

func task(id string, done bool, desc string, cites ...string) core.Task {
	return core.Task{
		Feature: "001", ID: id, Done: done, Description: desc, Cites: cites,
		Where: core.Location{Path: "specs/001-x/tasks.md", Line: 5},
	}
}

func result(name string, o core.Outcome) core.TestResult {
	return core.TestResult{Name: name, Outcome: o, Source: core.Location{Path: "TestResults/run.trx"}}
}

// Spec: 001/FR-010
// Spec: 001/FR-011
func TestUnprovenTask(t *testing.T) {
	reqs := []core.Requirement{req("001", "FR-001", 7), req("001", "FR-002", 8), req("001", "FR-003", 9)}
	tests := []core.Test{
		linked("A.Passes", "001/FR-001"),
		linked("A.Fails", "001/FR-002"),
		linked("A.Skipped", "001/FR-003"),
	}
	results := []core.TestResult{
		result("A.Passes", core.OutcomePassed),
		result("A.Fails", core.OutcomeFailed),
		result("A.Skipped", core.OutcomeSkipped),
		result("A.Removed", core.OutcomePassed), // a test no longer in the source: ignored
	}
	finding := func(id string, related ...string) core.Finding {
		return core.Finding{
			Rule:    core.RuleTaskDoneWithoutPassingTest,
			Where:   core.Location{Path: "specs/001-x/tasks.md", Line: 5},
			Subject: "001/" + id,
			Related: related,
		}
	}

	cases := []struct {
		name    string
		task    core.Task
		tests   []core.Test
		results []core.TestResult
		want    []core.Finding
	}{
		{"passing evidence", task("T001", true, "[FR-001] Do", "FR-001"), tests, results, nil},
		{"failing test", task("T002", true, "Do", "FR-002"), tests, results, []core.Finding{finding("T002", "001/FR-002")}},
		{"skipped test", task("T003", true, "Do", "FR-003"), tests, results, []core.Finding{finding("T003", "001/FR-003")}},
		{"no result", task("T004", true, "Do", "FR-001"), tests, nil, []core.Finding{finding("T004", "001/FR-001")}},
		{"no linked test", task("T005", true, "Do", "FR-001"), nil, results, []core.Finding{finding("T005", "001/FR-001")}},
		{"partial evidence", task("T006", true, "Do", "FR-001", "FR-002", "FR-003"), tests, results,
			[]core.Finding{finding("T006", "001/FR-002", "001/FR-003")}},
		{"missing requirement", task("T007", true, "Do", "FR-001", "FR-099"), tests, results,
			[]core.Finding{finding("T007", "001/FR-099")}},
		{"no cites", task("T008", true, "Write docs"), tests, results, nil},
		{"pending task", task("T009", false, "Do", "FR-002"), tests, results, nil},
		{"one passing test is enough", task("T010", true, "Do", "FR-002"),
			append([]core.Test{linked("A.AlsoFR2", "001/FR-002")}, tests...),
			append([]core.TestResult{result("A.AlsoFR2", core.OutcomePassed)}, results...), nil},
		{"aggregate across entries", task("T011", true, "Do", "FR-001"), tests,
			append([]core.TestResult{result("A.Passes", core.OutcomeFailed)}, results...), // e.g. JUnit says failed
			[]core.Finding{finding("T011", "001/FR-001")}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in := core.Input{
				Features: []core.Feature{{Key: "001", Requirements: reqs, Tasks: []core.Task{tc.task}}},
				Tests:    tc.tests,
				Results:  tc.results,
			}
			got := UnprovenTask{}.Check(in)
			for i := range got {
				got[i].Description, got[i].Message = "", "" // checked below
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("findings =\n%+v\nwant\n%+v", got, tc.want)
			}
		})
	}
	if id := (UnprovenTask{}).ID(); id != core.RuleTaskDoneWithoutPassingTest {
		t.Errorf("ID() = %q", id)
	}
}

// Spec: 001/FR-010
func TestUnprovenTaskDescriptionAndMessage(t *testing.T) {
	in := core.Input{Features: []core.Feature{{
		Key:          "001",
		Requirements: []core.Requirement{req("001", "FR-003", 9), req("001", "FR-004", 10)},
		Tasks: []core.Task{
			task("T005", true, "[P] [US1] [FR-003] [FR-004] Normalize names in src/Name.cs", "FR-003", "FR-004"),
			task("T006", true, "[US1] [FR-003] Trim", "FR-003"),
		},
	}}}
	got := UnprovenTask{}.Check(in)
	if len(got) != 2 {
		t.Fatalf("got %d findings, want 2", len(got))
	}
	// The markers are left out of Description, and Message uses only the finding's fields.
	if got[0].Description != "Normalize names in src/Name.cs" || got[1].Description != "Trim" {
		t.Errorf("descriptions = %q, %q", got[0].Description, got[1].Description)
	}
	want := []string{
		`Task 001/T005 "Normalize names in src/Name.cs" is done, but 001/FR-003, 001/FR-004 have no passing test.`,
		`Task 001/T006 "Trim" is done, but 001/FR-003 has no passing test.`,
	}
	if got[0].Message != want[0] || got[1].Message != want[1] {
		t.Errorf("messages = %q, want %q", []string{got[0].Message, got[1].Message}, want)
	}
}

// Spec: 004/FR-014
// Spec: 004/FR-018
func TestUnprovenTaskReasons(t *testing.T) {
	reqs := []core.Requirement{req("001", "FR-001", 7), req("001", "FR-002", 8)}
	tests := []core.Test{ // sorted by name, as TestSources returns them
		linked("a", "001/FR-001"),
		linked("b", "001/FR-002", "001/FR-001"),
		linked("c", "001/FR-002"),
		linked("d", "001/FR-099"),
	}
	unused := []core.UnusedResult{
		{Test: "a", Reason: "Same."},
		{Test: "b", Reason: "First of b."},
		{Test: "b", Reason: "Second of b."},
		{Test: "c", Reason: "Same."},
		{Test: "d", Reason: "Other requirement."},
	}
	for _, c := range []struct {
		name   string
		cites  []string
		unused []core.UnusedResult
		result []core.TestResult
		want   string
	}{
		{"no reasons", []string{"FR-001"}, nil, nil, `Task 001/T001 "Do" is done, but 001/FR-001 has no passing test.`},
		{"in test order, equal ones once", []string{"FR-001", "FR-002"}, unused, nil,
			`Task 001/T001 "Do" is done, but 001/FR-001, 001/FR-002 have no passing test. Same. First of b. Second of b.`},
		{"tests of other requirements do not count", []string{"FR-002"}, unused, nil,
			`Task 001/T001 "Do" is done, but 001/FR-002 has no passing test. First of b. Second of b. Same.`},
		{"a test without a reason next to one with it", []string{"FR-001"}, unused[:1], []core.TestResult{result("b", core.OutcomeFailed)},
			`Task 001/T001 "Do" is done, but 001/FR-001 has no passing test. Same.`},
		{"proven by another test", []string{"FR-001"}, unused[:1], []core.TestResult{result("b", core.OutcomePassed)}, ""},
	} {
		in := core.Input{
			Features: []core.Feature{{Key: "001", Requirements: reqs, Tasks: []core.Task{task("T001", true, "Do", c.cites...)}}},
			Tests:    tests, Results: c.result, Unused: c.unused,
		}
		got := ""
		for _, f := range (UnprovenTask{}).Check(in) {
			got += f.Message
		}
		if got != c.want {
			t.Errorf("%s:\n got %s\nwant %s", c.name, got, c.want)
		}
	}
}
