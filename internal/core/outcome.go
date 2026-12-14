package core

import "strings"

// ResultTestName builds the test identity of a result entry (spec 002,
// conventions G4): className + "." + method, with the method cut at the first
// "(" or "/" (what follows names a case: a data-driven case's arguments or a Go
// subtest), and any assembly qualification (", Assembly, Version=…") dropped
// from the class. A method name that already starts with "className." is not doubled.
func ResultTestName(className, method string) string {
	if i := strings.IndexByte(className, ','); i >= 0 {
		className = className[:i]
	}
	className = strings.TrimSpace(className)
	if i := strings.IndexAny(method, "(/"); i >= 0 {
		method = method[:i]
	}
	method = strings.TrimSpace(method)
	if className == "" || strings.HasPrefix(method, className+".") {
		return method
	}
	return className + "." + method
}

// AggregateOutcomes returns, for every test name in results, whether the test
// passed: it has at least one result and every result passed (FR-011).
func AggregateOutcomes(results []TestResult) map[string]bool {
	passed := map[string]bool{}
	for _, r := range results {
		ok, seen := passed[r.Name]
		passed[r.Name] = (ok || !seen) && r.Outcome == OutcomePassed
	}
	return passed
}
