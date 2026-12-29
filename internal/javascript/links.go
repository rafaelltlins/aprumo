package javascript

import (
	"regexp"
	"sort"
	"strings"

	"github.com/rafaelltlins/aprumo/internal/core"
)

// The patterns of contracts/conventions.md, J1. featureKey is the feature part
// of a link; the exact form of a whole link belongs to core.ParseLink.
const featureKey = `(?:\d{3,}|\d{8}-\d{6})`

var (
	// commentRe finds the value of a "// Spec: <value>" line, in any letter case.
	commentRe = regexp.MustCompile(`^\s*((?i:spec)):\s*(.*?)\s*$`)
	// linkAnyCaseRe is a link whose letters may have the wrong case.
	linkAnyCaseRe = regexp.MustCompile(`(?i)^` + featureKey + `/FR-\d{3,}$`)
	// nearInCommentRe matches comment values that are close to a link.
	nearInCommentRe = regexp.MustCompile(`\bFR-?\d|^` + featureKey + `(?:$|/|-[A-Za-z])`)
	// bracketRe finds "[...]" in a title.
	bracketRe = regexp.MustCompile(`\[([^\[\]]*)\]`)
	// nearInTitleRe matches bracketed text that is close to a link.
	nearInTitleRe = regexp.MustCompile(`^\s*(?:.*/)?FR-?\d+\s*$`)
)

// declared is a link as one of the two forms wrote it.
type declared struct {
	link core.Link
	// value is what the two forms compare: the written value in upper case, so a
	// form that is wrong only in its letter case is not a mismatch.
	value string
}

// commentLink reads the text of one "//" comment. ok is false for text that is
// neither a link nor close to one.
func commentLink(text string, where core.Location) (d declared, ok bool) {
	m := commentRe.FindStringSubmatch(text)
	if m == nil {
		return declared{}, false
	}
	marker, value := m[1], m[2]
	d.value = strings.ToUpper(value)
	if marker != "Spec" {
		if !linkAnyCaseRe.MatchString(value) {
			return declared{}, false
		}
		// The value may be right: show the marker, which is what is wrong.
		d.link = core.Link{Raw: marker + ": " + value, Where: where}
		return d, true
	}
	d.link = core.ParseLink(value, where)
	return d, d.link.Key != "" || nearInCommentRe.MatchString(value)
}

// titleLinks reads every "[...]" of a title that is a link or close to one.
func titleLinks(title string, where core.Location) []declared {
	var out []declared
	for _, m := range bracketRe.FindAllStringSubmatch(title, -1) {
		value := m[1]
		link := core.ParseLink(value, where)
		if link.Key != "" || nearInTitleRe.MatchString(value) || linkAnyCaseRe.MatchString(value) {
			out = append(out, declared{link, strings.ToUpper(value)})
		}
	}
	return out
}

// markerRe finds a "// Spec:" comment anywhere in raw text.
var markerRe = regexp.MustCompile(`//(\s*(?i:spec):[^\n]*)`)

// hasLinkText reports whether raw source holds a link, or a value close to one,
// in a "//" comment or in brackets. It is asked only of files that cannot be
// read: without link text such a file is skipped (FR-015).
func hasLinkText(src string) bool {
	for _, m := range markerRe.FindAllStringSubmatch(src, -1) {
		if _, ok := commentLink(m[1], core.Location{}); ok {
			return true
		}
	}
	return len(titleLinks(src, core.Location{})) > 0
}

// joinForms returns the links of a test. When both forms have links they must
// have the same values; mismatch then holds the error message.
func joinForms(comment, title []declared) (links []core.Link, mismatch string) {
	if len(comment) > 0 && len(title) > 0 && !sameValues(comment, title) {
		return nil, "the comment links to " + listValues(comment) + " but the title links to " + listValues(title) +
			"; make both equal or keep only one"
	}
	for _, d := range append(comment[:len(comment):len(comment)], title...) {
		links = append(links, d.link)
	}
	return core.DedupeLinks(links), ""
}

func sameValues(a, b []declared) bool {
	set := func(ds []declared) map[string]bool {
		m := map[string]bool{}
		for _, d := range ds {
			m[d.value] = true
		}
		return m
	}
	x, y := set(a), set(b)
	if len(x) != len(y) {
		return false
	}
	for v := range x {
		if !y[v] {
			return false
		}
	}
	return true
}

// listValues writes the values as they are in the source, sorted, once each.
func listValues(ds []declared) string {
	seen := map[string]bool{}
	var out []string
	for _, d := range ds {
		if !seen[d.link.Raw] {
			seen[d.link.Raw] = true
			out = append(out, d.link.Raw)
		}
	}
	sort.Strings(out)
	return strings.Join(out, ", ")
}
