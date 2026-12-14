package main

import (
	"testing"
)

// Spec: 002/FR-009
func TestAuditMixed(t *testing.T) {
	// FR-001 is covered only by a .NET test, FR-002 only by a Go test; no configuration.
	auditGolden(t, "mixed-dotnet-go", 0)
}

// Spec: 002/FR-009
// Spec: 002/FR-010
func TestAuditMixedPerLanguageConfig(t *testing.T) {
	// tests.go.projects is set; .NET detection stays on, so FR-001 is still covered.
	want := runArgs("audit", fixture("mixed-dotnet-go"))
	got := runArgs("audit", "--config", fixture("mixed-dotnet-go")+"/go-only.yml", fixture("mixed-dotnet-go"))
	if got.code != 0 || got.stdout != want.stdout {
		t.Errorf("with go-only.yml: %+v, want the same report as without configuration", got)
	}
}

// Spec: 002/FR-010
// Spec: 002/FR-013
func TestAuditConfigLanguageErrors(t *testing.T) {
	wantFailure(t, runArgs("audit", fixture("invalid-config-language")), `aprumo.yml:2: unknown key "python"`)
	wantFailure(t, runArgs("audit", fixture("invalid-config-v1")),
		`aprumo.yml:3: unknown key "projects"; test projects are set per language, for example tests.dotnet.projects`)
}
