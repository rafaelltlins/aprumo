package rules

import (
	"fmt"
	"regexp"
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

	proven := map[string]bool{} // requirement key -> has a passing linked test
	for _, t := range in.Tests {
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
			f.Message = message(f)
			findings = append(findings, f)
		}
	}
	return findings
}

// message builds the sentence from the finding's own fields only.
func message(f core.Finding) string {
	verb := "has"
	if len(f.Related) > 1 {
		verb = "have"
	}
	return fmt.Sprintf("Task %s %q is done, but %s %s no passing test.", f.Subject, f.Description, strings.Join(f.Related, ", "), verb)
}
