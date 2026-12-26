package distribution

import "testing"

func TestStatusString(t *testing.T) {
	t.Parallel()

	tests := []struct {
		status   Status
		expected string
	}{
		{UpToDate, "up to date"},
		{UpdateAvailable, "update available"},
		{DistributionAhead, "distribution ahead"},
		{Diverged, "diverged histories"},
		{Unrelated, "unrelated histories"},
		{NotInitialized, "not initialized"},
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			if got := tt.status.String(); got != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, got)
			}
		})
	}
}

func TestStatusZeroValueIsUnknown(t *testing.T) {
	t.Parallel()

	var status Status

	if status != Unknown {
		t.Fatalf("expected Unknown, got %d", status)
	}

	if status.String() != "unknown" {
		t.Errorf("expected unknown, got %q", status.String())
	}
}

func TestStatusStringHandlesUndefinedValues(t *testing.T) {
	t.Parallel()

	for _, status := range []Status{99, 255} {
		if got := status.String(); got != "unknown" {
			t.Errorf(
				"expected unknown for status %d, got %q",
				status,
				got,
			)
		}
	}
}
