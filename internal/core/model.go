package core

import (
	"sort"
	"strconv"
	"strings"
)

// Location is a place in a file of the audited repository.
// Path is repository-relative and always uses "/" separators; Line is 1-based,
// or 0 when the artifact has no meaningful line (for example a whole file).
type Location struct {
	Path string
	Line int
}

// String renders the location as "path:line", or just "path" when Line is 0.
func (l Location) String() string {
	if l.Line <= 0 {
		return l.Path
	}
	return l.Path + ":" + strconv.Itoa(l.Line)
}

// Feature is one feature of the SDD input (a Spec Kit feature directory).
type Feature struct {
	Key          string // directory prefix, e.g. "001"; unique in the repository
	Dir          string // repository-relative directory, e.g. "specs/001-minimal-audit-cli"
	Requirements []Requirement
	Tasks        []Task
}

// Requirement is a functional requirement defined in a feature's spec.
type Requirement struct {
	Feature string // feature key
	ID      string // e.g. "FR-003"; unique within its feature
	Where   Location
}

// Key returns the requirement key, e.g. "001/FR-003".
func (r Requirement) Key() string { return RequirementKey(r.Feature, r.ID) }

// RequirementKey joins a feature key and a requirement ID.
func RequirementKey(feature, id string) string { return feature + "/" + id }

// Task is an item of a feature's task list.
type Task struct {
	Feature     string // feature key
	ID          string // e.g. "T012"
	Description string // task line text after the ID, trimmed
	Done        bool
	Cites       []string // requirement IDs of the same feature, de-duplicated and sorted
	Where       Location
}

// Key returns the task key, e.g. "001/T012".
func (t Task) Key() string { return t.Feature + "/" + t.ID }

// Test is a test method that declares links to requirements.
type Test struct {
	// Name is the language's test identity: .NET "Namespace.Type.Method"
	// (nested types joined with "+"); Go "<import path>.<function>".
	Name  string
	Links []Link // de-duplicated and sorted by Raw
	Where Location
}

// Link is one declared test-to-requirement link.
type Link struct {
	Raw   string // the value as written, e.g. "001/FR-003"
	Key   string // requirement key if Raw is well-formed, otherwise empty
	Where Location
}

// Outcome is the result of one test run entry.
type Outcome string

// Possible outcomes of a test result entry.
const (
	OutcomePassed  Outcome = "passed"
	OutcomeFailed  Outcome = "failed"
	OutcomeSkipped Outcome = "skipped"
	OutcomeOther   Outcome = "other"
)

// TestResult is the outcome of one test (or one data-driven case) in a result file.
type TestResult struct {
	Name    string // normalized test identity, same form as Test.Name
	Outcome Outcome
	Source  Location // the result file, line 0
}

// ReportEntry is one element of a JUnit XML report as written, before any rule
// about test identities.
type ReportEntry struct {
	Class     string   // the classname attribute
	Title     string   // the name attribute, not cut
	File      string   // the file attribute; empty when absent
	Suites    []string // names of the enclosing <testsuite> elements, outermost first
	Group     bool     // a <testsuite>, not a <testcase>
	PlainRoot bool     // the report's root element has no attributes
	Outcome   Outcome  // OutcomeOther for a group
	Source    Location // the report file, line 0
}

// UnusedResult explains why a linked test has no usable result.
type UnusedResult struct {
	Test   string // Test.Name
	Reason string // a complete sentence, ready to print
}

// RuleID names an audit rule.
type RuleID string

// The audit rules, in report order.
const (
	RuleRequirementWithoutTest     RuleID = "requirement-without-test"
	RuleOrphanTest                 RuleID = "orphan-test"
	RuleTaskDoneWithoutPassingTest RuleID = "task-done-without-passing-test"
)

// RuleOrder is the fixed order of rules in every report.
var RuleOrder = []RuleID{
	RuleRequirementWithoutTest,
	RuleOrphanTest,
	RuleTaskDoneWithoutPassingTest,
}

// Finding is one violation of one rule.
type Finding struct {
	Rule    RuleID
	Where   Location
	Subject string   // requirement key, test name or task key
	Related []string // sorted
	// Description is the subject's own text when the artifact has one (a task's
	// description without its [P]/[USn]/[FR-NNN] markers); empty otherwise.
	Description string
	Message     string // one English sentence built from the fields above; a task finding may add reasons (UnusedResult)
}

// SpecKitInfo records the supported and the detected Spec Kit versions.
type SpecKitInfo struct {
	Supported string
	Detected  string // empty when unknown
}

// SchemaVersion is the version of the JSON report schema.
const SchemaVersion = 1

// Report is the result of a completed audit.
type Report struct {
	SchemaVersion int
	Tool          string
	Version       string
	SpecKit       SpecKitInfo
	Findings      []Finding
	Counts        map[RuleID]int // every rule present, zeros included
	ExitCode      int            // 0 without findings, 1 otherwise
}

// CompareIDs orders IDs such as "FR-002" and "FR-010" (or "T009" and "T010")
// by prefix first and then by their numeric part, so "FR-1000" sorts after "FR-999".
func CompareIDs(a, b string) int {
	pa, na, okA := splitID(a)
	pb, nb, okB := splitID(b)
	if okA && okB && pa == pb {
		switch {
		case na < nb:
			return -1
		case na > nb:
			return 1
		}
	}
	return strings.Compare(a, b)
}

func splitID(id string) (prefix string, num int, ok bool) {
	i := len(id)
	for i > 0 && id[i-1] >= '0' && id[i-1] <= '9' {
		i--
	}
	if i == len(id) {
		return "", 0, false
	}
	n, err := strconv.Atoi(id[i:])
	if err != nil {
		return "", 0, false
	}
	return id[:i], n, true
}

// SortIDs sorts IDs in place with CompareIDs.
func SortIDs(ids []string) {
	sort.SliceStable(ids, func(i, j int) bool { return CompareIDs(ids[i], ids[j]) < 0 })
}
