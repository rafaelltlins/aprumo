package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/rafaelltlins/aprumo/internal/core"
	"github.com/rafaelltlins/aprumo/internal/dotnet"
	"github.com/rafaelltlins/aprumo/internal/report"
	"github.com/rafaelltlins/aprumo/internal/rules"
	"github.com/rafaelltlins/aprumo/internal/speckit"
)

// version is set at build time with -ldflags "-X main.version=...".
var version = "dev"

// Exit codes (contracts/cli.md).
const (
	exitOK    = 0 // audit completed, no findings
	exitDrift = 1 // audit completed, at least one finding
	exitError = 2 // audit could not complete
)

const usage = `Usage:
  aprumo audit [<repository>]   audit the repository (default: current directory)
  aprumo version                print the version
  aprumo help                   print this help

Exit codes: 0 no findings, 1 findings, 2 the audit could not run.
`

// run is the testable entry point: it never calls os.Exit and writes only to
// the given streams.
func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stdout, usage)
		return exitOK
	}
	switch args[0] {
	case "help", "-h", "--help":
		fmt.Fprint(stdout, usage)
		return exitOK
	case "version":
		fmt.Fprintf(stdout, "aprumo %s\n", version)
		return exitOK
	case "audit":
		return runAudit(args[1:], stdout, stderr)
	default:
		fmt.Fprintf(stderr, "aprumo: error: unknown command %q\n\n%s", args[0], usage)
		return exitError
	}
}

func runAudit(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("audit", flag.ContinueOnError)
	fs.SetOutput(io.Discard) // errors are reported below, in our own format
	if err := fs.Parse(args); err != nil {
		return fail(stderr, err)
	}
	if fs.NArg() > 1 {
		return fail(stderr, fmt.Errorf("expected at most one repository path, got %d", fs.NArg()))
	}
	repo := "."
	if fs.NArg() == 1 {
		repo = fs.Arg(0)
	}

	root, err := filepath.Abs(repo)
	if err != nil {
		return fail(stderr, err)
	}
	if info, err := os.Stat(root); err != nil || !info.IsDir() {
		return fail(stderr, fmt.Errorf("repository %q is not a directory", repo))
	}

	auditor := core.Auditor{
		Specs:            speckit.New(root),
		Tests:            dotnet.New(root),
		Checks:           checks(),
		Version:          version,
		SupportedSpecKit: speckit.SupportedVersion,
	}
	rep, err := auditor.Run()
	if err != nil {
		return fail(stderr, err)
	}

	// Render fully before writing, so a failure never leaves a partial report.
	var out bytes.Buffer
	if err := report.WriteText(&out, rep); err != nil {
		return fail(stderr, err)
	}
	if _, err := stdout.Write(out.Bytes()); err != nil {
		return fail(stderr, err)
	}
	if rep.ExitCode != 0 {
		return exitDrift
	}
	return exitOK
}

// checks lists the audit rules that run, in no particular order (findings are sorted).
func checks() []core.Check {
	return []core.Check{
		rules.UncoveredRequirement{},
		rules.OrphanLink{},
	}
}

// fail reports an error that stopped the audit and returns exit code 2.
func fail(stderr io.Writer, err error) int {
	if errors.Is(err, flag.ErrHelp) {
		err = errors.New("use 'aprumo help' for usage")
	}
	fmt.Fprintf(stderr, "aprumo: error: %v\n", err)
	return exitError
}
