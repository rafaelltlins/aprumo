package name

import "testing"

// Spec: 001/FR-001
func TestRejectsEmpty(t *testing.T) { check(t, "") }

// check is a helper, not a test.
// Spec: 001/FR-001
func check(t *testing.T, name string) { t.Helper() }
