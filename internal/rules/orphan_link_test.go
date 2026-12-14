package rules

import (
	"reflect"
	"testing"

	"github.com/rafaelltlins/aprumo/internal/core"
)

func link(raw string, line int) core.Link {
	l := core.Link{Raw: raw, Where: core.Location{Path: "tests/NameTests.cs", Line: line}}
	if linkKeyLike(raw) {
		l.Key = raw
	}
	return l
}

// linkKeyLike mirrors the scanner: only "<key>/FR-NNN" values get a Key.
func linkKeyLike(raw string) bool { return len(raw) > 4 && raw[0] >= '0' && raw[0] <= '9' }

// Spec: 001/FR-009
func TestOrphanLink(t *testing.T) {
	features := []core.Feature{{Key: "001", Requirements: []core.Requirement{
		req("001", "FR-001", 7), req("001", "FR-002", 8),
	}}}
	finding := func(line int, subject, raw, msg string) core.Finding {
		return core.Finding{
			Rule:    core.RuleOrphanTest,
			Where:   core.Location{Path: "tests/NameTests.cs", Line: line},
			Subject: subject,
			Related: []string{raw},
			Message: msg,
		}
	}

	tests := []struct {
		name  string
		tests []core.Test
		want  []core.Finding
	}{
		{
			name:  "missing requirement",
			tests: []core.Test{{Name: "A.T1", Links: []core.Link{link("001/FR-099", 9)}}},
			want:  []core.Finding{finding(9, "A.T1", "001/FR-099", "Test links to 001/FR-099, which does not exist.")},
		},
		{
			name:  "missing feature",
			tests: []core.Test{{Name: "A.T1", Links: []core.Link{link("002/FR-001", 9)}}},
			want:  []core.Finding{finding(9, "A.T1", "002/FR-001", "Test links to 002/FR-001, which does not exist.")},
		},
		{
			name:  "malformed value",
			tests: []core.Test{{Name: "A.T1", Links: []core.Link{link("FR-002", 4)}}},
			want: []core.Finding{finding(4, "A.T1", "FR-002",
				`Test link "FR-002" is malformed; expected <feature>/FR-NNN, for example 001/FR-003.`)},
		},
		{
			name:  "one valid and one dangling link",
			tests: []core.Test{{Name: "A.T1", Links: []core.Link{link("001/FR-001", 8), link("001/FR-099", 9)}}},
			want:  []core.Finding{finding(9, "A.T1", "001/FR-099", "Test links to 001/FR-099, which does not exist.")},
		},
		{
			name:  "duplicate link counted once",
			tests: []core.Test{{Name: "A.T1", Links: []core.Link{link("001/FR-099", 9), link("001/FR-099", 10)}}},
			want:  []core.Finding{finding(9, "A.T1", "001/FR-099", "Test links to 001/FR-099, which does not exist.")},
		},
		{
			name:  "all links resolve",
			tests: []core.Test{{Name: "A.T1", Links: []core.Link{link("001/FR-001", 8), link("001/FR-002", 9)}}},
			want:  nil,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := OrphanLink{}.Check(core.Input{Features: features, Tests: tc.tests})
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("findings =\n%+v\nwant\n%+v", got, tc.want)
			}
		})
	}
	if id := (OrphanLink{}).ID(); id != core.RuleOrphanTest {
		t.Errorf("ID() = %q", id)
	}
}
