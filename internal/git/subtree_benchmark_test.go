package git

import (
	"context"
	"os"
	"testing"
	"time"
)

func BenchmarkRepositorySplitSubtree(b *testing.B) {
	directory := os.Getenv("NOMADRELAY_BENCH_REPOSITORY")
	revision := os.Getenv("NOMADRELAY_BENCH_REVISION")
	expected := os.Getenv("NOMADRELAY_BENCH_EXPECTED")

	if directory == "" || revision == "" || expected == "" {
		b.Skip("benchmark repository configuration is missing")
	}

	repository := NewRepository(directory)

	for b.Loop() {
		ctx, cancel := context.WithTimeout(
			context.Background(),
			2*time.Minute,
		)

		commit, err := repository.SplitSubtree(
			ctx,
			revision,
			"packages/core",
		)

		cancel()

		if err != nil {
			b.Fatalf("unable to split subtree: %v", err)
		}

		if commit != expected {
			b.Fatalf(
				"expected commit %q, got %q",
				expected,
				commit,
			)
		}
	}
}

func BenchmarkRepositorySplitSubtreeCached(b *testing.B) {
	directory := os.Getenv("NOMADRELAY_BENCH_REPOSITORY")
	revision := os.Getenv("NOMADRELAY_BENCH_REVISION")
	expected := os.Getenv("NOMADRELAY_BENCH_EXPECTED")

	if directory == "" || revision == "" || expected == "" {
		b.Skip("benchmark repository configuration is missing")
	}

	repository := NewRepository(directory)

	for b.Loop() {
		ctx, cancel := context.WithTimeout(
			context.Background(),
			2*time.Minute,
		)

		commit, err := repository.SplitSubtreeCached(
			ctx,
			revision,
			"packages/core",
		)

		cancel()

		if err != nil {
			b.Fatalf("cached extraction failed: %v", err)
		}

		if commit != expected {
			b.Fatalf(
				"expected commit %q, got %q",
				expected,
				commit,
			)
		}
	}
}
