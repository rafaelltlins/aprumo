package junit

import (
	"encoding/xml"
	"fmt"
	"io"

	"github.com/rafaelltlins/aprumo/internal/core"
)

// suite is a <testsuite>; suites may nest.
type suite struct {
	Cases  []testCase `xml:"testcase"`
	Suites []suite    `xml:"testsuite"`
}

// document is either <testsuites> (holding suites) or a single <testsuite>.
type document struct {
	XMLName xml.Name
	suite
}

type testCase struct {
	ClassName string    `xml:"classname,attr"`
	Name      string    `xml:"name,attr"`
	Failure   *struct{} `xml:"failure"`
	Error     *struct{} `xml:"error"`
	Skipped   *struct{} `xml:"skipped"`
}

// IsRoot reports whether an element name is a JUnit XML root.
func IsRoot(local string) bool { return local == "testsuites" || local == "testsuite" }

// Read parses a JUnit XML file (research R10). relPath is used for
// TestResult.Source and error messages. Results come in document order.
func Read(relPath string, r io.Reader) ([]core.TestResult, error) {
	var doc document
	if err := xml.NewDecoder(r).Decode(&doc); err != nil {
		return nil, fmt.Errorf("%s: %v", relPath, err)
	}
	if !IsRoot(doc.XMLName.Local) {
		return nil, fmt.Errorf("%s: root element <%s> is not <testsuites> or <testsuite>", relPath, doc.XMLName.Local)
	}

	source := core.Location{Path: relPath}
	var out []core.TestResult
	var walk func(s suite)
	walk = func(s suite) {
		for _, c := range s.Cases {
			out = append(out, core.TestResult{
				Name:    core.ResultTestName(c.ClassName, c.Name),
				Outcome: outcome(c),
				Source:  source,
			})
		}
		for _, inner := range s.Suites {
			walk(inner)
		}
	}
	walk(doc.suite)
	return out, nil
}

func outcome(c testCase) core.Outcome {
	switch {
	case c.Failure != nil || c.Error != nil:
		return core.OutcomeFailed
	case c.Skipped != nil:
		return core.OutcomeSkipped
	default:
		return core.OutcomePassed
	}
}
