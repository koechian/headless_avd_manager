package version

import (
	"strings"
	"testing"
)

func TestString(t *testing.T) {
	s := String()
	if !strings.HasPrefix(s, "avdm ") {
		t.Errorf("expected version string to start with 'avdm ', got: %s", s)
	}
	if !strings.Contains(s, Version) {
		t.Errorf("expected version string to contain version %q, got: %s", Version, s)
	}
	if !strings.Contains(s, Commit) {
		t.Errorf("expected version string to contain commit %q, got: %s", Commit, s)
	}
}

func TestStringWithBuildValues(t *testing.T) {
	// Save originals
	origVersion, origCommit, origDate := Version, Commit, Date
	defer func() {
		Version, Commit, Date = origVersion, origCommit, origDate
	}()

	Version = "1.2.3"
	Commit = "abc1234"
	Date = "2026-01-01"

	s := String()
	expected := "avdm 1.2.3 (commit: abc1234, built: 2026-01-01)"
	if s != expected {
		t.Errorf("expected %q, got %q", expected, s)
	}
}
