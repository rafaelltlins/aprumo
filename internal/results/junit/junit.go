package junit

import (
	"encoding/xml"
	"fmt"
	"io"

	"github.com/rafaelltlins/aprumo/internal/core"
)

// element is any element of the file: a root, a <testsuite> (they may nest), a
// <testcase>, or what a test case holds.
type element struct {
	XMLName   xml.Name
	ClassName string     `xml:"classname,attr"`
	Name      string     `xml:"name,attr"`
	File      string     `xml:"file,attr"`
	Attrs     []xml.Attr `xml:",any,attr"` // the other attributes
	Children  []element  `xml:",any"`
}

func (e element) has(local string) bool {
	for _, c := range e.Children {
		if c.XMLName.Local == local {
			return true
		}
	}
	return false
}

// IsRoot reports whether an element name is a JUnit XML root.
func IsRoot(local string) bool { return local == "testsuites" || local == "testsuite" }

// Read parses a JUnit XML file (research R10). relPath is used for Source and
// error messages. Results come in document order, a suite's own cases before
// its inner suites. Entries are the same elements as written, suites included,
// in document order (spec 004, research R6).
func Read(relPath string, r io.Reader) ([]core.TestResult, []core.ReportEntry, error) {
	var doc element
	if err := xml.NewDecoder(r).Decode(&doc); err != nil {
		return nil, nil, fmt.Errorf("%s: %v", relPath, err)
	}
	if !IsRoot(doc.XMLName.Local) {
		return nil, nil, fmt.Errorf("%s: root element <%s> is not <testsuites> or <testsuite>", relPath, doc.XMLName.Local)
	}

	source := core.Location{Path: relPath}
	var out []core.TestResult
	var walk func(s element)
	walk = func(s element) {
		for _, c := range s.Children {
			if c.XMLName.Local == "testcase" {
				out = append(out, core.TestResult{
					Name:    core.ResultTestName(c.ClassName, c.Name),
					Outcome: outcome(c),
					Source:  source,
				})
			}
		}
		for _, inner := range s.Children {
			if inner.XMLName.Local == "testsuite" {
				walk(inner)
			}
		}
	}
	walk(doc)
	return out, entries(doc, source), nil
}

// entries lists every suite and test case under the root, as written.
func entries(doc element, source core.Location) []core.ReportEntry {
	plain := doc.ClassName == "" && doc.Name == "" && doc.File == "" && len(doc.Attrs) == 0
	var out []core.ReportEntry
	var walk func(e element, suites []string)
	walk = func(e element, suites []string) {
		group := e.XMLName.Local == "testsuite"
		if !group && e.XMLName.Local != "testcase" {
			return
		}
		entry := core.ReportEntry{
			Class: e.ClassName, Title: e.Name, File: e.File, Suites: suites,
			Group: group, PlainRoot: plain, Outcome: core.OutcomeOther, Source: source,
		}
		if !group {
			entry.Outcome = outcome(e)
			out = append(out, entry)
			return
		}
		out = append(out, entry)
		// The full slice expression makes append copy, so siblings do not share it.
		inner := append(suites[:len(suites):len(suites)], e.Name)
		for _, c := range e.Children {
			walk(c, inner)
		}
	}
	if doc.XMLName.Local == "testsuite" {
		walk(doc, nil)
		return out
	}
	for _, c := range doc.Children {
		walk(c, nil)
	}
	return out
}

func outcome(c element) core.Outcome {
	switch {
	case c.has("failure") || c.has("error"):
		return core.OutcomeFailed
	case c.has("skipped"):
		return core.OutcomeSkipped
	default:
		return core.OutcomePassed
	}
}
