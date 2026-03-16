package doctor

import "testing"

func TestStatusString(t *testing.T) {
	cases := []struct {
		status Status
		want   string
	}{
		{StatusPass, "pass"},
		{StatusWarn, "warn"},
		{StatusFail, "fail"},
	}
	for _, tc := range cases {
		got := tc.status.String()
		if got != tc.want {
			t.Errorf("Status(%d).String() = %q, want %q", tc.status, got, tc.want)
		}
	}
}

func TestStatusSymbol(t *testing.T) {
	cases := []struct {
		status Status
		want   string
	}{
		{StatusPass, "✓"},
		{StatusWarn, "!"},
		{StatusFail, "✗"},
	}
	for _, tc := range cases {
		got := tc.status.Symbol()
		if got != tc.want {
			t.Errorf("Status(%d).Symbol() = %q, want %q", tc.status, got, tc.want)
		}
	}
}

func TestReportCounts(t *testing.T) {
	r := &Report{
		Checks: []CheckResult{
			{Status: StatusPass},
			{Status: StatusPass},
			{Status: StatusWarn},
			{Status: StatusFail},
		},
	}

	if got := r.Passed(); got != 2 {
		t.Errorf("Passed() = %d, want 2", got)
	}
	if got := r.Warnings(); got != 1 {
		t.Errorf("Warnings() = %d, want 1", got)
	}
	if got := r.Failures(); got != 1 {
		t.Errorf("Failures() = %d, want 1", got)
	}
}

func TestReportIsHealthy(t *testing.T) {
	healthy := &Report{
		Checks: []CheckResult{
			{Status: StatusPass},
			{Status: StatusWarn},
		},
	}
	if !healthy.IsHealthy() {
		t.Error("expected IsHealthy() = true when no failures")
	}

	unhealthy := &Report{
		Checks: []CheckResult{
			{Status: StatusPass},
			{Status: StatusFail},
		},
	}
	if unhealthy.IsHealthy() {
		t.Error("expected IsHealthy() = false when failures exist")
	}
}

func TestReportEmpty(t *testing.T) {
	r := &Report{}
	if r.Passed() != 0 || r.Warnings() != 0 || r.Failures() != 0 {
		t.Error("expected all counts to be 0 for empty report")
	}
	if !r.IsHealthy() {
		t.Error("expected empty report to be healthy")
	}
}
