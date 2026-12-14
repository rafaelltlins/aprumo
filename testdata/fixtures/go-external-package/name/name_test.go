package name

import "testing"

// Spec: 001/FR-001
func TestRejectsEmpty(t *testing.T) {
	if Valid("") {
		t.Fail()
	}
}
