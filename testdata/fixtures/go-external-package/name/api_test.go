package name_test

import (
	"testing"

	"example.com/ext/name"
)

// Spec: 001/FR-002
func TestAccepts(t *testing.T) {
	if !name.Valid("Ana") {
		t.Fail()
	}
}
