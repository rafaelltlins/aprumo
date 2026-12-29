package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/rafaelltlins/aprumo/internal/config"
	"github.com/rafaelltlins/aprumo/internal/core"
	"github.com/rafaelltlins/aprumo/internal/dotnet"
	"github.com/rafaelltlins/aprumo/internal/golang"
	"github.com/rafaelltlins/aprumo/internal/javascript"
	"github.com/rafaelltlins/aprumo/internal/report"
	"github.com/rafaelltlins/aprumo/internal/results"
	"github.com/rafaelltlins/aprumo/internal/rules"
	"github.com/rafaelltlins/aprumo/internal/speckit"
)

// version is set at build time with -ldflags "-X main.version=...". "dev" (the
// placeholder the build scripts pass) counts as not set: currentVersion then
// derives the version from what the Go tool recorded (spec 003, research R6).
var version = "dev"

// Exit codes (contracts/cli.md).
const (
	exitOK    = 0 // audit completed, no findings
	exitDrift = 1 // audit completed, at least one finding
	exitError = 2 // audit could not complete
)

const usage = `Usage:
  aprumo audit [--config <file>] [--json <file>] [<repository>]
                                audit the repository (default: current directory)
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
		fmt.Fprintf(stdout, "aprumo %s\n", currentVersion())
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
	configPath := fs.String("config", "", "configuration file")
	jsonPath := fs.String("json", "", "also write the report as JSON to this file")
	positional, err := parseInterspersed(fs, args)
	if err != nil {
		return fail(stderr, err)
	}
	if len(positional) > 1 {
		return fail(stderr, fmt.Errorf("expected at most one repository path, got %d", len(positional)))
	}
	repo := "."
	if len(positional) == 1 {
		repo = positional[0]
	}

	root, err := filepath.Abs(repo)
	if err != nil {
		return fail(stderr, err)
	}
	if info, err := os.Stat(root); err != nil || !info.IsDir() {
		return fail(stderr, fmt.Errorf("repository %q is not a directory", repo))
	}

	// --config is resolved against the current directory; without it, an
	// optional aprumo.yml at the repository root is used.
	cfgFile, cfgRequired := filepath.Join(root, config.FileName), false
	if *configPath != "" {
		cfgFile, cfgRequired = *configPath, true
	}
	cfg, err := config.Load(cfgFile, cfgRequired)
	if err != nil {
		return fail(stderr, err)
	}

	// The exclusion applies to test sources and result files only: the specs
	// directory and the configuration file are named explicitly (FR-012).
	exclude, err := core.NewExclusion(cfg.Exclude)
	if err != nil {
		return fail(stderr, err)
	}
	specs := &speckit.Source{Root: root, SpecsDir: cfg.Specs}
	dotnetTests := &dotnet.Source{Root: root, Exclude: exclude}
	if cfg.DotnetProjects != nil { // a setting for one language leaves the other detected
		if dotnetTests.Projects, err = dotnet.MatchProjects(root, cfg.DotnetProjects, exclude); err != nil {
			return fail(stderr, err)
		}
	}
	goTests := &golang.Source{Root: root, Exclude: exclude}
	if cfg.GoProjects != nil {
		if goTests.Modules, err = golang.MatchModules(root, cfg.GoProjects, exclude); err != nil {
			return fail(stderr, err)
		}
	}
	jsTests := &javascript.Source{Root: root, Files: cfg.JavaScriptFiles, Exclude: exclude}
	resultFiles := &results.Source{Root: root, Globs: cfg.TestResults, Exclude: exclude}

	auditor := core.Auditor{
		Specs:            specs,
		Tests:            core.TestSources{dotnetTests, goTests, jsTests},
		Results:          resultFiles,
		Matchers:         []core.ResultMatcher{jsTests},
		Entries:          resultFiles,
		Checks:           checks(),
		Version:          currentVersion(),
		SupportedSpecKit: speckit.SupportedVersion,
	}
	rep, err := auditor.Run()
	if err != nil {
		return fail(stderr, err)
	}

	// Render everything before writing anything, so a failure never leaves a
	// partial report and exit 2 never comes with output.
	var text, js bytes.Buffer
	if err := report.WriteText(&text, rep); err != nil {
		return fail(stderr, err)
	}
	if *jsonPath != "" {
		inputs := []string{cfgFile}
		for _, rel := range concat(specs.InputFiles(), dotnetTests.InputFiles(), goTests.InputFiles(), jsTests.InputFiles(), resultFiles.InputFiles()) {
			inputs = append(inputs, filepath.Join(root, filepath.FromSlash(rel)))
		}
		if isInput(*jsonPath, inputs) {
			return fail(stderr, fmt.Errorf("--json %s is an audit input; choose another file", *jsonPath))
		}
		if err := report.WriteJSON(&js, rep); err != nil {
			return fail(stderr, err)
		}
		if err := writeFileAtomic(*jsonPath, js.Bytes()); err != nil {
			return fail(stderr, fmt.Errorf("--json: %v", err))
		}
	}
	if _, err := stdout.Write(text.Bytes()); err != nil {
		return fail(stderr, err)
	}
	if rep.ExitCode != 0 {
		return exitDrift
	}
	return exitOK
}

func concat(lists ...[]string) []string {
	var out []string
	for _, l := range lists {
		out = append(out, l...)
	}
	return out
}

// parseInterspersed parses flags that may come before or after positional
// arguments ("audit repo --json out.json"), which flag.Parse alone does not allow.
func parseInterspersed(fs *flag.FlagSet, args []string) ([]string, error) {
	var positional []string
	for {
		if err := fs.Parse(args); err != nil {
			return nil, err
		}
		args = fs.Args()
		if len(args) == 0 {
			return positional, nil
		}
		if args[0] == "--" { // everything after "--" is positional
			return append(positional, args[1:]...), nil
		}
		positional = append(positional, args[0])
		args = args[1:]
	}
}

// isInput reports whether path names the same existing file as one of inputs.
// os.SameFile compares file identity, so case, "..", and links do not matter.
func isInput(path string, inputs []string) bool {
	target, err := os.Stat(path)
	if err != nil {
		return false // a file that does not exist was not read
	}
	for _, in := range inputs {
		if info, err := os.Stat(in); err == nil && os.SameFile(target, info) {
			return true
		}
	}
	return false
}

// writeFileAtomic writes data to a temporary file next to path and renames it
// into place, so a failed write never leaves a partial file behind.
func writeFileAtomic(path string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".aprumo-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // no-op after a successful rename
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// checks lists the audit rules that run, in no particular order (findings are sorted).
func checks() []core.Check {
	return []core.Check{
		rules.UncoveredRequirement{},
		rules.OrphanLink{},
		rules.UnprovenTask{},
	}
}

// fail reports an error that stopped the audit and returns exit code 2.
func fail(stderr io.Writer, err error) int {
	if errors.Is(err, flag.ErrHelp) {
		err = errors.New("use 'aprumo help' for usage")
	}
	// Every line carries the prefix, so multi-line errors stay greppable.
	for _, line := range strings.Split(err.Error(), "\n") {
		fmt.Fprintf(stderr, "aprumo: error: %s\n", line)
	}
	return exitError
}
