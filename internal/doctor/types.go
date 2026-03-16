// Package doctor provides environment health checks for the avdm tool.
//
// It inspects the host system to verify that all Android SDK components
// required by avdm are installed, correctly configured, and functional.
// Results are returned as structured data so they can be rendered both
// in the TUI and in plain-text CLI output.
package doctor

// Status represents the result of a single health check.
type Status int

const (
	// StatusPass indicates the check completed successfully.
	StatusPass Status = iota

	// StatusWarn indicates a non-fatal issue that may affect functionality.
	StatusWarn

	// StatusFail indicates a fatal issue that will prevent avdm from working.
	StatusFail
)

// String returns a human-readable label for the status.
func (s Status) String() string {
	switch s {
	case StatusPass:
		return "pass"
	case StatusWarn:
		return "warn"
	case StatusFail:
		return "fail"
	default:
		return "unknown"
	}
}

// Symbol returns the display symbol for the status (used in TUI and CLI output).
func (s Status) Symbol() string {
	switch s {
	case StatusPass:
		return "✓"
	case StatusWarn:
		return "!"
	case StatusFail:
		return "✗"
	default:
		return "?"
	}
}

// CheckResult holds the outcome of a single doctor check.
type CheckResult struct {
	// Name is a short, human-readable name for the check.
	Name string

	// Status is the outcome: pass, warn, or fail.
	Status Status

	// Detail is a concise description of what was found (e.g., version strings).
	Detail string

	// Recommendation is an actionable fix suggestion. Empty if Status is pass.
	Recommendation string
}

// Report is the aggregated result of all doctor checks.
type Report struct {
	Checks []CheckResult
}

// Passed returns the number of checks that passed.
func (r *Report) Passed() int {
	return r.countByStatus(StatusPass)
}

// Warnings returns the number of checks that produced a warning.
func (r *Report) Warnings() int {
	return r.countByStatus(StatusWarn)
}

// Failures returns the number of checks that failed.
func (r *Report) Failures() int {
	return r.countByStatus(StatusFail)
}

// IsHealthy returns true if no checks failed.
func (r *Report) IsHealthy() bool {
	return r.Failures() == 0
}

func (r *Report) countByStatus(s Status) int {
	count := 0
	for _, c := range r.Checks {
		if c.Status == s {
			count++
		}
	}
	return count
}
