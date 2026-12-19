package git

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"
	"testing"
)

func TestRepositoryRunWithEnvironmentPassesVariablesToChild(t *testing.T) {
	isolateGitConfig(t)

	ctx := context.Background()
	repository := newTestRepository(t)

	environment := []string{
		"GIT_CONFIG_COUNT=1",
		"GIT_CONFIG_KEY_0=nomadrelay.environment",
		"GIT_CONFIG_VALUE_0=child-process",
	}

	actual, err := repository.runWithEnvironment(
		ctx,
		environment,
		"config",
		"--get",
		"nomadrelay.environment",
	)
	if err != nil {
		t.Fatalf("unable to read child configuration: %v", err)
	}

	if actual != "child-process" {
		t.Fatalf("expected child-process, got %q", actual)
	}
}

func TestRepositoryRunWithEnvironmentPreservesParentEnvironment(t *testing.T) {
	isolateGitConfig(t)

	t.Setenv("GIT_CONFIG_COUNT", "1")
	t.Setenv("GIT_CONFIG_KEY_0", "nomadrelay.environment")
	t.Setenv("GIT_CONFIG_VALUE_0", "parent-process")

	ctx := context.Background()
	repository := newTestRepository(t)

	environment := []string{
		"GIT_CONFIG_VALUE_0=child-process",
	}

	child, err := repository.runWithEnvironment(
		ctx,
		environment,
		"config",
		"--get",
		"nomadrelay.environment",
	)
	if err != nil {
		t.Fatalf("unable to read child configuration: %v", err)
	}

	if child != "child-process" {
		t.Fatalf("expected child-process, got %q", child)
	}

	parent := os.Getenv("GIT_CONFIG_VALUE_0")

	if parent != "parent-process" {
		t.Fatalf("parent environment was modified: %q", parent)
	}

	actual, err := repository.Run(
		ctx,
		"config",
		"--get",
		"nomadrelay.environment",
	)
	if err != nil {
		t.Fatalf("unable to read inherited configuration: %v", err)
	}

	if actual != "parent-process" {
		t.Fatalf("expected parent-process, got %q", actual)
	}
}

func TestRepositoryRunWithEnvironmentPreservesParentAfterFailure(t *testing.T) {
	isolateGitConfig(t)

	t.Setenv("GIT_CONFIG_COUNT", "1")
	t.Setenv("GIT_CONFIG_KEY_0", "nomadrelay.environment")
	t.Setenv("GIT_CONFIG_VALUE_0", "parent-process")

	ctx := context.Background()
	repository := newTestRepository(t)

	environment := []string{
		"GIT_CONFIG_COUNT=invalid",
	}

	_, err := repository.runWithEnvironment(
		ctx,
		environment,
		"config",
		"--get",
		"nomadrelay.environment",
	)

	if err == nil {
		t.Fatal("expected invalid Git configuration to fail")
	}

	var commandError *CommandError

	if !errors.As(err, &commandError) {
		t.Fatalf("expected *CommandError, got %T: %v", err, err)
	}

	parent := os.Getenv("GIT_CONFIG_COUNT")

	if parent != "1" {
		t.Fatalf("parent environment was modified: %q", parent)
	}

	actual, err := repository.Run(
		ctx,
		"config",
		"--get",
		"nomadrelay.environment",
	)
	if err != nil {
		t.Fatalf("unable to read inherited configuration: %v", err)
	}

	if actual != "parent-process" {
		t.Fatalf("expected parent-process, got %q", actual)
	}
}

func TestRepositoryRunWithEnvironmentIsolatesConcurrentExecutions(t *testing.T) {
	isolateGitConfig(t)

	ctx := context.Background()
	repository := newTestRepository(t)

	const workers = 8

	var wg sync.WaitGroup

	start := make(chan struct{})

	for i := 0; i < workers; i++ {
		wg.Go(func() {
			expected := fmt.Sprintf("worker-%d", i)

			environment := []string{
				"GIT_CONFIG_COUNT=1",
				"GIT_CONFIG_KEY_0=nomadrelay.environment",
				"GIT_CONFIG_VALUE_0=" + expected,
			}

			<-start

			actual, err := repository.runWithEnvironment(
				ctx,
				environment,
				"config",
				"--get",
				"nomadrelay.environment",
			)
			if err != nil {
				t.Errorf("worker %d failed: %v", i, err)
				return
			}

			if actual != expected {
				t.Errorf(
					"worker %d expected %q, got %q",
					i,
					expected,
					actual,
				)
			}
		})
	}

	close(start)
	wg.Wait()
}
