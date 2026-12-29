package javascript

import (
	"strings"
	"testing"

	"github.com/rafaelltlins/aprumo/internal/core"
)

const (
	isLink    = "link"
	malformed = "malformed"
	ignored   = "ignored"
)

func classify(links []declared) string {
	switch {
	case len(links) == 0:
		return ignored
	case links[0].link.Key != "":
		return isLink
	}
	return malformed
}

// Spec: 004/FR-003
// Spec: 004/FR-005
func TestCommentValues(t *testing.T) {
	for text, want := range map[string]string{
		" Spec: 001/FR-003":             isLink,
		"Spec:001/FR-003":               isLink,
		"  Spec:   001/FR-003  ":        isLink,
		" Spec: 20260102-030405/FR-003": isLink,
		" Spec: 1234/FR-1000":           isLink,

		" Spec: FR-003":            malformed,
		" Spec: 001/FR3":           malformed,
		" Spec: FR3":               malformed,
		" Spec: see FR-003":        malformed,
		" Spec: 001/FR-003, later": malformed,
		" Spec: 003":               malformed,
		" Spec: 001/":              malformed,
		" Spec: 001/US1":           malformed,
		" Spec: 001-user-login":    malformed,
		" Spec: 001/fr-003":        malformed,
		" spec: 001/FR-003":        malformed,
		" SPEC: 001/fr-003":        malformed,

		" Spec: see the RFC":       ignored,
		" Spec: 404 page":          ignored,
		" Spec: 2026-12-28":        ignored,
		" Spec: 12":                ignored,
		" Spec:":                   ignored,
		" Spec: FRiday":            ignored,
		" spec: 003":               ignored,
		" spec: FR-003":            ignored,
		" Specs: 001/FR-003":       ignored,
		" see Spec: 001/FR-003":    ignored,
		"/ Spec: 001/FR-003":       ignored,
		" just a note, 001/FR-003": ignored,
	} {
		var got []declared
		if d, ok := commentLink(text, core.Location{}); ok {
			got = append(got, d)
		}
		if c := classify(got); c != want {
			t.Errorf("//%s is %s, want %s", text, c, want)
		}
	}
}

// Spec: 004/FR-004
// Spec: 004/FR-005
func TestTitleValues(t *testing.T) {
	for title, want := range map[string]string{
		"[001/FR-003] rejects":        isLink,
		"rejects [001/FR-003]":        isLink,
		"[[001/FR-003]]":              isLink,
		"[20260102-030405/FR-003] ok": isLink,

		"[FR-003] rejects": malformed,
		"[001/FR3]":        malformed,
		"[FR3]":            malformed,
		"[ 001/FR-003 ]":   malformed,
		"[001/fr-003]":     malformed,
		"[x/y/FR-1]":       malformed,

		"[slow] a":          ignored,
		"[1/2]":             ignored,
		"[EN/FR]":           ignored,
		"[001]":             ignored,
		"[fr-003]":          ignored,
		"[see FR-003 here]": ignored,
		"001/FR-003":        ignored,
		"(001/FR-003)":      ignored,
		"[001/FR-003":       ignored,
	} {
		if c := classify(titleLinks(title, core.Location{})); c != want {
			t.Errorf("%q is %s, want %s", title, c, want)
		}
	}
	if got := titleLinks("[001/FR-001] a [slow] [001/FR-002]", core.Location{}); len(got) != 2 {
		t.Errorf("links = %+v, want 2", got)
	}
}

// Spec: 004/FR-020
func TestBothForms(t *testing.T) {
	const both = "; make both equal or keep only one"
	for _, c := range []struct {
		name     string
		comments []string
		title    string
		links    string // raw values, "!" before malformed ones
		mismatch string
	}{
		{"comment only", []string{"001/FR-001"}, "a", "001/FR-001", ""},
		{"title only", nil, "[001/FR-001] a", "001/FR-001", ""},
		{"equal", []string{"001/FR-001"}, "[001/FR-001] a", "001/FR-001", ""},
		{"equal in another order", []string{"001/FR-002", "001/FR-001", "001/FR-001"}, "[001/FR-001] [001/FR-002]", "001/FR-001 001/FR-002", ""},
		{"ignored text does not count", []string{"001/FR-001", "see the RFC"}, "[slow] [001/FR-001]", "001/FR-001", ""},
		{"different", []string{"001/FR-003"}, "[001/FR-004]", "", "the comment links to 001/FR-003 but the title links to 001/FR-004" + both},
		{"part missing", []string{"001/FR-004", "001/FR-003"}, "[001/FR-003]", "", "the comment links to 001/FR-003, 001/FR-004 but the title links to 001/FR-003" + both},
		{"malformed in one form", []string{"001/FR-003"}, "[FR-003]", "", "the comment links to 001/FR-003 but the title links to FR-003" + both},
		{"same malformed value in both", []string{"FR-003"}, "[FR-003]", "!FR-003", ""},
		{"wrong case in the title", []string{"001/FR-003"}, "[001/fr-003]", "001/FR-003 !001/fr-003", ""},
		{"wrong case in the marker", []string{"spec: 001/FR-003"}, "[001/FR-003]", "001/FR-003 !spec: 001/FR-003", ""},
	} {
		var comment []declared
		for _, v := range c.comments {
			if !strings.Contains(v, ":") {
				v = "Spec: " + v
			}
			if d, ok := commentLink(v, core.Location{}); ok {
				comment = append(comment, d)
			}
		}
		links, mismatch := joinForms(comment, titleLinks(c.title, core.Location{}))
		var raws []string
		for _, l := range links {
			if l.Key == "" {
				l.Raw = "!" + l.Raw
			}
			raws = append(raws, l.Raw)
		}
		if got := strings.Join(raws, " "); got != c.links || mismatch != c.mismatch {
			t.Errorf("%s:\n got %q, %q\nwant %q, %q", c.name, got, mismatch, c.links, c.mismatch)
		}
	}
}
