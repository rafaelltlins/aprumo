package trx

import (
	"encoding/xml"
	"fmt"
	"io"

	"github.com/rafaelltlins/aprumo/internal/core"
)

// Namespace is the XML namespace of TRX files written by `dotnet test --logger trx`.
const Namespace = "http://microsoft.com/schemas/VisualStudio/TeamTest/2010"

type testRun struct {
	XMLName     xml.Name     `xml:"TestRun"`
	Results     []unitResult `xml:"Results>UnitTestResult"`
	Definitions []unitTest   `xml:"TestDefinitions>UnitTest"`
}

type unitResult struct {
	TestID  string       `xml:"testId,attr"`
	Outcome string       `xml:"outcome,attr"`
	Inner   []unitResult `xml:"InnerResults>UnitTestResult"`
}

type unitTest struct {
	ID     string `xml:"id,attr"`
	Method struct {
		ClassName string `xml:"className,attr"`
		Name      string `xml:"name,attr"`
	} `xml:"TestMethod"`
}

// Read parses a TRX file. relPath is the repository-relative path used for
// TestResult.Source and error messages. Results come in document order; a
// data-driven result is followed by each of its rows.
func Read(relPath string, r io.Reader) ([]core.TestResult, error) {
	var run testRun
	if err := xml.NewDecoder(r).Decode(&run); err != nil {
		return nil, fmt.Errorf("%s: %v", relPath, err)
	}
	if run.XMLName.Space != Namespace {
		return nil, fmt.Errorf("%s: not a TRX file (namespace %q)", relPath, run.XMLName.Space)
	}

	names := make(map[string]string, len(run.Definitions))
	for _, d := range run.Definitions {
		names[d.ID] = core.ResultTestName(d.Method.ClassName, d.Method.Name)
	}

	source := core.Location{Path: relPath}
	var out []core.TestResult
	var add func(res unitResult) error
	add = func(res unitResult) error {
		name, ok := names[res.TestID]
		if !ok {
			return fmt.Errorf("%s: no test definition for testId %q", relPath, res.TestID)
		}
		out = append(out, core.TestResult{Name: name, Outcome: outcome(res.Outcome), Source: source})
		for _, inner := range res.Inner {
			if err := add(inner); err != nil {
				return err
			}
		}
		return nil
	}
	for _, res := range run.Results {
		if err := add(res); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// outcome maps TRX outcomes (research R9).
func outcome(s string) core.Outcome {
	switch s {
	case "Passed":
		return core.OutcomePassed
	case "Failed", "Error", "Timeout", "Aborted":
		return core.OutcomeFailed
	case "NotExecuted":
		return core.OutcomeSkipped
	default: // Inconclusive, Pending, Disconnected, Warning, Completed, ...
		return core.OutcomeOther
	}
}
