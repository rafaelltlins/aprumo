package gotest

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/rafaelltlins/aprumo/internal/core"
)

// event is the part of a test2json event Aprumo reads.
type event struct {
	Action  string
	Package string
	Test    string
}

// Kind says what a JSON-looking file holds (research R7).
type Kind int

const (
	// Other is JSON that is not a Go test stream (for example a settings file).
	Other Kind = iota
	// Stream is a Go test JSON stream: its first "{" line is an event with an Action.
	Stream
	// NoEvents has no line starting with "{": plain text only, blank or empty.
	NoEvents
)

// Sniff tells whether text (already decoded, see core.DecodeText) is a Go test
// JSON stream. A first "{" line that is not valid JSON is a corrupt stream (an
// error naming relPath and the line) unless the whole text is one valid JSON
// document, such as a pretty-printed settings file.
func Sniff(relPath, text string) (Kind, error) {
	n, line, ok := firstObjectLine(text)
	if !ok {
		if json.Valid([]byte(strings.TrimSpace(text))) {
			return Other, nil // a JSON document without objects, such as [] or "x"
		}
		return NoEvents, nil
	}
	var ev event
	if err := json.Unmarshal([]byte(line), &ev); err != nil {
		if json.Valid([]byte(text)) {
			return Other, nil
		}
		return Other, fmt.Errorf("%s:%d: not a valid JSON event: %v", relPath, n, err)
	}
	if ev.Action == "" {
		return Other, nil
	}
	return Stream, nil
}

// firstObjectLine returns the 1-based number and text of the first line whose
// first non-space character is "{".
func firstObjectLine(text string) (int, string, bool) {
	for i, line := range strings.Split(text, "\n") {
		if t := strings.TrimSpace(line); strings.HasPrefix(t, "{") {
			return i + 1, t, true
		}
	}
	return 0, "", false
}

type key struct{ pkg, test string }

// Read returns one result per finished test or subtest of a Go test JSON
// stream (research R6), in stream order, followed by one "other" result for
// every test or subtest that started but never finished. A subtest's result is
// named after its top-level test (core.ResultTestName). Lines that do not start
// with "{" are ignored; a "{" line that is not valid JSON is an error.
func Read(relPath, text string) ([]core.TestResult, error) {
	where := core.Location{Path: relPath}
	var out []core.TestResult
	var started []key
	finished := map[key]bool{}
	for i, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "{") {
			continue
		}
		var ev event
		if err := json.Unmarshal([]byte(line), &ev); err != nil {
			return nil, fmt.Errorf("%s:%d: not a valid JSON event: %v", relPath, i+1, err)
		}
		if ev.Test == "" || ev.Package == "" {
			continue // package and build events
		}
		k := key{ev.Package, ev.Test}
		var outcome core.Outcome
		switch ev.Action {
		case "run":
			started = append(started, k)
			continue
		case "pass":
			outcome = core.OutcomePassed
		case "fail":
			outcome = core.OutcomeFailed
		case "skip":
			outcome = core.OutcomeSkipped
		default:
			continue // output, pause, cont, bench, start…
		}
		finished[k] = true
		out = append(out, core.TestResult{Name: core.ResultTestName(ev.Package, ev.Test), Outcome: outcome, Source: where})
	}
	for _, k := range started {
		if !finished[k] {
			finished[k] = true // a test run twice (-count) is reported once
			out = append(out, core.TestResult{Name: core.ResultTestName(k.pkg, k.test), Outcome: core.OutcomeOther, Source: where})
		}
	}
	return out, nil
}
