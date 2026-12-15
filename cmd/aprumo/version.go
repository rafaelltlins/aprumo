package main

import (
	"regexp"
	"runtime/debug"
	"strconv"
	"strings"
)

// devVersion is reported when a build has no release to start from (FR-005).
const devVersion = "0.0.0-dev"

var (
	// semverRe is the release grammar of spec 003 (research R2), without the
	// leading "v": MAJOR.MINOR.PATCH with an optional pre-release part.
	semverRe = regexp.MustCompile(`^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(-[0-9A-Za-z-]+(\.[0-9A-Za-z-]+)*)?$`)

	// noBaseRe is a Go pseudo-version for a commit with no tag before it:
	// X.0.0-<14-digit timestamp>-<12 hex digits>.
	noBaseRe = regexp.MustCompile(`^[0-9]+\.0\.0-[0-9]{14}-[0-9a-f]{12}$`)

	// afterTagRe is a Go pseudo-version for a commit after a tag. Go writes
	// "-0." after a stable tag (whose patch it has already raised by one) and
	// ".0." after a pre-release tag, then the timestamp and the commit hash.
	// The non-greedy prefix keeps the earliest split that leaves exactly that tail.
	afterTagRe = regexp.MustCompile(`^(.+?)[-.]0\.[0-9]{14}-[0-9a-f]{12}$`)
)

// currentVersion is the version this binary reports: the one set at build
// time, or else one derived from what the Go tool recorded (research R6).
func currentVersion() string {
	info, ok := debug.ReadBuildInfo()
	return resolveVersion(version, info, ok)
}

// resolveVersion decides the version to report (FR-003 to FR-005). set is the
// value given with -ldflags "-X main.version=..."; info and ok are what
// debug.ReadBuildInfo returned. It is a pure function so every case can be
// tested without building binaries.
func resolveVersion(set string, info *debug.BuildInfo, ok bool) string {
	// 1. A version set at build time is reported as given (FR-003).
	if set != "" && set != "dev" {
		return strings.TrimPrefix(set, "v")
	}
	if !ok || info == nil {
		return devVersion
	}
	recorded := strings.TrimPrefix(info.Main.Version, "v")

	// Split off build metadata such as "+dirty" (uncommitted changes).
	release, _, hasMeta := strings.Cut(recorded, "+")

	switch {
	case noBaseRe.MatchString(release):
		// A pseudo-version with no tag before it.
		return devVersion
	case afterTagRe.MatchString(release):
		// A pseudo-version after a tag (FR-005).
		base := afterTagRe.FindStringSubmatch(release)[1]
		if !semverRe.MatchString(base) {
			return devVersion
		}
		if strings.Contains(base, "-") {
			return base + ".dev" // after a pre-release: 0.1.0-rc.1.dev
		}
		return base + "-dev" // Go already raised the patch: 0.1.1-dev after 0.1.0
	case !semverRe.MatchString(release):
		// (devel), an empty version, or anything else that is not a release.
		return devVersion
	case !hasMeta:
		// 2. A clean release: go install at a tag, or a clean checkout at a tag (FR-004).
		return release
	case strings.Contains(release, "-"):
		// A tagged pre-release with uncommitted changes.
		return release + ".dev"
	default:
		// A tagged stable release with uncommitted changes: next patch (FR-005).
		return nextPatch(release) + "-dev"
	}
}

// nextPatch returns MAJOR.MINOR.(PATCH+1) for a stable version that matched
// semverRe, so its parts are known to be numbers.
func nextPatch(v string) string {
	parts := strings.SplitN(v, ".", 3)
	patch, _ := strconv.Atoi(parts[2])
	return parts[0] + "." + parts[1] + "." + strconv.Itoa(patch+1)
}
