package distribution

import (
	"context"
	"errors"
	"testing"
)

type stubRepository struct {
	shallow       bool
	shallowErr    error
	resolveCommit func(context.Context, string) (string, error)
	isRemoteEmpty func(context.Context, string) (bool, error)
	fetchBranch   func(context.Context, string, string) (string, error)
	mergeBase     func(context.Context, string, string) (string, bool, error)
	resolveTree   func(context.Context, string) (string, error)
}

func (r *stubRepository) IsShallow(
	ctx context.Context,
) (bool, error) {
	return r.shallow, r.shallowErr
}

func (r *stubRepository) ResolveCommit(
	ctx context.Context,
	revision string,
) (string, error) {
	return r.resolveCommit(ctx, revision)
}

func (r *stubRepository) FetchBranch(
	ctx context.Context,
	remote string,
	branch string,
) (string, error) {
	return r.fetchBranch(ctx, remote, branch)
}

func (r *stubRepository) IsRemoteEmpty(
	ctx context.Context,
	remote string,
) (bool, error) {
	if r.isRemoteEmpty == nil {
		panic("unexpected call to IsRemoteEmpty")
	}

	return r.isRemoteEmpty(ctx, remote)
}

func (r *stubRepository) MergeBase(
	ctx context.Context,
	left string,
	right string,
) (string, bool, error) {
	return r.mergeBase(ctx, left, right)
}

func (r *stubRepository) ResolveTree(
	ctx context.Context,
	revision string,
) (string, error) {
	return r.resolveTree(ctx, revision)
}

func TestInspectorRejectsShallowRepository(t *testing.T) {
	t.Parallel()

	repository := &stubRepository{
		shallow: true,
	}

	inspector := NewInspector(repository)

	status, err := inspector.Inspect(
		context.Background(),
		"extracted",
		"distribution",
	)

	if !errors.Is(err, ErrShallowRepository) {
		t.Fatalf("expected ErrShallowRepository, got %v", err)
	}

	if status != Unknown {
		t.Errorf("expected Unknown, got %s", status)
	}
}

func TestInspectorPreservesShallowInspectionError(t *testing.T) {
	t.Parallel()

	original := errors.New("repository inspection failed")

	repository := &stubRepository{
		shallowErr: original,
	}

	inspector := NewInspector(repository)

	status, err := inspector.Inspect(
		context.Background(),
		"extracted",
		"distribution",
	)

	if !errors.Is(err, original) {
		t.Fatalf("expected original error, got %v", err)
	}

	if status != Unknown {
		t.Errorf("expected Unknown, got %s", status)
	}
}

func TestInspectorPreservesExtractedCommitResolutionError(t *testing.T) {
	t.Parallel()

	original := errors.New("unable to resolve extracted commit")

	repository := &stubRepository{
		resolveCommit: func(
			ctx context.Context,
			revision string,
		) (string, error) {
			if revision != "extracted" {
				t.Fatalf("unexpected revision: %s", revision)
			}

			return "", original
		},
	}

	inspector := NewInspector(repository)

	status, err := inspector.Inspect(
		context.Background(),
		"extracted",
		"distribution",
	)

	if !errors.Is(err, original) {
		t.Fatalf("expected original error, got %v", err)
	}

	if status != Unknown {
		t.Errorf("expected Unknown, got %s", status)
	}
}

func TestInspectorPreservesDistributionCommitResolutionError(t *testing.T) {
	t.Parallel()

	original := errors.New("unable to resolve distribution commit")

	var revisions []string

	repository := &stubRepository{
		resolveCommit: func(
			ctx context.Context,
			revision string,
		) (string, error) {
			revisions = append(revisions, revision)

			switch revision {
			case "extracted":
				return "resolved-extracted", nil
			case "distribution":
				return "", original
			default:
				t.Fatalf("unexpected revision: %s", revision)
				return "", nil
			}
		},
	}

	inspector := NewInspector(repository)

	status, err := inspector.Inspect(
		context.Background(),
		"extracted",
		"distribution",
	)

	if !errors.Is(err, original) {
		t.Fatalf("expected original error, got %v", err)
	}

	if status != Unknown {
		t.Errorf("expected Unknown, got %s", status)
	}

	if len(revisions) != 2 ||
		revisions[0] != "extracted" ||
		revisions[1] != "distribution" {
		t.Errorf("unexpected resolution sequence: %v", revisions)
	}
}

func TestInspectorReturnsUpToDateForIdenticalCommits(t *testing.T) {
	t.Parallel()

	const commit = "a0eb46cb21a8720ece1f2b50f3a50325d6b6832c"

	var resolutions int

	repository := &stubRepository{
		resolveCommit: func(
			ctx context.Context,
			revision string,
		) (string, error) {
			resolutions++

			switch revision {
			case "extracted", "distribution":
				return commit, nil
			default:
				t.Fatalf("unexpected revision: %s", revision)
				return "", nil
			}
		},
	}

	inspector := NewInspector(repository)

	status, err := inspector.Inspect(
		context.Background(),
		"extracted",
		"distribution",
	)
	if err != nil {
		t.Fatalf("unexpected inspection error: %v", err)
	}

	if status != UpToDate {
		t.Errorf("expected UpToDate, got %s", status)
	}

	if resolutions != 2 {
		t.Errorf("expected 2 resolutions, got %d", resolutions)
	}
}

func TestInspectorReturnsUnrelatedForIndependentHistories(t *testing.T) {
	t.Parallel()

	repository := &stubRepository{
		resolveCommit: func(
			ctx context.Context,
			revision string,
		) (string, error) {
			return "resolved-" + revision, nil
		},
		mergeBase: func(
			ctx context.Context,
			left string,
			right string,
		) (string, bool, error) {
			if left != "resolved-extracted" {
				t.Fatalf("unexpected left commit: %s", left)
			}

			if right != "resolved-distribution" {
				t.Fatalf("unexpected right commit: %s", right)
			}

			return "", false, nil
		},
	}

	inspector := NewInspector(repository)

	status, err := inspector.Inspect(
		context.Background(),
		"extracted",
		"distribution",
	)
	if err != nil {
		t.Fatalf("unexpected inspection error: %v", err)
	}

	if status != Unrelated {
		t.Errorf("expected Unrelated, got %s", status)
	}
}

func TestInspectorPreservesMergeBaseError(t *testing.T) {
	t.Parallel()

	original := errors.New("unable to determine common ancestor")

	repository := &stubRepository{
		resolveCommit: func(
			ctx context.Context,
			revision string,
		) (string, error) {
			return "resolved-" + revision, nil
		},
		mergeBase: func(
			ctx context.Context,
			left string,
			right string,
		) (string, bool, error) {
			return "", false, original
		},
	}

	inspector := NewInspector(repository)

	status, err := inspector.Inspect(
		context.Background(),
		"extracted",
		"distribution",
	)

	if !errors.Is(err, original) {
		t.Fatalf("expected original error, got %v", err)
	}

	if status != Unknown {
		t.Errorf("expected Unknown, got %s", status)
	}
}

func TestInspectorReturnsUpToDateForIdenticalTrees(t *testing.T) {
	t.Parallel()

	var resolvedTrees []string

	repository := &stubRepository{
		resolveCommit: func(
			ctx context.Context,
			revision string,
		) (string, error) {
			return "resolved-" + revision, nil
		},
		mergeBase: func(
			ctx context.Context,
			left string,
			right string,
		) (string, bool, error) {
			return "common-ancestor", true, nil
		},
		resolveTree: func(
			ctx context.Context,
			revision string,
		) (string, error) {
			resolvedTrees = append(resolvedTrees, revision)

			return "identical-tree", nil
		},
	}

	inspector := NewInspector(repository)

	status, err := inspector.Inspect(
		context.Background(),
		"extracted",
		"distribution",
	)
	if err != nil {
		t.Fatalf("unexpected inspection error: %v", err)
	}

	if status != UpToDate {
		t.Errorf("expected UpToDate, got %s", status)
	}

	if len(resolvedTrees) != 2 ||
		resolvedTrees[0] != "resolved-extracted" ||
		resolvedTrees[1] != "resolved-distribution" {
		t.Errorf("unexpected tree resolution sequence: %v", resolvedTrees)
	}
}

func TestInspectorPreservesTreeResolutionErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		failingCommit string
		expectedCalls int
	}{
		{
			name:          "extracted tree",
			failingCommit: "resolved-extracted",
			expectedCalls: 1,
		},
		{
			name:          "distribution tree",
			failingCommit: "resolved-distribution",
			expectedCalls: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			original := errors.New("unable to resolve tree")

			var calls int

			repository := &stubRepository{
				resolveCommit: func(
					ctx context.Context,
					revision string,
				) (string, error) {
					return "resolved-" + revision, nil
				},
				mergeBase: func(
					ctx context.Context,
					left string,
					right string,
				) (string, bool, error) {
					return "common-ancestor", true, nil
				},
				resolveTree: func(
					ctx context.Context,
					revision string,
				) (string, error) {
					calls++

					if revision == tt.failingCommit {
						return "", original
					}

					return "valid-tree", nil
				},
			}

			inspector := NewInspector(repository)

			status, err := inspector.Inspect(
				context.Background(),
				"extracted",
				"distribution",
			)

			if !errors.Is(err, original) {
				t.Fatalf("expected original error, got %v", err)
			}

			if status != Unknown {
				t.Errorf("expected Unknown, got %s", status)
			}

			if calls != tt.expectedCalls {
				t.Errorf(
					"expected %d tree resolutions, got %d",
					tt.expectedCalls,
					calls,
				)
			}
		})
	}
}

func TestInspectorDeterminesSynchronizationDirection(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		base     string
		expected Status
	}{
		{
			name:     "update available",
			base:     "resolved-distribution",
			expected: UpdateAvailable,
		},
		{
			name:     "distribution ahead",
			base:     "resolved-extracted",
			expected: DistributionAhead,
		},
		{
			name:     "diverged histories",
			base:     "common-ancestor",
			expected: Diverged,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repository := &stubRepository{
				resolveCommit: func(
					ctx context.Context,
					revision string,
				) (string, error) {
					return "resolved-" + revision, nil
				},
				mergeBase: func(
					ctx context.Context,
					left string,
					right string,
				) (string, bool, error) {
					return tt.base, true, nil
				},
				resolveTree: func(
					ctx context.Context,
					revision string,
				) (string, error) {
					return "tree-" + revision, nil
				},
			}

			inspector := NewInspector(repository)

			status, err := inspector.Inspect(
				context.Background(),
				"extracted",
				"distribution",
			)
			if err != nil {
				t.Fatalf("unexpected inspection error: %v", err)
			}

			if status != tt.expected {
				t.Errorf("expected %s, got %s", tt.expected, status)
			}
		})
	}
}
