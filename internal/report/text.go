package report

import (
	"bufio"
	"fmt"
	"io"
	"strings"

	"github.com/rafaelltlins/aprumo/internal/core"
)

// WriteText writes the human-readable report described in contracts/cli.md:
// a header, one section per rule (always all rules, in order) and a result line.
// The output has no colors, timestamps or absolute paths.
func WriteText(w io.Writer, r core.Report) error {
	bw := bufio.NewWriter(w)

	detected := r.SpecKit.Detected
	if detected == "" {
		detected = "unknown"
	}
	fmt.Fprintf(bw, "Aprumo %s — Spec Kit %s (detected: %s)\n", r.Version, r.SpecKit.Supported, detected)
	if r.SpecKit.Detected != "" && r.SpecKit.Detected != r.SpecKit.Supported {
		fmt.Fprintf(bw, "Notice: Spec Kit %s is not verified; supported version is %s.\n", r.SpecKit.Detected, r.SpecKit.Supported)
	}

	for _, rule := range core.RuleOrder {
		fmt.Fprintf(bw, "\n%s (%d)\n", rule, r.Counts[rule])
		for _, f := range r.Findings {
			if f.Rule == rule {
				fmt.Fprintf(bw, "  %s  %s  %s\n", f.Where, f.Subject, f.Message)
			}
		}
	}

	fmt.Fprintf(bw, "\n%s\n", resultLine(r))
	return bw.Flush()
}

func resultLine(r core.Report) string {
	total := len(r.Findings)
	if total == 0 {
		return "Result: no findings"
	}
	parts := make([]string, 0, len(core.RuleOrder))
	for _, rule := range core.RuleOrder {
		parts = append(parts, fmt.Sprintf("%s: %d", rule, r.Counts[rule]))
	}
	// contracts/cli.md fixes the wording: "findings" whatever the count.
	return fmt.Sprintf("Result: %d findings (%s)", total, strings.Join(parts, ", "))
}
