package job

import (
	"errors"
	"fmt"
	"testing"
)

// TestPreserveCancellationError verifies that process failures
// and cancellation failures remain independently identifiable.
func TestPreserveCancellationError(t *testing.T) {
	t.Parallel()

	processErr := errors.New("process failed")

	tests := []struct {
		name      string
		waitErr   error
		cancelErr error
	}{
		{
			name: "successful execution",
		},
		{
			name:    "process failure",
			waitErr: processErr,
		},
		{
			name:      "cancellation failure",
			cancelErr: errJobWaitTimeout,
		},
		{
			name:      "combined failures",
			waitErr:   processErr,
			cancelErr: errJobWaitTimeout,
		},
		{
			name: "already wrapped cancellation failure",
			waitErr: fmt.Errorf(
				"cancel process: %w",
				errJobWaitTimeout,
			),
			cancelErr: errJobWaitTimeout,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			failures := make(chan error, 1)

			if tt.cancelErr != nil {
				failures <- tt.cancelErr
			}

			err := preserveCancellationError(
				tt.waitErr,
				failures,
			)

			if tt.waitErr == nil && tt.cancelErr == nil {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}

				return
			}

			if tt.waitErr != nil && !errors.Is(err, tt.waitErr) {
				t.Fatal("process failure was lost")
			}

			if tt.cancelErr != nil &&
				!errors.Is(err, tt.cancelErr) {
				t.Fatal("cancellation failure was lost")
			}

			if tt.cancelErr != nil &&
				errors.Is(tt.waitErr, tt.cancelErr) &&
				err != tt.waitErr {
				t.Fatal("cancellation failure was duplicated")
			}
		})
	}
}
