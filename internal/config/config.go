package config

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"regexp"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/rafaelltlins/aprumo/internal/core"
)

// FileName is the configuration file Aprumo looks for at the repository root.
const FileName = "aprumo.yml"

// Config holds the settings of contracts/config.md. Paths and globs are
// repository-relative and "/"-separated.
type Config struct {
	Specs string // directory with the Spec Kit feature directories
	// Exclude lists globs of paths never read as test projects, test sources
	// or result files (spec 002, FR-011). It never applies to Specs or to the
	// configuration file.
	Exclude []string
	// DotnetProjects lists .csproj globs (tests.dotnet.projects). nil means
	// "detect test projects"; an empty, non-nil list turns .NET off.
	DotnetProjects []string
	// GoProjects lists go.mod globs (tests.go.projects). nil means "every
	// go.mod"; an empty, non-nil list turns Go off.
	GoProjects []string
	// JavaScriptFiles lists globs of JavaScript and TypeScript test files
	// (tests.javascript.files). nil means the default file names; an empty,
	// non-nil list turns both languages off.
	JavaScriptFiles []string
	// TestResults lists result-file globs. nil means the default search.
	TestResults []string
}

// Default returns the configuration used when there is no aprumo.yml.
func Default() Config { return Config{Specs: "specs"} }

// file mirrors the YAML document. Pointers tell "absent" from "empty".
type file struct {
	Specs   *string    `yaml:"specs"`
	Exclude *[]located `yaml:"exclude"`
	Tests   *struct {
		Dotnet     *language `yaml:"dotnet"`
		Go         *language `yaml:"go"`
		JavaScript *scripts  `yaml:"javascript"`
		Results    *[]string `yaml:"results"`
	} `yaml:"tests"`
}

// language is the section of one audited language under "tests".
type language struct {
	Projects *[]string `yaml:"projects"`
}

// scripts is the section of a language whose test files are selected directly.
type scripts struct {
	Files *[]string `yaml:"files"`
}

// Load reads the configuration at path. When required is false a missing file
// gives the defaults (the implicit <repository>/aprumo.yml); when true (--config)
// the file must exist.
func Load(path string, required bool) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) && !required {
			return Default(), nil
		}
		return Config{}, fmt.Errorf("config file %s: %w", path, err)
	}
	name := path // a file named with --config is shown as given
	if !required {
		name = FileName
	}
	return Parse(name, []byte(core.NormalizeText(string(data))))
}

// Parse decodes and validates a configuration document. name prefixes errors.
// Unknown keys and wrong types are errors (strict decoding).
func Parse(name string, data []byte) (Config, error) {
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)

	var f file
	if err := dec.Decode(&f); err != nil && !errors.Is(err, io.EOF) {
		return Config{}, decodeError(name, err)
	}
	var extra any
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		return Config{}, fmt.Errorf("%s: expected one YAML document", name)
	}

	c := Default()
	if f.Specs != nil {
		dir := strings.TrimSuffix(*f.Specs, "/")
		if *f.Specs == "" {
			dir = ""
		}
		if err := core.ValidateGlob(dir); err != nil {
			return Config{}, fmt.Errorf("%s: specs: %v", name, err)
		}
		c.Specs = path.Clean(dir)
	}
	if f.Exclude != nil {
		c.Exclude = []string{}
		for _, p := range *f.Exclude {
			if err := core.ValidateGlob(p.value); err != nil {
				return Config{}, fmt.Errorf("%s:%d: exclude: %v", name, p.line, err)
			}
			c.Exclude = append(c.Exclude, p.value)
		}
	}
	if f.Tests != nil {
		var err error
		if f.Tests.Dotnet != nil {
			if c.DotnetProjects, err = globs(name, "tests.dotnet.projects", f.Tests.Dotnet.Projects); err != nil {
				return Config{}, err
			}
		}
		if f.Tests.Go != nil {
			if c.GoProjects, err = globs(name, "tests.go.projects", f.Tests.Go.Projects); err != nil {
				return Config{}, err
			}
		}
		if f.Tests.JavaScript != nil {
			if c.JavaScriptFiles, err = globs(name, "tests.javascript.files", f.Tests.JavaScript.Files); err != nil {
				return Config{}, err
			}
		}
		if c.TestResults, err = globs(name, "tests.results", f.Tests.Results); err != nil {
			return Config{}, err
		}
	}
	return c, nil
}

// located is a string list item that keeps its line, for error messages.
type located struct {
	value string
	line  int
}

// UnmarshalYAML accepts a scalar string only.
func (l *located) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind != yaml.ScalarNode || (n.Tag != "!!str" && n.Tag != "") {
		// A *yaml.TypeError is collected with the other decoding errors.
		return &yaml.TypeError{Errors: []string{fmt.Sprintf("line %d: wrong type: expected a string, got %s", n.Line, nodeKind(n))}}
	}
	l.value, l.line = n.Value, n.Line
	return nil
}

func nodeKind(n *yaml.Node) string {
	switch n.Kind {
	case yaml.SequenceNode:
		return "a list"
	case yaml.MappingNode:
		return "a mapping"
	}
	return yamlKind(strings.TrimPrefix(n.Tag, "!!"))
}

var (
	unknownKeyRe = regexp.MustCompile(`^line (\d+): field (\S+) not found in type (.*)$`)
	wrongTypeRe  = regexp.MustCompile("^line (\\d+): cannot unmarshal !!(\\w+) (?:`[^`]*` )?into (.*)$")
	lineMsgRe    = regexp.MustCompile(`^line (\d+): (.*)$`)
)

// yamlKind names YAML node tags and Go target types in plain words.
func yamlKind(s string) string {
	switch {
	case s == "seq" || strings.HasPrefix(s, "[]") || strings.HasPrefix(s, "*[]"):
		return "a list"
	case s == "map" || strings.HasPrefix(s, "struct") || strings.HasPrefix(s, "*struct") || s == "config.language" || s == "config.scripts":
		return "a mapping"
	case s == "str" || s == "string":
		return "a string"
	case s == "int" || s == "float":
		return "a number"
	case s == "bool":
		return "true or false"
	default:
		return s
	}
}

// decodeError rewrites YAML errors as "name:line: message", naming unknown keys
// without the Go types the YAML library mentions.
func decodeError(name string, err error) error {
	var te *yaml.TypeError
	if !errors.As(err, &te) {
		return fmt.Errorf("%s: %v", name, strings.TrimPrefix(err.Error(), "yaml: "))
	}
	msgs := make([]string, 0, len(te.Errors))
	for _, e := range te.Errors {
		if m := unknownKeyRe.FindStringSubmatch(e); m != nil {
			msg := fmt.Sprintf("%s:%s: unknown key %q", name, m[1], m[2])
			if m[2] == "projects" && strings.Contains(m[3], "Dotnet") { // a version 1 file
				msg += "; test projects are set per language, for example tests.dotnet.projects"
			}
			msgs = append(msgs, msg)
		} else if m := wrongTypeRe.FindStringSubmatch(e); m != nil {
			msgs = append(msgs, fmt.Sprintf("%s:%s: wrong type: expected %s, got %s", name, m[1], yamlKind(m[3]), yamlKind(m[2])))
		} else if m := lineMsgRe.FindStringSubmatch(e); m != nil {
			msgs = append(msgs, fmt.Sprintf("%s:%s: %s", name, m[1], m[2]))
		} else {
			msgs = append(msgs, name+": "+e)
		}
	}
	return errors.New(strings.Join(msgs, "\n"))
}

// globs validates a glob list; nil (key absent) stays nil.
func globs(name, key string, list *[]string) ([]string, error) {
	if list == nil {
		return nil, nil
	}
	out := make([]string, 0, len(*list))
	for _, g := range *list {
		if err := core.ValidateGlob(g); err != nil {
			return nil, fmt.Errorf("%s: %s: %v", name, key, err)
		}
		out = append(out, g)
	}
	return out, nil
}
