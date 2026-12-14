// Package results finds test result files in a repository and reads them with
// the TRX and JUnit XML readers.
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
	"github.com/rafaelltlins/aprumo/internal/results/junit"
	"github.com/rafaelltlins/aprumo/internal/results/trx"
)

// Source is the core.ResultSource adapter for TRX and JUnit XML files.
type Source struct {
	Root string
	// Globs selects result files (repository-relative). nil means the default
	// search of research R11: every *.trx, plus every *.xml under a TestResults
	// directory whose root element is <testsuites> or <testsuite>.
	Globs []string

	inputs []string
}

// New returns a Source with the default search.
func New(root string) *Source { return &Source{Root: root} }

// InputFiles lists the repository-relative result files the last Results call read.
func (s *Source) InputFiles() []string { return s.inputs }

type format int

const (
	formatUnknown format = iota
	formatTRX
	formatJUnit
)

// Results reads every selected file, in lexical path order. A file that cannot
// be parsed is an error. Finding no file at all is not.
func (s *Source) Results() ([]core.TestResult, error) {
	s.inputs = nil
	var all []core.TestResult
	err := core.WalkFiles(s.Root, func(rel string) error {
		selected, err := s.selected(rel)
		if err != nil || !selected {
			return err
		}
		data, err := os.ReadFile(filepath.Join(s.Root, filepath.FromSlash(rel)))
		if err != nil {
			return err
		}
		f, err := sniff(data)
		if err != nil {
			return fmt.Errorf("%s: %v", rel, err)
		}
		if f == formatUnknown {
			if s.Globs == nil && strings.EqualFold(path.Ext(rel), ".xml") {
				return nil // some other XML file in TestResults: not ours
			}
			return fmt.Errorf("%s: not a TRX or JUnit XML result file", rel)
		}

		var res []core.TestResult
		if f == formatTRX {
			res, err = trx.Read(rel, bytes.NewReader(data))
		} else {
			res, err = junit.Read(rel, bytes.NewReader(data))
		}
		if err != nil {
			return err
		}
		s.inputs = append(s.inputs, rel)
		all = append(all, res...)
		return nil
	})
	return all, err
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
	case ".xml":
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
