package core

import (
	"regexp"
	"sort"
)

// linkValueRe is the well-formed link value: "<feature key>/<requirement ID>"
// (spec 001 conventions §4; spec 002 conventions G1).
var linkValueRe = regexp.MustCompile(`^(\d{3,}|\d{8}-\d{6})/(FR-\d{3,})$`)

// ParseLink builds a link from a value as an adapter read it. Key is the
// requirement key when raw is well-formed, and empty otherwise (a malformed
// link, reported as an orphan test). raw is kept as given: an adapter whose
// syntax allows surrounding spaces trims them before calling.
func ParseLink(raw string, where Location) Link {
	link := Link{Raw: raw, Where: where}
	if linkValueRe.MatchString(raw) {
		link.Key = raw
	}
	return link
}

// DedupeLinks removes repeated values (keeping the first occurrence) and sorts
// the rest by value.
func DedupeLinks(links []Link) []Link {
	seen := map[string]bool{}
	var out []Link
	for _, l := range links {
		if !seen[l.Raw] {
			seen[l.Raw] = true
			out = append(out, l)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Raw < out[j].Raw })
	return out
}
