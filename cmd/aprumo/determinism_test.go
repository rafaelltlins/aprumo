package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

// Spec: 001/FR-016
// Spec: 002/FR-013
// Spec: 004/FR-019
func TestDeterminism(t *testing.T) {
	for _, name := range []string{"uncovered-requirement", "orphan-test", "malformed-link", "go-drift", "mixed-dotnet-go", "js-node-drift", "js-repeated-title", "mixed-three-languages"} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			var firstText, firstJSON []byte
			for i := 0; i < 10; i++ {
				out := filepath.Join(dir, strconv.Itoa(i)+".json")
				var stdout bytes.Buffer
				run([]string{"audit", "--json", out, fixture(name)}, &stdout, &bytes.Buffer{})
				js, err := os.ReadFile(out)
				if err != nil {
					t.Fatal(err)
				}
				if i == 0 {
					firstText, firstJSON = stdout.Bytes(), js
					continue
				}
				if !bytes.Equal(stdout.Bytes(), firstText) {
					t.Fatalf("run %d: text report differs from run 0", i)
				}
				if !bytes.Equal(js, firstJSON) {
					t.Fatalf("run %d: JSON report differs from run 0", i)
				}
			}
		})
	}
}
