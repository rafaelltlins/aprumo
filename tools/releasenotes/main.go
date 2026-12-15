// Command releasenotes prints the CHANGELOG.md section of a version, for the
// release workflow to use as release notes (spec 003, research R5).
//
//	releasenotes <version> [CHANGELOG.md]
//
// <version> is the tag without "v". A pre-release with no section of its own
// uses the section of the version it prepares (0.1.0-rc.1 uses 0.1.0). It
// exits 1 with a message when no section matches or the section is empty; the
// "Unreleased" section is never used.
package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
)

// versionRe is the release grammar of research R2, without the leading "v".
var versionRe = regexp.MustCompile(`^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(-[0-9A-Za-z-]+(\.[0-9A-Za-z-]+)*)?$`)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run is the testable entry point: it never calls os.Exit.
func run(args []string, stdout, stderr io.Writer) int {
	if len(args) < 1 || len(args) > 2 {
		fmt.Fprintln(stderr, "usage: releasenotes <version> [CHANGELOG.md]")
		return 2
	}
	version := strings.TrimPrefix(args[0], "v")
	path := "CHANGELOG.md"
	if len(args) == 2 {
		path = args[1]
	}
	if !versionRe.MatchString(version) {
		fmt.Fprintf(stderr, "releasenotes: %q is not a release version\n", args[0])
		return 2
	}
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintf(stderr, "releasenotes: %v\n", err)
		return 2
	}

	body, found := section(data, version)
	if !found {
		if base, _, isPre := strings.Cut(version, "-"); isPre {
			body, found = section(data, base)
			version = base
		}
	}
	switch {
	case !found:
		fmt.Fprintf(stderr, "releasenotes: %s has no section \"## [%s]\"\n", path, version)
		return 1
	case body == "":
		fmt.Fprintf(stderr, "releasenotes: the section \"## [%s]\" of %s is empty\n", version, path)
		return 1
	}
	fmt.Fprint(stdout, body)
	return 0
}

// section returns the body of the "## [<version>]" section: the lines after its
// heading up to the next "## " heading, without leading or trailing blank
// lines, ending with one newline. The heading may go on with " - <date>" and
// " [YANKED]".
func section(data []byte, version string) (string, bool) {
	heading := "## [" + version + "]"
	var lines []string
	in, found := false, false
	sc := bufio.NewScanner(bytes.NewReader(data))
	for sc.Scan() {
		line := strings.TrimRight(sc.Text(), " \t\r")
		if strings.HasPrefix(line, "## ") {
			if in {
				break
			}
			if line == heading || strings.HasPrefix(line, heading+" ") {
				in, found = true, true
			}
			continue
		}
		if in {
			lines = append(lines, line)
		}
	}
	body := strings.Trim(strings.Join(lines, "\n"), "\n")
	if body == "" {
		return "", found
	}
	return body + "\n", found
}
