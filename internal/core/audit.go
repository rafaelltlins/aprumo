package core

import (
	"sort"
)

// Auditor loads artifacts through the ports, runs the checks and builds a Report.
type Auditor struct {
	Specs   SpecSource
	Tests   TestSource
	Results ResultSource // optional: nil means no result files are read
	Checks  []Check

	// Matchers tie report entries to the tests of languages whose results cannot
	// be matched by name alone. Entries gives them those entries; nil means none.
	Matchers []ResultMatcher
	Entries  EntrySource

	Version          string // Aprumo version shown in reports
	SupportedSpecKit string
}

// Run performs the audit. Any error means the audit could not complete; no
// partial report is returned in that case.
func (a Auditor) Run() (Report, error) {
	specs, err := a.Specs.Load()
	if err != nil {
		return Report{}, err
	}
	tests, err := a.Tests.Tests()
	if err != nil {
		return Report{}, err
	}
	var results []TestResult
	if a.Results != nil {
		if results, err = a.Results.Results(); err != nil {
			return Report{}, err
		}
	}

	var unused []UnusedResult
	if len(a.Matchers) > 0 {
		var entries []ReportEntry
		if a.Entries != nil {
			entries = a.Entries.Entries()
		}
		for _, m := range a.Matchers {
			r, u := m.Match(entries)
			results = append(results, r...)
			unused = append(unused, u...)
		}
	}

	in := Input{Features: specs.Features, Tests: tests, Results: results, Unused: unused}
	var findings []Finding
	for _, c := range a.Checks {
		findings = append(findings, c.Check(in)...)
	}
	SortFindings(findings)

	counts := make(map[RuleID]int, len(RuleOrder))
	for _, r := range RuleOrder {
		counts[r] = 0
	}
	for _, f := range findings {
		counts[f.Rule]++
	}

	exit := 0
	if len(findings) > 0 {
		exit = 1
	}
	return Report{
		SchemaVersion: SchemaVersion,
		Tool:          "aprumo",
		Version:       a.Version,
		SpecKit:       SpecKitInfo{Supported: a.SupportedSpecKit, Detected: specs.DetectedVersion},
		Findings:      findings,
		Counts:        counts,
		ExitCode:      exit,
	}, nil
}

// SortFindings orders findings by rule (RuleOrder), then path, line and subject,
// so every run of the same audit produces the same report.
func SortFindings(fs []Finding) {
	rank := map[RuleID]int{}
	for i, r := range RuleOrder {
		rank[r] = i
	}
	sort.SliceStable(fs, func(i, j int) bool {
		a, b := fs[i], fs[j]
		if rank[a.Rule] != rank[b.Rule] {
			return rank[a.Rule] < rank[b.Rule]
		}
		if a.Where.Path != b.Where.Path {
			return a.Where.Path < b.Where.Path
		}
		if a.Where.Line != b.Where.Line {
			return a.Where.Line < b.Where.Line
		}
		return a.Subject < b.Subject
	})
}

// RequirementIndex maps every requirement key ("001/FR-003") to its requirement.
func RequirementIndex(features []Feature) map[string]Requirement {
	idx := map[string]Requirement{}
	for _, f := range features {
		for _, r := range f.Requirements {
			idx[r.Key()] = r
		}
	}
	return idx
}
