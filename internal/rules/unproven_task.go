package rules

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/rafaelltlins/aprumo/internal/core"
)

// leadingMarkersRe matches the "[P] [US1] [FR-003] " markers at the start of a
// task description, which Finding.Description leaves out.
var leadingMarkersRe = regexp.MustCompile(`^(?:\[[^\]]*\]\s*)+`)

// UnprovenTask reports every done task that cites a requirement without a
// passing test (FR-010). A requirement is proven when it exists and at least
// one test linked to it passed in every result entry (FR-011).
type UnprovenTask struct{}

// ID implements core.Check.
func (UnprovenTask) ID() core.RuleID { return core.RuleTaskDoneWithoutPassingTest }

// Check implements core.Check.
func (UnprovenTask) Check(in core.Input) []core.Finding {
	defined := core.RequirementIndex(in.Features)
	passed := core.AggregateOutcomes(in.Results)

	reasons := map[string][]string{} // test name -> why its results were not used
	for _, u := range in.Unused {
		reasons[u.Test] = append(reasons[u.Test], u.Reason)
	}

	proven := map[string]bool{}        // requirement key -> has a passing linked test
	explained := map[string][]string{} // requirement key -> its tests with reasons, in test order
	for _, t := range in.Tests {
		if len(reasons[t.Name]) > 0 {
			for _, l := range t.Links {
				if l.Key != "" {
					explained[l.Key] = append(explained[l.Key], t.Name)
				}
			}
		}
		if !passed[t.Name] {
			continue
		}
		for _, l := range t.Links {
			if l.Key != "" {
				proven[l.Key] = true
			}
		}
	}

	var findings []core.Finding
	for _, f := range in.Features {
		for _, t := range f.Tasks {
			if !t.Done || len(t.Cites) == 0 {
				continue // pending tasks and tasks citing nothing are outside this rule
			}
			var unproven []string
			for _, id := range t.Cites {
				key := core.RequirementKey(f.Key, id)
				if _, ok := defined[key]; !ok || !proven[key] {
					unproven = append(unproven, key)
				}
			}
			if len(unproven) == 0 {
				continue
			}
			f := core.Finding{
				Rule:        core.RuleTaskDoneWithoutPassingTest,
				Where:       t.Where,
				Subject:     t.Key(),
				Related:     unproven,
				Description: strings.TrimSpace(leadingMarkersRe.ReplaceAllString(t.Description, "")),
			}
			f.Message = message(f) + why(unproven, explained, reasons)
			findings = append(findings, f)
		}
	}
	return findings
}

// why returns the reasons of the tests linked to the requirements, in test
// order, each different sentence once and with a space before it. Adapters write
// the sentences; the rule knows no language (constitution, Principle V).
func why(keys []string, explained, reasons map[string][]string) string {
	var tests []string
	for _, key := range keys {
		tests = append(tests, explained[key]...)
	}
	sort.Strings(tests)
	var b strings.Builder
	seen := map[string]bool{}
	for _, test := range tests {
		for _, reason := range reasons[test] {
			if !seen[reason] {
				seen[reason] = true
				b.WriteString(" " + reason)
			}
		}
	}
	return b.String()
}

// message builds the first sentence from the finding's own fields only.
func message(f core.Finding) string {
	verb := "has"
	if len(f.Related) > 1 {
		verb = "have"
	}
	return fmt.Sprintf("Task %s %q is done, but %s %s no passing test.", f.Subject, f.Description, strings.Join(f.Related, ", "), verb)
}
