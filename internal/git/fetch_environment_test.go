package git

import (
	"context"
	"errors"
	"os/exec"
	"slices"
	"testing"
)

func TestRepositoryBuildFetchEnvironmentRespectsTransportRestrictions(
	t *testing.T,
) {
	isolateGitConfig(t)

	t.Setenv("GIT_ALLOW_PROTOCOL", "https:ssh")
	t.Setenv("GIT_PROTOCOL_FROM_USER", "1")

	ctx := context.Background()
	repository := newTestRepository(t)

	_, err := repository.Run(
		ctx,
		"config",
		"--local",
		"protocol.ssh.allow",
		"never",
	)
	if err != nil {
		t.Fatalf("unable to configure SSH policy: %v", err)
	}

	environment, err := repository.buildFetchEnvironment(ctx)
	if err != nil {
		t.Fatalf("unable to build fetch environment: %v", err)
	}

	expected := "GIT_ALLOW_PROTOCOL=https"

	if !slices.Contains(environment, expected) {
		t.Fatalf(
			"expected environment to contain %q, got %v",
			expected,
			environment,
		)
	}
}

func TestRepositoryBuildFetchEnvironmentPreservesEmptyProtocolList(
	t *testing.T,
) {
	isolateGitConfig(t)

	t.Setenv("GIT_ALLOW_PROTOCOL", "")
	t.Setenv("GIT_PROTOCOL_FROM_USER", "1")

	ctx := context.Background()
	repository := newTestRepository(t)

	_, err := repository.Run(
		ctx,
		"config",
		"--local",
		"protocol.allow",
		"always",
	)
	if err != nil {
		t.Fatalf("unable to configure transport policy: %v", err)
	}

	environment, err := repository.buildFetchEnvironment(ctx)
	if err != nil {
		t.Fatalf("unable to build fetch environment: %v", err)
	}

	expected := "GIT_ALLOW_PROTOCOL="

	if !slices.Contains(environment, expected) {
		t.Fatalf(
			"expected environment to contain %q, got %v",
			expected,
			environment,
		)
	}
}

func TestRepositoryBuildFetchEnvironmentPreservesConfigurationErrors(
	t *testing.T,
) {
	isolateGitConfig(t)

	ctx := context.Background()
	repository := newTestRepository(t)

	corruptGitConfig(t, repository)

	environment, err := repository.buildFetchEnvironment(ctx)

	if err == nil {
		t.Fatal("expected Git configuration error")
	}

	if environment != nil {
		t.Fatalf("expected nil environment, got %v", environment)
	}

	var commandError *CommandError

	if !errors.As(err, &commandError) {
		t.Fatalf("expected *CommandError, got %T: %v", err, err)
	}

	if commandError.Command != "config" {
		t.Fatalf("expected config command, got %q", commandError.Command)
	}

	var exitError *exec.ExitError

	if !errors.As(err, &exitError) {
		t.Fatalf("expected *exec.ExitError, got %v", err)
	}
}

func TestRepositoryBuildFetchEnvironmentUsesCLocale(
	t *testing.T,
) {
	isolateGitConfig(t)

	ctx := context.Background()
	repository := newTestRepository(t)

	environment, err := repository.buildFetchEnvironment(ctx)
	if err != nil {
		t.Fatalf("unable to build fetch environment: %v", err)
	}

	expected := "LC_ALL=C"

	if !slices.Contains(environment, expected) {
		t.Fatalf(
			"expected environment to contain %q, got %v",
			expected,
			environment,
		)
	}
}
