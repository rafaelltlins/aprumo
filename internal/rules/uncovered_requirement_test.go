package rules

import (
	"reflect"
	"testing"

	"github.com/rafaelltlins/aprumo/internal/core"
)

func req(feature, id string, line int) core.Requirement {
	return core.Requirement{Feature: feature, ID: id, Where: core.Location{Path: "specs/" + feature + "-x/spec.md", Line: line}}
}

func linked(name string, keys ...string) core.Test {
	t := core.Test{Name: name, Where: core.Location{Path: "tests/T.cs", Line: 1}}
	for _, k := range keys {
		t.Links = append(t.Links, core.Link{Raw: k, Key: k, Where: t.Where})
	}
	return t
}

// Spec: 001/FR-008
func TestUncoveredRequirement(t *testing.T) {
	sample := []core.Feature{{Key: "001", Requirements: []core.Requirement{
		req("001", "FR-001", 7), req("001", "FR-002", 8), req("001", "FR-003", 9),
	}}}

	tests := []struct {
		name     string
		features []core.Feature
		tests    []core.Test
		want     []core.Finding
	}{
		{
			name:     "requirement without test",
			features: sample,
			tests:    []core.Test{linked("A.T1", "001/FR-001"), linked("A.T2", "001/FR-002")},
			want: []core.Finding{{
				Rule:    core.RuleRequirementWithoutTest,
				Where:   core.Location{Path: "specs/001-x/spec.md", Line: 9},
				Subject: "001/FR-003",
				Message: "Requirement 001/FR-003 has no linked test.",
			}},
		},
		{
			name:     "every requirement linked",
			features: sample,
			tests:    []core.Test{linked("A.T1", "001/FR-001", "001/FR-002"), linked("A.T2", "001/FR-003")},
			want:     nil,
		},
		{
			name:     "malformed link covers nothing",
			features: []core.Feature{{Key: "001", Requirements: []core.Requirement{req("001", "FR-001", 7)}}},
			tests:    []core.Test{{Name: "A.T1", Links: []core.Link{{Raw: "FR-001"}}}},
			want: []core.Finding{{
				Rule: core.RuleRequirementWithoutTest, Where: core.Location{Path: "specs/001-x/spec.md", Line: 7},
				Subject: "001/FR-001", Message: "Requirement 001/FR-001 has no linked test.",
			}},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := UncoveredRequirement{}.Check(core.Input{Features: tc.features, Tests: tc.tests})
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("findings =\n%+v\nwant\n%+v", got, tc.want)
			}
		})
	}
}

// Spec: 001/FR-002
// Spec: 001/FR-008
func TestUncoveredRequirementSameIDInTwoFeatures(t *testing.T) {
	// A link to 001/FR-001 must not cover 002/FR-001.
	features := []core.Feature{
		{Key: "001", Requirements: []core.Requirement{req("001", "FR-001", 3)}},
		{Key: "002", Requirements: []core.Requirement{req("002", "FR-001", 3)}},
	}
	got := UncoveredRequirement{}.Check(core.Input{Features: features, Tests: []core.Test{linked("A.T", "001/FR-001")}})
	if len(got) != 1 || got[0].Subject != "002/FR-001" {
		t.Errorf("findings = %+v, want only 002/FR-001", got)
	}
}

// Spec: 001/FR-008
func TestUncoveredRequirementWithoutTestProject(t *testing.T) {
	// No tests at all: every requirement is reported.
	features := []core.Feature{{Key: "001", Requirements: []core.Requirement{req("001", "FR-001", 3), req("001", "FR-002", 4)}}}
	got := UncoveredRequirement{}.Check(core.Input{Features: features})
	if len(got) != 2 || got[0].Subject != "001/FR-001" || got[1].Subject != "001/FR-002" {
		t.Errorf("findings = %+v, want 001/FR-001 and 001/FR-002", got)
	}
	if id := (UncoveredRequirement{}).ID(); id != core.RuleRequirementWithoutTest {
		t.Errorf("ID() = %q", id)
	}
}
