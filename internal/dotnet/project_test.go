package dotnet

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/rafaelltlins/aprumo/internal/core"
)

// Spec: 001/FR-004
func TestIsTestProject(t *testing.T) {
	tests := []struct {
		name, csproj string
		want         bool
	}{
		{"xunit package", `<PackageReference Include="xunit" Version="2.9.3" />`, true},
		{"xunit v3 package", `<PackageReference Include="xunit.v3" Version="3.0.0" />`, true},
		{"NUnit package, attributes reversed", `<PackageReference Version="4.4.0" Include="NUnit" />`, true},
		{"MSTest framework package", `<PackageReference Include="MSTest.TestFramework" Version="3.10.2" />`, true},
		{"MSTest meta package", `<PackageReference Include="MSTest" Version="3.10.2" />`, true},
		{"test SDK package", `<PackageReference Include="Microsoft.NET.Test.Sdk" Version="18.0.0" />`, true},
		{"MSTest.Sdk project SDK", `<Project Sdk="MSTest.Sdk/3.10.2"></Project>`, true},
		{"IsTestProject flag", "<IsTestProject>\n true\n</IsTestProject>", true},
		{"IsTestProject false", "<IsTestProject>false</IsTestProject>", false},
		{"similar package name", `<PackageReference Include="xunit.assert.extras" Version="1.0.0" />`, false},
		{"plain library", `<Project Sdk="Microsoft.NET.Sdk"></Project>`, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsTestProject(tc.csproj); got != tc.want {
				t.Errorf("IsTestProject = %v, want %v", got, tc.want)
			}
		})
	}
}

// Spec: 001/FR-004
func TestFindTestProjects(t *testing.T) {
	got, err := FindTestProjects(filepath.Join("testdata", "projects"), core.Exclusion{})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"Flagged/Flagged.csproj",
		"MSTestSdk/MSTestSdk.csproj",
		"NUnitTests/NUnitTests.csproj",
		"XunitTests/XunitTests.csproj",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("FindTestProjects = %v, want %v", got, want)
	}
}
