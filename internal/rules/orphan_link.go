package rules

import (
	"fmt"

	"github.com/rafaelltlins/aprumo/internal/core"
)

// OrphanLink reports every test link that is malformed or points to a
// requirement no spec defines (FR-009). One finding per dangling link value;
// the test's other, valid links still cover their requirements.
type OrphanLink struct{}

// ID implements core.Check.
func (OrphanLink) ID() core.RuleID { return core.RuleOrphanTest }

// Check implements core.Check.
func (OrphanLink) Check(in core.Input) []core.Finding {
	defined := core.RequirementIndex(in.Features)

	var findings []core.Finding
	for _, t := range in.Tests {
		seen := map[string]bool{}
		for _, l := range t.Links {
			if seen[l.Raw] {
				continue
			}
			seen[l.Raw] = true

			var msg string
			switch {
			case l.Key == "":
				msg = fmt.Sprintf("Test link %q is malformed; expected <feature>/FR-NNN, for example 001/FR-003.", l.Raw)
			default:
				if _, ok := defined[l.Key]; ok {
					continue
				}
				msg = fmt.Sprintf("Test links to %s, which does not exist.", l.Key)
			}
			findings = append(findings, core.Finding{
				Rule:    core.RuleOrphanTest,
				Where:   l.Where,
				Subject: t.Name,
				Related: []string{l.Raw},
				Message: msg,
			})
		}
	}
	return findings
}
