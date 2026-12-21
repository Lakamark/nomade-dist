package cli

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func TestPublishRequiresExplicitConsent(t *testing.T) {
	t.Parallel()

	for _, args := range [][]string{
		{"publish", "core"},
		{"publish", "core", "--yes", "--dry-run"},
		{"status", "core", "--yes"},
		{"publish", "--dry-run"},
		{"publish", "core", "--dry-run", "--dry-run"},
		{"publish", "--dry-run", "--force", "core"},
		{"prepare", "--dry-run", "core"},
		{"status", "core", "--dry-run"},
	} {
		code, out, _ := runCLI(t.TempDir(), args...)
		if code != 2 || out != "" {
			t.Fatalf("unexpected result for %q: %d %q", args, code, out)
		}
	}
	code, out, diag := runCLI(t.TempDir(), "publish", "--help")
	if code != 0 || !strings.Contains(out, "--dry-run") || diag != "" {
		t.Fatalf("unexpected help: %d %q %q", code, out, diag)
	}
}

func TestPublishDryRunChecksPreparationWithoutPushing(t *testing.T) {
	t.Parallel()

	f := newStatusFixture(t)
	f.commitPackage("First", "Initial commit")
	target := f.extractPackage()
	f.createDistribution(target)
	f.commitPackage("Second", "Update package")
	f.writeConfiguration()
	local := f.extractPackage()

	checkFailure := func(want string) {
		t.Helper()
		code, out, diag := runCLI(f.directory, "publish", "core", "--dry-run", "--json")
		if code != 1 || out != "" || !strings.Contains(diag, want) {
			t.Fatalf("expected %q: %d %q %q", want, code, out, diag)
		}
	}
	gitOutput := func(args ...string) string {
		t.Helper()
		value, err := f.repository.Run(context.Background(), args...)
		if err != nil {
			t.Fatal(err)
		}
		return value
	}

	checkFailure("read preparation")
	if code, _, diag := runCLI(f.directory, "prepare", "core"); code != 0 {
		t.Fatalf("prepare failed: %s", diag)
	}
	refs := gitOutput("for-each-ref", "refs/nomadrelay/")
	before := gitOutput("status", "--porcelain")
	code, out, diag := runCLI(f.directory, "publish", "--dry-run", "core", "--json")
	var result report
	if code != 0 || diag != "" || json.Unmarshal([]byte(out), &result) != nil ||
		!result.DryRun || result.Local != local || result.Target != target || result.Ref != preparedCore {
		t.Fatalf("unexpected dry run: %d %q %q", code, out, diag)
	}
	code, out, diag = runCLI(f.directory, "publish", "core", "--dry-run", "--plain")
	if code != 0 || !strings.Contains(out, "no push") || diag != "" {
		t.Fatalf("unexpected plain output: %d %q %q", code, out, diag)
	}
	if refs != gitOutput("for-each-ref", "refs/nomadrelay/") ||
		before != gitOutput("status", "--porcelain") ||
		target != gitOutput("--git-dir=../distribution.git", "rev-parse", "refs/heads/main") {
		t.Fatal("dry run changed refs, checkout or destination")
	}

	writeConfigurationFile(t, f.directory, `{"packages":{"core":{"prefix":"packages/core","remote":"../missing.git","branch":"main"}}}`)
	checkFailure("changed package configuration")
	f.writeConfiguration()
	f.commitDistribution("Remote", "Advance remote")
	checkFailure("remote branch changed")
	f.commitPackage("Third", "Advance source")
	checkFailure("prepared commit differs")
}

func TestPrepareRollsBackOnMetadataConflict(t *testing.T) {
	t.Parallel()

	f := newStatusFixture(t)
	f.commitPackage("First", "Initial")
	f.createDistribution(f.extractPackage())
	f.commitPackage("Second", "Update")
	f.writeConfiguration()

	ctx := context.Background()
	_, err := f.repository.Run(ctx, "update-ref", "refs/nomadrelay/preparation-meta/core", "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	code, out, diag := runCLI(f.directory, "prepare", "core")
	if code != 1 || out != "" || !strings.Contains(diag, "preparation-meta/core") {
		t.Fatalf("unexpected conflict: %d %q %q", code, out, diag)
	}
	refs, err := f.repository.Run(ctx, "for-each-ref", preparedCore)
	if err != nil || refs != "" {
		t.Fatalf("partial preparation: %q %v", refs, err)
	}
}

func TestPublishVerifiesLocalRemoteBeforeCleanup(t *testing.T) {
	t.Parallel()

	f := newStatusFixture(t)
	f.commitPackage("First", "Initial")
	first := f.extractPackage()
	f.createDistribution(first)
	f.commitPackage("Second", "Update")
	want := f.extractPackage()
	f.writeConfiguration()
	ctx := context.Background()
	runGit := func(args ...string) string {
		t.Helper()
		value, err := f.repository.Run(ctx, args...)
		if err != nil {
			t.Fatal(err)
		}
		return value
	}
	head := runGit("rev-parse", "HEAD")
	before := runGit("status", "--porcelain")
	if code, _, diag := runCLI(f.directory, "prepare", "core"); code != 0 {
		t.Fatal(diag)
	}
	if code, _, _ := runCLI(f.directory, "publish", "core"); code != 2 {
		t.Fatal("expected noninteractive refusal")
	}
	if runGit("--git-dir=../distribution.git", "rev-parse", "main") != first {
		t.Fatal("remote changed before consent")
	}

	code, out, diag := runCLI(f.directory, "publish", "--yes", "core", "--json")
	var result report
	if code != 0 || diag != "" || json.Unmarshal([]byte(out), &result) != nil ||
		!result.Pushed || result.Status != "published" || result.Local != want || result.Target != want {
		t.Fatalf("unexpected publication: %d %q %q", code, out, diag)
	}
	if runGit("--git-dir=../distribution.git", "rev-parse", "main") != want ||
		runGit("for-each-ref", "refs/nomadrelay/prepared/", "refs/nomadrelay/preparation-meta/", "refs/nomadrelay/fetch/") != "" ||
		runGit("rev-parse", "HEAD") != head || runGit("status", "--porcelain") != before {
		t.Fatal("unexpected checkout, remote tip or leftover references")
	}
}

func TestPublishRefusesChangedRemoteAndKeepsPreparation(t *testing.T) {
	t.Parallel()

	f := newStatusFixture(t)
	f.commitPackage("Initial", "Initial")
	f.createDistribution(f.extractPackage())
	f.commitPackage("Local", "Local update")
	f.writeConfiguration()
	if code, _, diag := runCLI(f.directory, "prepare", "core"); code != 0 {
		t.Fatal(diag)
	}
	f.commitDistribution("Remote", "Independent update")
	code, out, diag := runCLI(f.directory, "publish", "core", "--yes")
	if code != 1 || out != "" || !strings.Contains(diag, "remote branch changed") {
		t.Fatalf("unexpected result: %d %q %q", code, out, diag)
	}
	if _, err := f.repository.ResolveCommit(context.Background(), preparedCore); err != nil {
		t.Fatal(err)
	}
}

func TestReadConsentRequiresExplicitYes(t *testing.T) {
	t.Parallel()

	for _, response := range []string{"", "\n", "yes", "no\n", "y\n", "YES\n", "yes please\n"} {
		if readConsent(context.Background(), strings.NewReader(response)) == nil {
			t.Fatalf("unexpected consent for %q", response)
		}
	}
	if err := readConsent(context.Background(), strings.NewReader("yes\r\n")); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if readConsent(ctx, strings.NewReader("yes\n")) == nil {
		t.Fatal("accepted consent after cancellation")
	}
}

// TestPublishRejectsSourceChangedAfterInspection verifies that
// a modified source cannot replace an approved preparation.
func TestPublishRejectsSourceChangedAfterInspection(t *testing.T) {
	f := newPublicationFixture(t)

	f.commitPackage("Version 3", "Modify core before publication")

	if current := f.extractPackage(); current == f.prepared {
		t.Fatal("expected the package source to change")
	}

	code := f.cmd.publishPackage(context.Background())

	if code != exitFailure {
		t.Fatalf("expected publication failure, got %d", code)
	}

	if f.stdout.Len() != 0 {
		t.Error("unexpected publication output")
	}

	const want = "publish: source changed during inspection\n"

	if f.stderr.String() != want {
		t.Errorf(
			"expected %q, got %q",
			want,
			f.stderr.String(),
		)
	}

	if f.cmd.result.Pushed {
		t.Error("publication incorrectly marked as successful")
	}

	f.assertPreparationPreserved()
	f.assertRemoteUnchanged()
}

// TestPublishRejectsConfigurationChangesAfterInspection verifies
// that publication cannot proceed when the approved package
// configuration changes after inspection.
//
// Each scenario modifies exactly one configuration field.
func TestPublishRejectsConfigurationChangesAfterInspection(t *testing.T) {
	tests := []struct {
		name  string
		field string
		value string
	}{
		{
			name:  "remote destination changed",
			field: "remote",
			value: "../other-distribution.git",
		},
		{
			name:  "distribution branch changed",
			field: "branch",
			value: "release",
		},
		{
			name:  "package prefix changed",
			field: "prefix",
			value: "packages/logger",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newPublicationFixture(t)

			// Rebuild the approved package configuration.
			pkg := map[string]string{
				"prefix": f.cmd.snapshot.Prefix,
				"remote": f.cmd.snapshot.Remote,
				"branch": f.cmd.snapshot.Branch,
			}

			if pkg[tt.field] == tt.value {
				t.Fatal("expected a different configuration value")
			}

			// Modify only the field under test.
			pkg[tt.field] = tt.value

			configuration := map[string]any{
				"packages": map[string]any{
					"core": pkg,
				},
			}

			content, err := json.Marshal(configuration)
			if err != nil {
				t.Fatalf("encode test configuration: %v", err)
			}

			writeConfigurationFile(
				t,
				f.directory,
				string(content),
			)

			// Publication must reject the changed configuration.
			code := f.cmd.publishPackage(context.Background())

			if code != exitFailure {
				t.Fatalf(
					"expected publication failure, got %d",
					code,
				)
			}

			if f.stdout.Len() != 0 {
				t.Error("unexpected publication output")
			}

			const want = "publish: configuration changed during inspection\n"

			if f.stderr.String() != want {
				t.Errorf(
					"expected %q, got %q",
					want,
					f.stderr.String(),
				)
			}

			if f.cmd.result.Pushed {
				t.Error("publication incorrectly marked as successful")
			}

			// Preserve local recovery data and remote integrity.
			f.assertPreparationPreserved()
			f.assertRemoteUnchanged()
		})
	}
}
