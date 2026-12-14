package core

import (
	"reflect"
	"testing"
)

// Spec: 001/FR-011
func TestAggregateOutcomes(t *testing.T) {
	r := func(name string, o Outcome) TestResult { return TestResult{Name: name, Outcome: o} }
	got := AggregateOutcomes([]TestResult{
		r("A.Pass", OutcomePassed), r("A.Pass", OutcomePassed),
		r("A.OneFails", OutcomePassed), r("A.OneFails", OutcomeFailed), r("A.OneFails", OutcomePassed),
		r("A.Skipped", OutcomeSkipped),
		r("A.Other", OutcomeOther),
		r("A.FailFirst", OutcomeFailed), r("A.FailFirst", OutcomePassed),
	})
	want := map[string]bool{"A.Pass": true, "A.OneFails": false, "A.Skipped": false, "A.Other": false, "A.FailFirst": false}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("AggregateOutcomes = %v, want %v", got, want)
	}
}

// Spec: 001/FR-006
// Spec: 002/FR-007
func TestResultTestName(t *testing.T) {
	tests := []struct{ class, method, want string }{
		{"App.Tests.NameTests", "Rejects", "App.Tests.NameTests.Rejects"},
		{"App.Tests.NameTests", "Theory(value: 1, name: \"a.b\")", "App.Tests.NameTests.Theory"},
		{"App.Tests.NameTests, App.Tests, Version=1.0.0.0", "Rejects", "App.Tests.NameTests.Rejects"},
		{"App.Tests.Outer+Nested", "App.Tests.Outer+Nested.Inner", "App.Tests.Outer+Nested.Inner"},
		{"", "Bare", "Bare"},
		// Go: the class is the import path; a subtest counts toward its top-level test.
		{"example.com/app/name", "TestParse", "example.com/app/name.TestParse"},
		{"example.com/app/name", "TestParse/empty/nested", "example.com/app/name.TestParse"},
		{"App.Tests.NameTests", "Theory(path: \"a/b\")", "App.Tests.NameTests.Theory"},
	}
	for _, tc := range tests {
		if got := ResultTestName(tc.class, tc.method); got != tc.want {
			t.Errorf("ResultTestName(%q, %q) = %q, want %q", tc.class, tc.method, got, tc.want)
		}
	}
}
