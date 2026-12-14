package speckit

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/rafaelltlins/aprumo/internal/core"
)

var (
	// checkboxRe matches a Markdown task checkbox line: "- [ ] ..." or "- [X] ...".
	checkboxRe = regexp.MustCompile(`^\s*[-*]\s+\[([ xX])\]\s*(.*)$`)
	// taskIDRe takes the task ID that Spec Kit puts right after the checkbox.
	taskIDRe = regexp.MustCompile(`^(T\d{3,})\b\s*(.*)$`)
	// citeRe finds "[FR-003]" requirement markers (Aprumo convention).
	citeRe = regexp.MustCompile(`\[(FR-\d{3,})\]`)
)

// readTasks parses a feature's tasks.md. A feature without a task list has no tasks.
func readTasks(root, featureKey, tasksRel string) ([]core.Task, error) {
	text, err := core.ReadText(filepath.Join(root, filepath.FromSlash(tasksRel)))
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	return parseTasks(featureKey, tasksRel, text)
}

func parseTasks(featureKey, relPath, text string) ([]core.Task, error) {
	var tasks []core.Task
	for i, line := range strings.Split(text, "\n") {
		cb := checkboxRe.FindStringSubmatch(line)
		if cb == nil {
			continue
		}
		lineNo := i + 1
		id := taskIDRe.FindStringSubmatch(cb[2])
		if id == nil {
			return nil, fmt.Errorf("%s:%d: unreadable task line: expected a task ID (e.g. T001) after the checkbox", relPath, lineNo)
		}
		tasks = append(tasks, core.Task{
			Feature:     featureKey,
			ID:          id[1],
			Description: strings.TrimSpace(id[2]),
			Done:        cb[1] != " ",
			Cites:       cites(id[2]),
			Where:       core.Location{Path: relPath, Line: lineNo},
		})
	}
	sort.SliceStable(tasks, func(i, j int) bool { return core.CompareIDs(tasks[i].ID, tasks[j].ID) < 0 })
	return tasks, nil
}

// cites returns the requirement IDs in "[FR-NNN]" markers, de-duplicated and sorted,
// or nil when the line cites none.
func cites(text string) []string {
	var ids []string
	seen := map[string]bool{}
	for _, m := range citeRe.FindAllStringSubmatch(text, -1) {
		if !seen[m[1]] {
			seen[m[1]] = true
			ids = append(ids, m[1])
		}
	}
	core.SortIDs(ids)
	return ids
}
