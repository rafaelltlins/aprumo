package dotnet

import (
	"path/filepath"
	"regexp"
	"strings"

	"github.com/rafaelltlins/aprumo/internal/core"
)

var (
	isTestProjectRe = regexp.MustCompile(`(?is)<IsTestProject>\s*true\s*</IsTestProject>`)
	msTestSdkRe     = regexp.MustCompile(`(?i)\bSdk\s*=\s*"MSTest\.Sdk(/[^"]*)?"`)
	testPackageRe   = regexp.MustCompile(`(?i)<PackageReference\b[^>]*\bInclude\s*=\s*"(Microsoft\.NET\.Test\.Sdk|xunit|xunit\.v3|NUnit|MSTest\.TestFramework|MSTest)"`)
)

// IsTestProject reports whether a .csproj's content marks it as a test project:
// <IsTestProject>true</IsTestProject>, the MSTest.Sdk project SDK, or a reference
// to a test framework or the .NET test SDK package. MSBuild is never evaluated.
func IsTestProject(csproj string) bool {
	return isTestProjectRe.MatchString(csproj) || msTestSdkRe.MatchString(csproj) || testPackageRe.MatchString(csproj)
}

// FindTestProjects returns the repository-relative paths of every test project
// under root that is not excluded.
func FindTestProjects(root string, exclude core.Exclusion) ([]string, error) {
	var projects []string
	err := core.Walk{Root: root, Exclude: exclude}.Files(func(rel string) error {
		if !strings.EqualFold(filepath.Ext(rel), ".csproj") {
			return nil
		}
		content, err := core.ReadText(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			return err
		}
		if IsTestProject(content) {
			projects = append(projects, rel)
		}
		return nil
	})
	return projects, err
}
