package core

import "testing"

// Spec: 002/FR-002
func TestParseLink(t *testing.T) {
	where := Location{Path: "a_test.go", Line: 3}
	tests := []struct {
		raw     string
		wantKey string
	}{
		{"001/FR-003", "001/FR-003"},
		{"20260319-143022/FR-010", "20260319-143022/FR-010"},
		{"001/FR-1000", "001/FR-1000"},
		{"FR-003", ""},                 // no feature key
		{"01/FR-003", ""},              // key too short
		{"001/fr-003", ""},             // lower case
		{"001/FR-003, 001/FR-004", ""}, // one value per link
		{"", ""},
	}
	for _, tc := range tests {
		got := ParseLink(tc.raw, where)
		if got.Raw != tc.raw || got.Key != tc.wantKey || got.Where != where {
			t.Errorf("ParseLink(%q) = %+v, want Raw %q, Key %q", tc.raw, got, tc.raw, tc.wantKey)
		}
	}
}

// Spec: 002/FR-002
func TestDedupeLinks(t *testing.T) {
	in := []Link{
		{Raw: "001/FR-002", Where: Location{Line: 1}},
		{Raw: "001/FR-001", Where: Location{Line: 2}},
		{Raw: "001/FR-002", Where: Location{Line: 3}},
	}
	got := DedupeLinks(in)
	if len(got) != 2 || got[0].Raw != "001/FR-001" || got[1].Raw != "001/FR-002" || got[1].Where.Line != 1 {
		t.Errorf("DedupeLinks = %+v, want 001/FR-001 then the first 001/FR-002", got)
	}
}
