package core

// SpecSet is what an SDD adapter returns: every feature, with its requirements
// and tasks, and the SDD tool version found in the repository ("" if unknown).
type SpecSet struct {
	Features        []Feature
	DetectedVersion string
}

// SpecSource reads requirements and tasks from an SDD framework's artifacts.
// The first adapter is internal/speckit.
type SpecSource interface {
	Load() (SpecSet, error)
}

// TestSource finds tests and their requirement links in an audited language.
// The first adapter is internal/dotnet.
type TestSource interface {
	Tests() ([]Test, error)
}

// ResultSource reads test outcomes from result files.
// The first adapters are internal/results/trx and internal/results/junit.
type ResultSource interface {
	Results() ([]TestResult, error)
}

// Input is everything a rule can look at.
type Input struct {
	Features []Feature
	Tests    []Test
	Results  []TestResult
}

// Check is one audit rule.
type Check interface {
	ID() RuleID
	Check(in Input) []Finding
}
