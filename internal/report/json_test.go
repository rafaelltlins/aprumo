package report

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/rafaelltlins/aprumo/internal/core"
)

func sampleReport() core.Report {
	return core.Report{
		SchemaVersion: core.SchemaVersion,
		Tool:          "aprumo",
		Version:       "test",
		SpecKit:       core.SpecKitInfo{Supported: "1.5.0", Detected: "1.6.0"},
		Findings: []core.Finding{
			{
				Rule:    core.RuleRequirementWithoutTest,
				Where:   core.Location{Path: "specs/001-sample/spec.md", Line: 9},
				Subject: "001/FR-003",
				Message: "Requirement 001/FR-003 has no linked test.",
			},
			{
				Rule:    core.RuleOrphanTest,
				Where:   core.Location{Path: "tests/NameTests.cs", Line: 14},
				Subject: "App.Tests.NameTests.Rejects_empty",
				Related: []string{"001/FR-099"},
				Message: "Test links to 001/FR-099, which does not exist.",
			},
			{
				Rule:        core.RuleTaskDoneWithoutPassingTest,
				Where:       core.Location{Path: "specs/001-sample/tasks.md", Line: 4},
				Subject:     "001/T002",
				Related:     []string{"001/FR-002"},
				Description: "Accept valid names",
				Message:     `Task 001/T002 "Accept valid names" is done, but 001/FR-002 has no passing test.`,
			},
		},
		Counts: map[core.RuleID]int{
			core.RuleRequirementWithoutTest:     1,
			core.RuleOrphanTest:                 1,
			core.RuleTaskDoneWithoutPassingTest: 1,
		},
		ExitCode: 1,
	}
}

func emptyReport() core.Report {
	r := sampleReport()
	r.SpecKit.Detected = ""
	r.Findings = nil
	for k := range r.Counts {
		r.Counts[k] = 0
	}
	r.ExitCode = 0
	return r
}

// Spec: 001/FR-015
func TestJSONMatchesSchema(t *testing.T) {
	schemaBytes, err := os.ReadFile(filepath.Join("..", "..", "specs", "001-minimal-audit-cli", "contracts", "report.schema.json"))
	if err != nil {
		t.Fatal(err)
	}
	var schema map[string]any
	if err := json.Unmarshal(schemaBytes, &schema); err != nil {
		t.Fatal(err)
	}
	for name, r := range map[string]core.Report{"sample": sampleReport(), "empty": emptyReport()} {
		t.Run(name, func(t *testing.T) {
			var buf bytes.Buffer
			if err := WriteJSON(&buf, r); err != nil {
				t.Fatal(err)
			}
			var doc any
			if err := json.Unmarshal(buf.Bytes(), &doc); err != nil {
				t.Fatalf("invalid JSON: %v\n%s", err, buf.String())
			}
			if errs := validate(schema, schema, doc, "$"); len(errs) > 0 {
				t.Errorf("report does not match the schema:\n%s\n%s", strings.Join(errs, "\n"), buf.String())
			}
		})
	}
}

// Spec: 001/FR-015
// Spec: 001/FR-016
func TestJSONGolden(t *testing.T) {
	for name, r := range map[string]core.Report{"sample": sampleReport(), "empty": emptyReport()} {
		t.Run(name, func(t *testing.T) {
			var buf bytes.Buffer
			if err := WriteJSON(&buf, r); err != nil {
				t.Fatal(err)
			}
			want, err := os.ReadFile(filepath.Join("testdata", name+".json"))
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(buf.Bytes(), want) {
				t.Errorf("JSON =\n%s\nwant\n%s", buf.Bytes(), want)
			}
		})
	}
}

// validate checks doc against the subset of JSON Schema that report.schema.json
// uses: type, const, enum, required, properties, additionalProperties, items,
// minimum and local $ref. It returns one message per violation.
func validate(root, s map[string]any, doc any, at string) []string {
	if ref, ok := s["$ref"].(string); ok {
		target := root
		for _, part := range strings.Split(strings.TrimPrefix(ref, "#/"), "/") {
			target = target[part].(map[string]any)
		}
		return validate(root, target, doc, at)
	}
	var errs []string
	fail := func(format string, args ...any) { errs = append(errs, at+": "+fmt.Sprintf(format, args...)) }

	if c, ok := s["const"]; ok && !jsonEqual(c, doc) {
		fail("want const %v, got %v", c, doc)
	}
	if e, ok := s["enum"].([]any); ok {
		found := false
		for _, v := range e {
			found = found || jsonEqual(v, doc)
		}
		if !found {
			fail("%v is not one of %v", doc, e)
		}
	}
	if min, ok := s["minimum"].(float64); ok {
		if n, isNum := doc.(float64); isNum && n < min {
			fail("%v is below the minimum %v", n, min)
		}
	}
	switch s["type"] {
	case "object":
		obj, ok := doc.(map[string]any)
		if !ok {
			fail("want an object, got %T", doc)
			return errs
		}
		props, _ := s["properties"].(map[string]any)
		for _, r := range s["required"].([]any) {
			if _, ok := obj[r.(string)]; !ok {
				fail("missing required %q", r)
			}
		}
		keys := make([]string, 0, len(obj))
		for k := range obj {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			sub, known := props[k].(map[string]any)
			if !known {
				if s["additionalProperties"] == false {
					fail("unexpected property %q", k)
				}
				continue
			}
			errs = append(errs, validate(root, sub, obj[k], at+"."+k)...)
		}
	case "array":
		arr, ok := doc.([]any)
		if !ok {
			fail("want an array, got %T", doc)
			return errs
		}
		if items, ok := s["items"].(map[string]any); ok {
			for i, v := range arr {
				errs = append(errs, validate(root, items, v, fmt.Sprintf("%s[%d]", at, i))...)
			}
		}
	case "string":
		if _, ok := doc.(string); !ok {
			fail("want a string, got %T", doc)
		}
	case "integer":
		if n, ok := doc.(float64); !ok || n != float64(int64(n)) {
			fail("want an integer, got %v", doc)
		}
	}
	return errs
}

func jsonEqual(a, b any) bool {
	x, _ := json.Marshal(a)
	y, _ := json.Marshal(b)
	return bytes.Equal(x, y)
}
