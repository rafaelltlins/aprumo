package name

import "testing"

// TestRejectsEmpty checks that an empty name is refused.
// Spec: 001/FR-001
func TestRejectsEmpty(t *testing.T) {}

// Spec: 001/FR-002
func TestAccepts(t *testing.T) {
	for _, n := range []string{"Ana", "Bo"} {
		t.Run(n, func(t *testing.T) {})
	}
}

func TestHelperFree(t *testing.T) {}
