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
