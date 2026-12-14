package main

import "testing"

// Spec: 001/FR-009
func TestAuditUS2(t *testing.T) {
	tests := []struct {
		fixture  string
		wantExit int
	}{
		// 001/FR-099 is reported; the same test still covers 001/FR-001.
		{"orphan-test", 1},
		// "FR-003" has no feature key: reported as orphan, and covers nothing.
		{"malformed-link", 1},
	}
	for _, tc := range tests {
		t.Run(tc.fixture, func(t *testing.T) { auditGolden(t, tc.fixture, tc.wantExit) })
	}
}
