package git

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestPreparedTargetReturnsOriginalTarget(t *testing.T) {
	for _, format := range []string{"sha1", "sha256"} {
		t.Run(format, func(t *testing.T) {
			isolateGitConfig(t)
			t.Setenv("GIT_DEFAULT_HASH", format)

			repository := newTestRepository(t)
			ctx := context.Background()

			actualFormat, err := repository.Run(
				ctx,
				"rev-parse",
				"--show-object-format",
			)
			if err != nil {
				t.Fatal(err)
			}

			if actualFormat != format {
				t.Fatalf(
					"expected object format %s, got %s",
					format,
					actualFormat,
				)
			}

			stageTestFile(t, repository, "logger.txt", "Version 1")
			createTestCommit(t, repository, "Initial version")

			target, err := repository.ResolveCommit(ctx, "HEAD")
			if err != nil {
				t.Fatal(err)
			}

			stageTestFile(t, repository, "logger.txt", "Version 2")
			createTestCommit(t, repository, "Update logger")

			commit, err := repository.ResolveCommit(ctx, "HEAD")
			if err != nil {
				t.Fatal(err)
			}

			preparation := Preparation{
				Name:   "logger",
				Prefix: "packages/logger",
				Remote: "../distribution.git",
				Branch: "main",
				Commit: commit,
			}

			_, err = repository.CreatePreparedRef(ctx, preparation, target)
			if err != nil {
				t.Fatalf("create preparation: %v", err)
			}

			actual, err := repository.PreparedTarget(ctx, preparation)
			if err != nil {
				t.Fatalf("read preparation: %v", err)
			}

			if actual != target {
				t.Fatalf("expected target %s, got %s", target, actual)
			}
		})
	}
}

func TestPreparedTargetRejectsInvalidTargetID(t *testing.T) {
	isolateGitConfig(t)

	repository := newTestRepository(t)
	ctx := context.Background()

	stageTestFile(t, repository, "logger.txt", "Version 1")
	createTestCommit(t, repository, "Initial version")

	commit, err := repository.ResolveCommit(ctx, "HEAD")
	if err != nil {
		t.Fatal(err)
	}

	preparation := Preparation{
		Name:   "logger",
		Prefix: "packages/logger",
		Remote: "../distribution.git",
		Branch: "main",
		Commit: commit,
	}

	_, err = repository.CreatePreparedRef(ctx, preparation, commit)
	if err != nil {
		t.Fatalf("create preparation: %v", err)
	}

	data := "v1 " + preparation.fingerprint() + " invalid-target"

	blob, err := repository.runWithInput(
		ctx,
		nil,
		data,
		"hash-object",
		"-w",
		"--stdin",
	)
	if err != nil {
		t.Fatalf("write test metadata: %v", err)
	}

	_, err = repository.Run(
		ctx,
		"update-ref",
		PreparationMetadataNamespace+preparation.Name,
		blob,
	)
	if err != nil {
		t.Fatalf("replace test metadata: %v", err)
	}

	target, err := repository.PreparedTarget(ctx, preparation)

	if err == nil {
		t.Fatalf("expected invalid target rejection, got %q", target)
	}

	refs := []struct {
		name string
		want string
	}{
		{
			name: PreparedNamespace + preparation.Name,
			want: commit,
		},
		{
			name: PreparationMetadataNamespace + preparation.Name,
			want: blob,
		},
	}

	assertReferencesUnchanged := func() {
		t.Helper()

		for _, ref := range refs {
			actual, err := repository.Run(
				ctx,
				"show-ref",
				"--verify",
				"--hash",
				ref.name,
			)
			if err != nil {
				t.Fatalf("read reference %s: %v", ref.name, err)
			}

			if actual != ref.want {
				t.Fatalf(
					"reference %s changed: expected %s, got %s",
					ref.name,
					ref.want,
					actual,
				)
			}
		}
	}

	assertReferencesUnchanged()

	discarded, err := repository.DiscardPreparation(
		ctx,
		preparation.Name,
	)

	if err == nil {
		t.Fatalf(
			"expected invalid metadata rejection, discarded %q",
			discarded,
		)
	}

	if discarded != "" {
		t.Fatalf("unexpected discarded commit: %q", discarded)
	}

	assertReferencesUnchanged()
}

func TestPreparedMetadataFormat(t *testing.T) {
	t.Parallel()

	fingerprint := strings.Repeat("a", 64)
	sha1 := strings.Repeat("b", 40)
	sha256 := strings.Repeat("c", 64)

	tests := []struct {
		name  string
		data  string
		valid bool
	}{
		{
			name:  "valid SHA-1 target",
			data:  "v1 " + fingerprint + " " + sha1,
			valid: true,
		},
		{
			name:  "valid SHA-256 target",
			data:  "v1 " + fingerprint + " " + sha256,
			valid: true,
		},
		{
			name: "empty metadata",
			data: "",
		},
		{
			name: "unsupported version",
			data: "v2 " + fingerprint + " " + sha1,
		},
		{
			name: "missing target",
			data: "v1 " + fingerprint,
		},
		{
			name: "short fingerprint",
			data: "v1 abc " + sha1,
		},
		{
			name: "invalid fingerprint characters",
			data: "v1 " + strings.Repeat("z", 64) + " " + sha1,
		},
		{
			name: "abbreviated target",
			data: "v1 " + fingerprint + " abc1234",
		},
		{
			name: "invalid target characters",
			data: "v1 " + fingerprint + " " + strings.Repeat("z", 40),
		},
		{
			name: "invalid target length",
			data: "v1 " + fingerprint + " " + strings.Repeat("b", 41),
		},
		{
			name: "extra field",
			data: "v1 " + fingerprint + " " + sha1 + " extra",
		},
		{
			name: "multiple separators",
			data: "v1  " + fingerprint + " " + sha1,
		},
		{
			name: "embedded newline",
			data: "v1 " + fingerprint + "\n" + sha1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual := preparedMetadata.MatchString(tt.data)

			if actual != tt.valid {
				t.Fatalf("expected valid=%t, got %t", tt.valid, actual)
			}
		})
	}
}

// TestCreatePreparedRefClassifiesExistingPreparation verifies that
// only an identical, valid preparation produces ErrAlreadyPrepared.
func TestCreatePreparedRefClassifiesExistingPreparation(t *testing.T) {
	tests := []struct {
		name        string
		change      string
		wantAlready bool
	}{
		{
			name:        "identical preparation",
			wantAlready: true,
		},
		{
			name:   "different commit",
			change: "commit",
		},
		{
			name:   "different destination target",
			change: "target",
		},
		{
			name:   "different configuration",
			change: "branch",
		},
		{
			name:   "missing metadata",
			change: "missing-metadata",
		},
		{
			name:   "invalid metadata",
			change: "invalid-metadata",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repository, preparation := newSymbolicPreparationFixture(t)
			ctx := context.Background()

			target := preparation.Commit
			metadataRef := PreparationMetadataNamespace + preparation.Name

			switch tt.change {
			case "":
				// Keep the original preparation unchanged.

			case "commit", "target":
				stageTestFile(t, repository, "logger.txt", "Version 2")
				createTestCommit(t, repository, "Update logger")

				head, err := repository.Head(ctx)
				if err != nil {
					t.Fatalf("resolve updated HEAD: %v", err)
				}

				if tt.change == "commit" {
					preparation.Commit = head
				} else {
					target = head
				}

			case "branch":
				preparation.Branch = "alternate"

			case "missing-metadata":
				_, err := repository.Run(
					ctx,
					"update-ref",
					"--no-deref",
					"-d",
					metadataRef,
				)
				if err != nil {
					t.Fatalf("remove metadata reference: %v", err)
				}

			case "invalid-metadata":
				blob, err := repository.runWithInput(
					ctx,
					nil,
					"invalid metadata",
					"hash-object",
					"-w",
					"--stdin",
				)
				if err != nil {
					t.Fatalf("create invalid metadata blob: %v", err)
				}

				_, err = repository.Run(
					ctx,
					"update-ref",
					"--no-deref",
					metadataRef,
					blob,
				)
				if err != nil {
					t.Fatalf("replace metadata reference: %v", err)
				}

			default:
				t.Fatalf("unknown test change %q", tt.change)
			}

			before := snapshotReferences(t, repository)

			ref, err := repository.CreatePreparedRef(
				ctx,
				preparation,
				target,
			)

			if err == nil {
				t.Fatal("expected preparation creation to fail")
			}

			if ref != "" {
				t.Errorf("unexpected reference returned: %q", ref)
			}

			already := errors.Is(err, ErrAlreadyPrepared)

			if already != tt.wantAlready {
				t.Errorf(
					"expected ErrAlreadyPrepared=%t, got %t: %v",
					tt.wantAlready,
					already,
					err,
				)
			}

			assertReferencesUnchanged(t, repository, before)
		})
	}
}
