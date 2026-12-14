package report

import (
	"encoding/json"
	"io"

	"github.com/rafaelltlins/aprumo/internal/core"
)

// The JSON shape of contracts/report.schema.json. Struct field order is the
// output order, and Go sorts map keys, so the bytes are deterministic.
type jsonReport struct {
	SchemaVersion int         `json:"schemaVersion"`
	Tool          string      `json:"tool"`
	Version       string      `json:"version"`
	SpecKit       jsonSpecKit `json:"specKit"`
	Counts        jsonCounts  `json:"counts"`
	Findings      []jsonEntry `json:"findings"`
	ExitCode      int         `json:"exitCode"`
}

type jsonSpecKit struct {
	Supported string `json:"supported"`
	Detected  string `json:"detected"`
}

// jsonCounts lists the rules in RuleOrder (a map would sort them alphabetically).
type jsonCounts struct {
	RequirementWithoutTest     int `json:"requirement-without-test"`
	OrphanTest                 int `json:"orphan-test"`
	TaskDoneWithoutPassingTest int `json:"task-done-without-passing-test"`
}

type jsonEntry struct {
	Rule        core.RuleID `json:"rule"`
	Path        string      `json:"path"`
	Line        int         `json:"line"`
	Subject     string      `json:"subject"`
	Related     []string    `json:"related"`
	Description string      `json:"description"`
	Message     string      `json:"message"`
}

// WriteJSON writes the report as indented JSON with a final newline.
// Empty lists are written as [] (never null).
func WriteJSON(w io.Writer, r core.Report) error {
	out := jsonReport{
		SchemaVersion: r.SchemaVersion,
		Tool:          r.Tool,
		Version:       r.Version,
		SpecKit:       jsonSpecKit{Supported: r.SpecKit.Supported, Detected: r.SpecKit.Detected},
		Counts: jsonCounts{
			RequirementWithoutTest:     r.Counts[core.RuleRequirementWithoutTest],
			OrphanTest:                 r.Counts[core.RuleOrphanTest],
			TaskDoneWithoutPassingTest: r.Counts[core.RuleTaskDoneWithoutPassingTest],
		},
		Findings: make([]jsonEntry, 0, len(r.Findings)),
		ExitCode: r.ExitCode,
	}
	for _, f := range r.Findings {
		related := f.Related
		if related == nil {
			related = []string{}
		}
		out.Findings = append(out.Findings, jsonEntry{
			Rule:        f.Rule,
			Path:        f.Where.Path,
			Line:        f.Where.Line,
			Subject:     f.Subject,
			Related:     related,
			Description: f.Description,
			Message:     f.Message,
		})
	}

	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false) // keep "<feature>" readable instead of <
	return enc.Encode(out)
}
