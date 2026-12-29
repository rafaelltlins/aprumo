// Package results finds test result files in a repository and reads them with
// the TRX, JUnit XML and Go test JSON readers.
package results

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/rafaelltlins/aprumo/internal/core"
	"github.com/rafaelltlins/aprumo/internal/results/gotest"
	"github.com/rafaelltlins/aprumo/internal/results/junit"
	"github.com/rafaelltlins/aprumo/internal/results/trx"
)

// Source is the core.ResultSource adapter for TRX, JUnit XML and Go test JSON files.
type Source struct {
	Root string
	// Globs selects result files (repository-relative). nil means the default
	// search (spec 001 research R11, spec 002 research R7): every *.trx, plus
	// every *.xml under a TestResults directory whose root element is
	// <testsuites> or <testsuite>, plus every *.json under a TestResults
	// directory that is a Go test JSON stream.
	Globs []string
	// Exclude lists paths that are never read, even when Globs selects them.
	Exclude core.Exclusion

	inputs  []string
	entries []core.ReportEntry
}

// New returns a Source with the default search.
func New(root string) *Source { return &Source{Root: root} }

// InputFiles lists the repository-relative result files the last Results call read.
func (s *Source) InputFiles() []string { return s.inputs }

// Entries implements core.EntrySource: the raw entries of the JUnit XML files
// the last Results call read, in file and document order.
func (s *Source) Entries() []core.ReportEntry { return s.entries }

type format int

const (
	formatUnknown format = iota
	formatTRX
	formatJUnit
)

// Results reads every selected file, in lexical path order. A file that cannot
// be parsed is an error. Finding no file at all is not.
func (s *Source) Results() ([]core.TestResult, error) {
	s.inputs, s.entries = nil, nil
	var all []core.TestResult
	err := core.Walk{Root: s.Root, Exclude: s.Exclude}.Files(func(rel string) error {
		selected, err := s.selected(rel)
		if err != nil || !selected {
			return err
		}
		data, err := os.ReadFile(filepath.Join(s.Root, filepath.FromSlash(rel)))
		if err != nil {
			return err
		}
		res, ok, err := s.read(rel, data)
		if err != nil || !ok {
			return err
		}
		s.inputs = append(s.inputs, rel)
		all = append(all, res...)
		return nil
	})
	return all, err
}

// read parses one candidate file. The format comes from the content (an XML
// root element, or a Go stream's first "{" line); .xml and .trx files are
// always read as XML. ok is false for a file the default search skips.
func (s *Source) read(rel string, data []byte) (res []core.TestResult, ok bool, err error) {
	ext := strings.ToLower(path.Ext(rel))
	notResult := fmt.Errorf("%s: not a TRX, JUnit XML or Go test JSON result file", rel)
	skippable := s.Globs == nil // the default search ignores files of other kinds

	text, err := core.DecodeText(data)
	if err != nil {
		return nil, false, fmt.Errorf("%s: %v", rel, err)
	}
	if ext == ".xml" || ext == ".trx" || strings.HasPrefix(strings.TrimSpace(text), "<") {
		f, err := sniff(data)
		if err != nil {
			return nil, false, fmt.Errorf("%s: %v", rel, err)
		}
		switch f {
		case formatTRX:
			res, err = trx.Read(rel, bytes.NewReader(data))
		case formatJUnit:
			var entries []core.ReportEntry
			res, entries, err = junit.Read(rel, bytes.NewReader(data))
			s.entries = append(s.entries, entries...)
		default:
			if skippable && ext == ".xml" {
				return nil, false, nil // some other XML file in TestResults: not ours
			}
			return nil, false, notResult
		}
		return res, err == nil, err
	}

	kind, err := gotest.Sniff(rel, text)
	switch {
	case err != nil:
		return nil, false, err
	case kind == gotest.Stream, kind == gotest.NoEvents && ext == ".json":
		res, err = gotest.Read(rel, text)
		return res, err == nil, err
	case skippable && ext == ".json":
		return nil, false, nil // some other JSON file in TestResults: not ours
	default:
		return nil, false, notResult
	}
}

// selected reports whether rel is a candidate result file.
func (s *Source) selected(rel string) (bool, error) {
	if s.Globs != nil {
		for _, g := range s.Globs {
			ok, err := core.MatchGlob(g, rel)
			if err != nil || ok {
				return ok, err
			}
		}
		return false, nil
	}
	switch strings.ToLower(path.Ext(rel)) {
	case ".trx":
		return true, nil
	case ".xml", ".json":
		for _, seg := range strings.Split(path.Dir(rel), "/") {
			if seg == "TestResults" {
				return true, nil
			}
		}
	}
	return false, nil
}

// sniff identifies the format from the root element.
func sniff(data []byte) (format, error) {
	dec := xml.NewDecoder(bytes.NewReader(data))
	for {
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			return formatUnknown, errors.New("no root element")
		}
		if err != nil {
			return formatUnknown, err
		}
		if start, ok := tok.(xml.StartElement); ok {
			switch {
			case start.Name.Local == "TestRun" && start.Name.Space == trx.Namespace:
				return formatTRX, nil
			case junit.IsRoot(start.Name.Local):
				return formatJUnit, nil
			default:
				return formatUnknown, nil
			}
		}
	}
}
