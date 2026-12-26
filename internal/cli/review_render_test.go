package cli

import (
	"bytes"
	"errors"
	"testing"
)

// TestWriteReviewResultText verifies that review plans and
// completed reviews preserve their original textual output.
func TestWriteReviewResultText(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		result reviewReport
		want   string
	}{
		{
			name: "dry run requiring merge",
			result: reviewReport{
				Package: "core",
				Base:    "main",
				Remote:  "1111111",
				Local:   "2222222",
				Branch:  "review/core",
				Merge:   true,
				DryRun:  true,
			},
			want: "Dry run (no push): review/core -> main\n" +
				"Base 1111111, source 2222222, merge true\n",
		},
		{
			name: "dry run without merge",
			result: reviewReport{
				Package: "core",
				Base:    "main",
				Remote:  "1111111",
				Local:   "2222222",
				Branch:  "review/core",
				DryRun:  true,
			},
			want: "Dry run (no push): review/core -> main\n" +
				"Base 1111111, source 2222222, merge false\n",
		},
		{
			name: "published review",
			result: reviewReport{
				Package: "core",
				Base:    "main",
				Branch:  "review/core",
				Tip:     "3333333",
			},
			want: "Verified review/core at 3333333. " +
				"Open a pull request into main and use a merge commit.\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var out bytes.Buffer

			cmd := packageCommand{
				stdout: &out,
				options: options{
					review: true,
					dryRun: tt.result.DryRun,
				},
			}

			if err := cmd.writeReviewResult(tt.result); err != nil {
				t.Fatalf("render review result: %v", err)
			}

			if got := out.String(); got != tt.want {
				t.Errorf(
					"unexpected review output\nwant: %q\ngot:  %q",
					tt.want,
					got,
				)
			}
		})
	}
}

// TestWriteReviewResultTextPropagatesErrors verifies that
// textual review rendering preserves destination write errors.
func TestWriteReviewResultTextPropagatesErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		dryRun bool
	}{
		{
			name:   "dry run",
			dryRun: true,
		},
		{
			name: "published review",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			expected := errors.New("review output write failure")

			cmd := packageCommand{
				stdout: failingOutputWriter{
					err: expected,
				},
				options: options{
					review: true,
					dryRun: tt.dryRun,
				},
			}

			result := reviewReport{
				Package: "core",
				Base:    "main",
				Branch:  "review/core",
				DryRun:  tt.dryRun,
			}

			err := cmd.writeReviewResult(result)

			if !errors.Is(err, expected) {
				t.Fatalf("expected %v, got %v", expected, err)
			}
		})
	}
}
