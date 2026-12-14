package speckit

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/rafaelltlins/aprumo/internal/core"
)

// SupportedVersion is the Spec Kit version whose artifact formats Aprumo reads.
const SupportedVersion = "1.5.0"

// DefaultSpecsDir is where Spec Kit keeps feature directories.
const DefaultSpecsDir = "specs"

// Source is the core.SpecSource adapter for GitHub Spec Kit.
type Source struct {
	Root     string // repository root
	SpecsDir string // repository-relative, "/"-separated

	inputs []string // files read by the last Load, repository-relative
}

// New returns a Source for the repository at root with the default specs directory.
func New(root string) *Source {
	return &Source{Root: root, SpecsDir: DefaultSpecsDir}
}

// Load reads every feature and the Spec Kit version recorded by `specify init`.
func (s *Source) Load() (core.SpecSet, error) {
	features, err := loadFeatures(s.Root, s.SpecsDir)
	if err != nil {
		return core.SpecSet{}, err
	}
	s.inputs = []string{initOptionsPath}
	for _, f := range features {
		s.inputs = append(s.inputs, f.Dir+"/spec.md", f.Dir+"/tasks.md")
	}
	version, err := detectVersion(s.Root)
	if err != nil {
		return core.SpecSet{}, err
	}
	return core.SpecSet{Features: features, DetectedVersion: version}, nil
}

// InputFiles lists the repository-relative files the last Load read (or would
// read when present). Used to keep --json from overwriting an audit input.
func (s *Source) InputFiles() []string { return s.inputs }

const initOptionsPath = ".specify/init-options.json"

// detectVersion reads speckit_version from .specify/init-options.json.
// A missing file means the version is unknown ("").
func detectVersion(root string) (string, error) {
	const rel = initOptionsPath
	b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	var opts struct {
		SpeckitVersion string `json:"speckit_version"`
	}
	if err := json.Unmarshal(b, &opts); err != nil {
		return "", fmt.Errorf("%s: %v", rel, err)
	}
	return opts.SpeckitVersion, nil
}
