package javascript

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/rafaelltlins/aprumo/internal/core"
	"github.com/rafaelltlins/aprumo/internal/results"
	"github.com/rafaelltlins/aprumo/internal/rules"
	"github.com/rafaelltlins/aprumo/internal/speckit"
)

const budget = 5 * time.Second

// Spec: 004/FR-015
// Spec: 004/FR-019
func TestJavaScriptAuditWithinBudget(t *testing.T) {
	if testing.Short() {
		t.Skip("writes and audits about 10 MB")
	}
	// 50 features with 20 requirements and tasks each; 5 tests per requirement,
	// in 100 files of 50 tests, with bodies that make about 10 MB of source.
	root := t.TempDir()
	write := func(rel, content string) {
		t.Helper()
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	body := strings.Repeat("    const total = items.map((i) => `${i.name}: ${i.price / 2}`).filter((s) => /[a-z]'/.test(s)); // sum\n", 19)
	report := &strings.Builder{}
	report.WriteString("<testsuites>\n")
	for f := 1; f <= 50; f++ {
		spec, tasks := &strings.Builder{}, &strings.Builder{}
		spec.WriteString("# Spec\n\n### Functional Requirements\n\n")
		for r := 1; r <= 20; r++ {
			fmt.Fprintf(spec, "- **FR-%03d**: System MUST do %d.\n", r, r)
			fmt.Fprintf(tasks, "- [X] T%03d [FR-%03d] Do %d\n", r, r, r)
		}
		dir := fmt.Sprintf("specs/%03d-feature/", f)
		write(dir+"spec.md", spec.String())
		write(dir+"tasks.md", tasks.String())
		for half := 0; half < 2; half++ {
			rel := fmt.Sprintf("src/f%d/part%d.test.ts", f, half)
			src := &strings.Builder{}
			fmt.Fprintf(src, "describe('feature %d', () => {\n", f)
			fmt.Fprintf(report, "<testsuite name=\"feature %d\">\n", f)
			for n := 0; n < 50; n++ {
				title := fmt.Sprintf("case %d of part %d", n, half)
				fmt.Fprintf(src, "  // Spec: %03d/FR-%03d\n  it('%s', () => {\n%s  });\n", f, half*10+n/5+1, title, body)
				fmt.Fprintf(report, "<testcase name=\"%s\" classname=\"test\"/>\n", title) // names no file: every title is looked up
			}
			src.WriteString("});\n")
			report.WriteString("</testsuite>\n")
			write(rel, src.String())
		}
	}
	report.WriteString("</testsuites>\n")
	write("TestResults/node.xml", report.String())

	start := time.Now()
	source := New(root)
	reports := &results.Source{Root: root}
	rep, err := core.Auditor{
		Specs: &speckit.Source{Root: root, SpecsDir: "specs"}, Tests: source, Results: reports,
		Matchers: []core.ResultMatcher{source}, Entries: reports,
		Checks: []core.Check{rules.UncoveredRequirement{}, rules.OrphanLink{}, rules.UnprovenTask{}},
	}.Run()
	elapsed := time.Since(start)
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Findings) != 0 || len(source.linked) != 5000 {
		t.Errorf("%d findings and %d linked tests, want 0 and 5000", len(rep.Findings), len(source.linked))
	}
	t.Logf("audited in %v", elapsed)
	if elapsed > budget {
		t.Errorf("took %v, want under %v", elapsed, budget)
	}
}

// A hostile file of 10 MB is read, skipped or refused in time.
//
// Spec: 004/FR-015
func TestWorstCaseFilesWithinBudget(t *testing.T) {
	if testing.Short() {
		t.Skip("reads several files of 10 MB")
	}
	const size = 10 << 20
	fill := func(s string) string { return strings.Repeat(s, size/len(s)) }
	deep := func(open, inner, end string) string {
		one := strings.Repeat(open, 900) + inner + strings.Repeat(end, 900) + ";\n"
		return strings.Repeat(one, size/len(one))
	}
	for name, src := range map[string]string{
		"open brackets":            fill("("),
		"open templates":           fill("`${"),
		"open elements":            fill("<a>"),
		"less than":                fill("a < b "),
		"type arguments":           fill("test<"),
		"slashes":                  fill("a / b\n/ c "),
		"backslashes":              "test('" + fill(`\\`) + "', f)",
		"escapes":                  "test('" + fill(`\u{41}`) + "', f)",
		"nested brackets":          deep("(", "a", ")"),
		"nested tests":             deep("test('a', ", "f", ")"),
		"nested titles":            deep("describe(`${", "x", "}`)"),
		"tests on one line":        fill("test('a', f);"),
		"link comments":            fill("// Spec: 001/FR-001\n"),
		"link comments on nothing": fill("// Spec: see it\nx\n.y\n"),
		"one long statement":       fill("// Spec: 001/FR-001\n+ a\n"),
		"brackets in a title":      "test('" + fill("[") + "', f)",
		"links in a title":         "test('" + fill("[001/FR-001]") + "', f)",
		"options":                  "test('a', {" + fill("a: 1, ") + "}, f)",
		"modifiers":                "test" + fill(".skip") + "('a', f)",
		"members":                  "// Spec: 001/FR-001\nx" + fill(".y"),
		"unreadable, with links":   fill("[001/FR-001] ") + "`",
	} {
		start := time.Now()
		_, err := scan("a.test.js", src, ".js")
		if err != nil {
			hasLinkText(src)
		}
		if elapsed := time.Since(start); elapsed > budget {
			t.Errorf("%s: took %v, want under %v (%v)", name, elapsed, budget, err)
		} else if elapsed > time.Second {
			t.Logf("%s: %v", name, elapsed)
		}
	}
}
