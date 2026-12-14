package rules

import (
	"fmt"

	"github.com/rafaelltlins/aprumo/internal/core"
)

// UncoveredRequirement reports every requirement that no test links to (FR-008).
type UncoveredRequirement struct{}

// ID implements core.Check.
func (UncoveredRequirement) ID() core.RuleID { return core.RuleRequirementWithoutTest }

// Check implements core.Check. Only well-formed links (Link.Key set) count:
// a malformed value covers nothing and is reported by the orphan-test rule.
func (UncoveredRequirement) Check(in core.Input) []core.Finding {
	linked := map[string]bool{}
	for _, t := range in.Tests {
		for _, l := range t.Links {
			if l.Key != "" {
				linked[l.Key] = true
			}
		}
	}

	var findings []core.Finding
	for _, f := range in.Features {
		for _, r := range f.Requirements {
			key := r.Key()
			if linked[key] {
				continue
			}
			findings = append(findings, core.Finding{
				Rule:    core.RuleRequirementWithoutTest,
				Where:   r.Where,
				Subject: key,
				Message: fmt.Sprintf("Requirement %s has no linked test.", key),
			})
		}
	}
	return findings
}
