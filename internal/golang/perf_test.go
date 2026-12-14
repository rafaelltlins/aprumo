package golang_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/rafaelltlins/aprumo/internal/core"
	"github.com/rafaelltlins/aprumo/internal/golang"
	"github.com/rafaelltlins/aprumo/internal/results"
	"github.com/rafaelltlins/aprumo/internal/rules"
	"github.com/rafaelltlins/aprumo/internal/speckit"
)

// Size of the generated repository (spec 002 SC-004, same size as spec 001's).
const (
	perfFeatures     = 50
	perfReqsPerFeat  = 20  // 1,000 requirements
	perfTestsPerFeat = 100 // 5,000 Go tests
	perfBudget       = 5 * time.Second
)

// writeLargeGoRepo generates a Spec Kit repository with one Go module, one
// package per feature, five linked tests per requirement and a go test -json
// stream in which every test passes (with one subtest each).
func writeLargeGoRepo(tb testing.TB) string {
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
	write("go.mod", "module example.com/big\n\ngo 1.22\n")

	var stream strings.Builder
	event := func(action, pkg, test string) {
		b, _ := json.Marshal(map[string]string{"Action": action, "Package": pkg, "Test": test})
		stream.Write(b)
		stream.WriteByte('\n')
	}
	for f := 1; f <= perfFeatures; f++ {
		key := fmt.Sprintf("%03d", f)
		pkg := "example.com/big/feature" + key
		var spec, tasks, src strings.Builder
		fmt.Fprintf(&spec, "# Feature %s\n\n## Requirements\n\n", key)
		fmt.Fprintf(&tasks, "# Tasks %s\n\n", key)
		for r := 1; r <= perfReqsPerFeat; r++ {
			fmt.Fprintf(&spec, "- **FR-%03d**: System MUST do thing %d (see FR-%03d).\n", r, r, r)
			fmt.Fprintf(&tasks, "- [X] T%03d [US1] [FR-%03d] Implement thing %d in feature%s/thing.go\n", r, r, r, key)
		}
		fmt.Fprintf(&src, "package feature%s\n\nimport \"testing\"\n", key)
		for t := 1; t <= perfTestsPerFeat; t++ {
			req := (t-1)%perfReqsPerFeat + 1
			name := fmt.Sprintf("Test%04d", t)
			fmt.Fprintf(&src, "\n// %s checks thing %d.\n// Spec: %s/FR-%03d\nfunc %s(t *testing.T) {\n\tt.Run(\"case\", func(t *testing.T) {})\n}\n", name, req, key, req, name)
			event("run", pkg, name)
			event("run", pkg, name+"/case")
			event("pass", pkg, name+"/case")
			event("pass", pkg, name)
		}
		write(fmt.Sprintf("specs/%s-feature/spec.md", key), spec.String())
		write(fmt.Sprintf("specs/%s-feature/tasks.md", key), tasks.String())
		write(fmt.Sprintf("feature%s/thing_test.go", key), src.String())
	}
	write("TestResults/go-test.json", stream.String())
	return root
}

func fullGoAudit(root string) (core.Report, error) {
	return core.Auditor{
		Specs:            speckit.New(root),
		Tests:            golang.New(root),
		Results:          results.New(root),
		Checks:           []core.Check{rules.UncoveredRequirement{}, rules.OrphanLink{}, rules.UnprovenTask{}},
		Version:          "perf",
		SupportedSpecKit: speckit.SupportedVersion,
	}.Run()
}

// TestGoAuditWithinBudget checks spec 002 SC-004 for a Go repository.
func TestGoAuditWithinBudget(t *testing.T) {
	if testing.Short() {
		t.Skip("generates a large repository")
	}
	root := writeLargeGoRepo(t)

	start := time.Now()
	rep, err := fullGoAudit(root)
	elapsed := time.Since(start)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("full audit of %d features, %d requirements, %d Go tests: %v",
		perfFeatures, perfFeatures*perfReqsPerFeat, perfFeatures*perfTestsPerFeat, elapsed)
	if len(rep.Findings) != 0 {
		t.Fatalf("got %d findings, want 0; first: %+v", len(rep.Findings), rep.Findings[0])
	}
	if elapsed > perfBudget {
		t.Errorf("full audit took %v, budget is %v (SC-004)", elapsed, perfBudget)
	}
}
