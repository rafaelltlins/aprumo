package speckit

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/rafaelltlins/aprumo/internal/core"
)

var (
	// featureKeyRe takes the numeric prefix of a feature directory: the timestamp
	// form (YYYYMMDD-HHMMSS) is tried first so it is not cut at the first dash.
	featureKeyRe = regexp.MustCompile(`^(\d{8}-\d{6}|\d{3,})(?:-|$)`)

	// requirementRe matches a requirement definition as Spec Kit 1.5.0 writes it:
	// "- **FR-001**: System MUST ...". Any other FR mention is a reference.
	requirementRe = regexp.MustCompile(`^\s*[-*]\s+\*\*(FR-\d{3,})\*\*\s*:`)
)

// loadFeatures reads every feature directory under specsRel (relative to root).
func loadFeatures(root, specsRel string) ([]core.Feature, error) {
	specsAbs := filepath.Join(root, filepath.FromSlash(specsRel))
	entries, err := os.ReadDir(specsAbs) // sorted by name
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, fmt.Errorf("specs directory %q not found", specsRel)
		}
		return nil, err
	}

	var features []core.Feature
	keyOwner := map[string]string{} // feature key -> directory, to reject duplicates
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		dir := specsRel + "/" + e.Name()
		specRel := dir + "/spec.md"
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(specRel))); err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				continue // not a feature directory
			}
			return nil, err
		}

		m := featureKeyRe.FindStringSubmatch(e.Name())
		if m == nil {
			return nil, fmt.Errorf("%s: feature directory has no numeric prefix (expected e.g. 001-name)", dir)
		}
		key := m[1]
		if other, dup := keyOwner[key]; dup {
			return nil, fmt.Errorf("feature key %q is used by both %s and %s", key, other, dir)
		}
		keyOwner[key] = dir

		f := core.Feature{Key: key, Dir: dir}
		if f.Requirements, err = readRequirements(root, key, specRel); err != nil {
			return nil, err
		}
		if f.Tasks, err = readTasks(root, key, dir+"/tasks.md"); err != nil {
			return nil, err
		}
		features = append(features, f)
	}
	sort.SliceStable(features, func(i, j int) bool { return features[i].Dir < features[j].Dir })
	return features, nil
}

// readRequirements parses the requirement definitions of one spec.md.
func readRequirements(root, featureKey, specRel string) ([]core.Requirement, error) {
	text, err := core.ReadText(filepath.Join(root, filepath.FromSlash(specRel)))
	if err != nil {
		return nil, err
	}
	return parseRequirements(featureKey, specRel, text)
}

func parseRequirements(featureKey, relPath, text string) ([]core.Requirement, error) {
	var reqs []core.Requirement
	definedAt := map[string]int{}
	for i, line := range strings.Split(text, "\n") {
		m := requirementRe.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		id, lineNo := m[1], i+1
		if first, dup := definedAt[id]; dup {
			return nil, fmt.Errorf("%s:%d: requirement %s is already defined at line %d", relPath, lineNo, id, first)
		}
		definedAt[id] = lineNo
		reqs = append(reqs, core.Requirement{
			Feature: featureKey,
			ID:      id,
			Where:   core.Location{Path: relPath, Line: lineNo},
		})
	}
	sort.SliceStable(reqs, func(i, j int) bool { return core.CompareIDs(reqs[i].ID, reqs[j].ID) < 0 })
	return reqs, nil
}
