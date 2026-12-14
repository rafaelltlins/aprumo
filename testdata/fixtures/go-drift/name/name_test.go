package name

import "testing"

// Spec: 001/FR-001
func TestRejectsEmpty(t *testing.T) {}

// Spec: 001/FR-002
func TestAccepts(t *testing.T) {
	t.Run("short", func(t *testing.T) {})
	t.Run("unicode", func(t *testing.T) { t.Fail() })
}

// Spec: 001/FR-099
func TestUnknownRequirement(t *testing.T) {}
