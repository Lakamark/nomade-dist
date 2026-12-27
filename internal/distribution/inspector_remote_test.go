package distribution

import (
	"context"
	"errors"
	"testing"
)

func TestInspectorInspectRemoteRejectsShallowRepository(t *testing.T) {
	t.Parallel()

	repository := &stubRepository{
		shallow: true,

		resolveCommit: func(
			ctx context.Context,
			revision string,
		) (string, error) {
			t.Fatal("unexpected commit resolution")
			return "", nil
		},

		fetchBranch: func(
			ctx context.Context,
			remote string,
			branch string,
		) (string, error) {
			t.Fatal("unexpected remote fetch")
			return "", nil
		},
	}

	inspector := NewInspector(repository)

	status, err := inspector.InspectRemote(
		context.Background(),
		"extracted",
		"https://example.invalid/core.git",
		"main",
	)

	if !errors.Is(err, ErrShallowRepository) {
		t.Fatalf("expected ErrShallowRepository, got %v", err)
	}

	if status != Unknown {
		t.Errorf("expected Unknown, got %s", status)
	}
}

func TestInspectorInspectRemotePreservesShallowInspectionError(
	t *testing.T,
) {
	t.Parallel()

	expected := errors.New("unable to inspect repository history")

	repository := &stubRepository{
		shallowErr: expected,

		resolveCommit: func(
			ctx context.Context,
			revision string,
		) (string, error) {
			t.Fatal("unexpected commit resolution")
			return "", nil
		},

		fetchBranch: func(
			ctx context.Context,
			remote string,
			branch string,
		) (string, error) {
			t.Fatal("unexpected remote fetch")
			return "", nil
		},
	}

	inspector := NewInspector(repository)

	status, err := inspector.InspectRemote(
		context.Background(),
		"extracted",
		"https://example.invalid/core.git",
		"main",
	)

	if !errors.Is(err, expected) {
		t.Fatalf("expected original error, got %v", err)
	}

	if status != Unknown {
		t.Errorf("expected Unknown, got %s", status)
	}
}

func TestInspectorInspectRemotePreservesExtractedCommitResolutionError(
	t *testing.T,
) {
	t.Parallel()

	expected := errors.New("unable to resolve extracted commit")

	repository := &stubRepository{
		resolveCommit: func(
			ctx context.Context,
			revision string,
		) (string, error) {
			if revision != "extracted" {
				t.Fatalf("unexpected revision %q", revision)
			}

			return "", expected
		},

		fetchBranch: func(
			ctx context.Context,
			remote string,
			branch string,
		) (string, error) {
			t.Fatal("unexpected remote fetch")
			return "", nil
		},
	}

	inspector := NewInspector(repository)

	status, err := inspector.InspectRemote(
		context.Background(),
		"extracted",
		"https://example.invalid/core.git",
		"main",
	)

	if !errors.Is(err, expected) {
		t.Fatalf("expected original resolution error, got %v", err)
	}

	if status != Unknown {
		t.Errorf("expected Unknown, got %s", status)
	}
}

func TestInspectorInspectRemotePreservesFetchError(t *testing.T) {
	t.Parallel()

	expected := errors.New("unable to fetch remote branch")

	repository := &stubRepository{
		resolveCommit: func(
			ctx context.Context,
			revision string,
		) (string, error) {
			if revision != "extracted" {
				t.Fatalf("unexpected revision %q", revision)
			}

			return "resolved-extracted", nil
		},

		fetchBranch: func(
			ctx context.Context,
			remote string,
			branch string,
		) (string, error) {
			if remote != "https://example.invalid/core.git" {
				t.Fatalf("unexpected remote %q", remote)
			}

			if branch != "main" {
				t.Fatalf("unexpected branch %q", branch)
			}

			return "", expected
		},

		mergeBase: func(
			ctx context.Context,
			left string,
			right string,
		) (string, bool, error) {
			t.Fatal("unexpected merge base resolution")
			return "", false, nil
		},
	}

	inspector := NewInspector(repository)

	status, err := inspector.InspectRemote(
		context.Background(),
		"extracted",
		"https://example.invalid/core.git",
		"main",
	)

	if !errors.Is(err, expected) {
		t.Fatalf("expected original fetch error, got %v", err)
	}

	if status != Unknown {
		t.Errorf("expected Unknown, got %s", status)
	}
}

func TestInspectorInspectRemoteReturnsUpToDateForIdenticalCommits(
	t *testing.T,
) {
	t.Parallel()

	resolveCalls := 0
	fetchCalls := 0

	repository := &stubRepository{
		resolveCommit: func(
			ctx context.Context,
			revision string,
		) (string, error) {
			resolveCalls++

			if revision != "extracted" {
				t.Fatalf("unexpected revision %q", revision)
			}

			return "identical-commit", nil
		},

		fetchBranch: func(
			ctx context.Context,
			remote string,
			branch string,
		) (string, error) {
			fetchCalls++

			if remote != "https://example.invalid/core.git" {
				t.Fatalf("unexpected remote %q", remote)
			}

			if branch != "main" {
				t.Fatalf("unexpected branch %q", branch)
			}

			return "identical-commit", nil
		},

		mergeBase: func(
			ctx context.Context,
			left string,
			right string,
		) (string, bool, error) {
			t.Fatal("unexpected merge base resolution")
			return "", false, nil
		},

		resolveTree: func(
			ctx context.Context,
			revision string,
		) (string, error) {
			t.Fatal("unexpected tree resolution")
			return "", nil
		},
	}

	inspector := NewInspector(repository)

	status, err := inspector.InspectRemote(
		context.Background(),
		"extracted",
		"https://example.invalid/core.git",
		"main",
	)

	if err != nil {
		t.Fatalf("unexpected inspection error: %v", err)
	}

	if status != UpToDate {
		t.Errorf("expected UpToDate, got %s", status)
	}

	if resolveCalls != 1 {
		t.Errorf("expected one commit resolution, got %d", resolveCalls)
	}

	if fetchCalls != 1 {
		t.Errorf("expected one remote fetch, got %d", fetchCalls)
	}
}

func TestInspectorInspectRemoteReturnsUpdateAvailable(t *testing.T) {
	t.Parallel()

	repository := &stubRepository{
		resolveCommit: func(
			ctx context.Context,
			revision string,
		) (string, error) {
			if revision != "extracted" {
				t.Fatalf("unexpected revision %q", revision)
			}

			return "commit-b", nil
		},

		fetchBranch: func(
			ctx context.Context,
			remote string,
			branch string,
		) (string, error) {
			return "commit-a", nil
		},

		mergeBase: func(
			ctx context.Context,
			left string,
			right string,
		) (string, bool, error) {
			if left != "commit-b" || right != "commit-a" {
				t.Fatalf(
					"unexpected commits %q and %q",
					left,
					right,
				)
			}

			return "commit-a", true, nil
		},

		resolveTree: func(
			ctx context.Context,
			revision string,
		) (string, error) {
			switch revision {
			case "commit-a":
				return "tree-a", nil
			case "commit-b":
				return "tree-b", nil
			default:
				t.Fatalf("unexpected revision %q", revision)
				return "", nil
			}
		},
	}

	inspector := NewInspector(repository)

	status, err := inspector.InspectRemote(
		context.Background(),
		"extracted",
		"https://example.invalid/core.git",
		"main",
	)
	if err != nil {
		t.Fatalf("unexpected inspection error: %v", err)
	}

	if status != UpdateAvailable {
		t.Errorf("expected UpdateAvailable, got %s", status)
	}
}

func TestInspectorInspectRemotePreservesComparisonError(
	t *testing.T,
) {
	t.Parallel()

	expected := errors.New("unable to determine merge base")

	repository := &stubRepository{
		resolveCommit: func(
			ctx context.Context,
			revision string,
		) (string, error) {
			return "local-commit", nil
		},

		fetchBranch: func(
			ctx context.Context,
			remote string,
			branch string,
		) (string, error) {
			return "remote-commit", nil
		},

		mergeBase: func(
			ctx context.Context,
			left string,
			right string,
		) (string, bool, error) {
			return "", false, expected
		},
	}

	inspector := NewInspector(repository)

	status, commit, err := inspector.InspectRemoteWithCommit(
		context.Background(),
		"extracted",
		"https://example.invalid/toolkit.git",
		"main",
	)

	if !errors.Is(err, expected) {
		t.Fatalf("expected comparison error, got %v", err)
	}

	if status != Unknown {
		t.Fatalf("expected Unknown, got %s", status)
	}

	if commit != "" {
		t.Fatalf("expected no remote commit, got %q", commit)
	}
}
