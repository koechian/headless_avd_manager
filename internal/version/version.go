// Package version provides build and version metadata for avdm.
//
// Version values are set at build time via ldflags. See the Makefile
// for the exact flags used during compilation.
package version

import "fmt"

// These variables are set at build time using -ldflags.
var (
	// Version is the semantic version (e.g., "0.1.0").
	Version = "dev"

	// Commit is the git commit SHA at build time.
	Commit = "unknown"

	// Date is the build date in ISO 8601 format.
	Date = "unknown"
)

// String returns a formatted version string suitable for display.
func String() string {
	return fmt.Sprintf("avdm %s (commit: %s, built: %s)", Version, Commit, Date)
}
