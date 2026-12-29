package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// hashTree returns the SHA-256 of every file under root, keyed by relative path.
func hashTree(t *testing.T, root string) map[string]string {
	t.Helper()
	sums := map[string]string{}
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(b)
		rel, _ := filepath.Rel(root, p)
		sums[filepath.ToSlash(rel)] = hex.EncodeToString(sum[:])
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return sums
}

// Spec: 001/FR-007
// Spec: 002/FR-013
// Spec: 004/FR-019
func TestAuditIsReadOnly(t *testing.T) {
	// Every fixture directory is audited, the Go, JavaScript and mixed ones included.
	root := filepath.Join("..", "..", "testdata", "fixtures")
	before := hashTree(t, root)

	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	for _, e := range entries {
		if e.IsDir() {
			run([]string{"audit", "--json", filepath.Join(out, e.Name()+".json"), filepath.Join(root, e.Name())},
				&bytes.Buffer{}, &bytes.Buffer{})
		}
	}

	if after := hashTree(t, root); !reflect.DeepEqual(before, after) {
		t.Error("auditing the fixtures added, removed or changed a file")
	}
}
