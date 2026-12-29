package core

import "sort"

// SpecSet is what an SDD adapter returns: every feature, with its requirements
// and tasks, and the SDD tool version found in the repository ("" if unknown).
type SpecSet struct {
	Features        []Feature
	DetectedVersion string
}

// SpecSource reads requirements and tasks from an SDD framework's artifacts.
// The first adapter is internal/speckit.
type SpecSource interface {
	Load() (SpecSet, error)
}

// TestSource finds tests and their requirement links in an audited language.
// The adapters are internal/dotnet, internal/golang and internal/javascript;
// TestSources combines them.
type TestSource interface {
	Tests() ([]Test, error)
}

// ResultSource reads test outcomes from result files.
// The readers are internal/results/trx, internal/results/junit and internal/results/gotest.
type ResultSource interface {
	Results() ([]TestResult, error)
}

// EntrySource gives the raw entries of the reports a ResultSource has read. It
// is called after ResultSource.Results.
type EntrySource interface {
	Entries() []ReportEntry
}

// ResultMatcher ties raw report entries to an adapter's own tests, for languages
// whose tests a result name alone does not identify. It is called after
// TestSource.Tests. Entries of other languages are ignored. The second list says
// why results of linked tests could not be used.
type ResultMatcher interface {
	Match(entries []ReportEntry) ([]TestResult, []UnusedResult)
}

// Input is everything a rule can look at.
type Input struct {
	Features []Feature
	Tests    []Test
	Results  []TestResult
	Unused   []UnusedResult
}

// Check is one audit rule.
type Check interface {
	ID() RuleID
	Check(in Input) []Finding
}

// TestSources combines several TestSource adapters (one per audited language)
// into one. Tests calls each source in order, merges tests that share a name
// (their links are united; the first location is kept) and returns them sorted
// by name. The first error stops it.
type TestSources []TestSource

// Tests implements TestSource.
func (ts TestSources) Tests() ([]Test, error) {
	byName := map[string]*Test{}
	var names []string
	for _, src := range ts {
		tests, err := src.Tests()
		if err != nil {
			return nil, err
		}
		for _, t := range tests {
			if prev, ok := byName[t.Name]; ok {
				prev.Links = DedupeLinks(append(prev.Links, t.Links...))
				continue
			}
			t := t
			t.Links = append([]Link(nil), t.Links...)
			byName[t.Name] = &t
			names = append(names, t.Name)
		}
	}
	sort.Strings(names)
	out := make([]Test, 0, len(names))
	for _, n := range names {
		out = append(out, *byName[n])
	}
	return out, nil
}
