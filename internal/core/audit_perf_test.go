package core_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/rafaelltlins/aprumo/internal/core"
	"github.com/rafaelltlins/aprumo/internal/dotnet"
	"github.com/rafaelltlins/aprumo/internal/results"
	"github.com/rafaelltlins/aprumo/internal/rules"
	"github.com/rafaelltlins/aprumo/internal/speckit"
)

// Size of the generated repository (SC-004).
const (
	perfFeatures     = 50
	perfReqsPerFeat  = 20  // 1,000 requirements
	perfTestsPerFeat = 100 // 5,000 tests
	perfBudget       = 5 * time.Second
)

// writeLargeRepo generates a Spec Kit + .NET repository with perfFeatures
// features. Every requirement has five linked tests; every test has a TRX result.
func writeLargeRepo(tb testing.TB) string {
	tb.Helper()
	root := tb.TempDir()
	write := func(rel, content string) {
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			tb.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			tb.Fatal(err)
		}
	}
	write(".specify/init-options.json", `{"speckit_version": "1.5.0"}`+"\n")
	write("tests/Big.Tests/Big.Tests.csproj",
		`<Project Sdk="Microsoft.NET.Sdk"><ItemGroup><PackageReference Include="xunit" Version="2.9.3" /></ItemGroup></Project>`+"\n")

	var trxResults, trxDefs strings.Builder
	id := 0
	for f := 1; f <= perfFeatures; f++ {
		key := fmt.Sprintf("%03d", f)
		var spec, tasks, cs strings.Builder
		fmt.Fprintf(&spec, "# Feature %s\n\n## Requirements\n\n", key)
		fmt.Fprintf(&tasks, "# Tasks %s\n\n", key)
		for r := 1; r <= perfReqsPerFeat; r++ {
			fmt.Fprintf(&spec, "- **FR-%03d**: System MUST do thing %d (see FR-%03d).\n", r, r, r)
			fmt.Fprintf(&tasks, "- [X] T%03d [US1] [FR-%03d] Implement thing %d in src/Thing%d.cs\n", r, r, r, r)
		}
		class := fmt.Sprintf("Big.Tests.Feature%sTests", key)
		fmt.Fprintf(&cs, "using Xunit;\n\nnamespace Big.Tests;\n\npublic class Feature%sTests\n{\n", key)
		for t := 1; t <= perfTestsPerFeat; t++ {
			req := (t-1)%perfReqsPerFeat + 1
			method := fmt.Sprintf("Test_%04d", t)
			fmt.Fprintf(&cs, "    // \"Spec\" in a comment is ignored: [Trait(\"Spec\", \"%s/FR-999\")]\n", key)
			fmt.Fprintf(&cs, "    [Fact]\n    [Trait(\"Spec\", \"%s/FR-%03d\")]\n    public void %s() { var s = \"{}\"; }\n\n", key, req, method)
			id++
			fmt.Fprintf(&trxResults, "    <UnitTestResult testId=\"t%d\" outcome=\"Passed\" />\n", id)
			fmt.Fprintf(&trxDefs, "    <UnitTest id=\"t%d\"><TestMethod className=\"%s\" name=\"%s\" /></UnitTest>\n", id, class, method)
		}
		cs.WriteString("}\n")
		write(fmt.Sprintf("specs/%s-feature/spec.md", key), spec.String())
		write(fmt.Sprintf("specs/%s-feature/tasks.md", key), tasks.String())
		write(fmt.Sprintf("tests/Big.Tests/Feature%sTests.cs", key), cs.String())
	}
	write("tests/Big.Tests/TestResults/run.trx",
		`<?xml version="1.0" encoding="utf-8"?>`+"\n"+
			`<TestRun xmlns="http://microsoft.com/schemas/VisualStudio/TeamTest/2010">`+"\n"+
			"  <Results>\n"+trxResults.String()+"  </Results>\n"+
			"  <TestDefinitions>\n"+trxDefs.String()+"  </TestDefinitions>\n</TestRun>\n")
	return root
}

func fullAudit(root string) (core.Report, error) {
	return core.Auditor{
		Specs:            speckit.New(root),
		Tests:            dotnet.New(root),
		Results:          results.New(root),
		Checks:           []core.Check{rules.UncoveredRequirement{}, rules.OrphanLink{}, rules.UnprovenTask{}},
		Version:          "perf",
		SupportedSpecKit: speckit.SupportedVersion,
	}.Run()
}

// Spec: 001/FR-016
func TestFullAuditWithinBudget(t *testing.T) {
	if testing.Short() {
		t.Skip("generates a large repository")
	}
	root := writeLargeRepo(t)

	start := time.Now()
	rep, err := fullAudit(root)
	elapsed := time.Since(start)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("full audit of %d features, %d requirements, %d tests: %v",
		perfFeatures, perfFeatures*perfReqsPerFeat, perfFeatures*perfTestsPerFeat, elapsed)

	// Every requirement is linked and proven: a clean audit of the full size.
	if len(rep.Findings) != 0 {
		t.Fatalf("got %d findings, want 0; first: %+v", len(rep.Findings), rep.Findings[0])
	}
	if elapsed > perfBudget {
		t.Errorf("full audit took %v, budget is %v (SC-004)", elapsed, perfBudget)
	}
}

// BenchmarkFullAudit tracks the trend; it never fails on time.
//
//	go test ./internal/core -run '^$' -bench FullAudit
func BenchmarkFullAudit(b *testing.B) {
	root := writeLargeRepo(b)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := fullAudit(root); err != nil {
			b.Fatal(err)
		}
	}
}
