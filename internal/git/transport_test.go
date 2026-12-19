package git

import (
	"context"
	"errors"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestAllowedProtocolsReturnsDefaultProtocols(t *testing.T) {
	t.Parallel()

	config := map[string]string{}
	environment := map[string]string{}

	actual := allowedProtocols(config, environment)

	expected := "https:ssh:file"

	if actual != expected {
		t.Fatalf("expected protocols %q, got %q", expected, actual)
	}
}

func TestAllowedProtocolsRespectsInheritedRestrictions(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		inherited string
		expected  string
	}{
		{"HTTPS only", "https", "https"},
		{"SSH only", "ssh", "ssh"},
		{"file only", "file", "file"},
		{"HTTPS and SSH", "https:ssh", "https:ssh"},
		{"reversed order", "ssh:https", "https:ssh"},
		{"unsupported protocol", "http", ""},
		{"mixed protocols", "https:http:ftp", "https"},
		{"empty restriction", "", ""},
		{"duplicate protocols", "https:https", "https"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			config := map[string]string{}

			environment := map[string]string{
				"GIT_ALLOW_PROTOCOL": tt.inherited,
			}

			actual := allowedProtocols(config, environment)

			if actual != tt.expected {
				t.Fatalf(
					"expected protocols %q, got %q",
					tt.expected,
					actual,
				)
			}
		})
	}
}

func TestAllowedProtocolsRespectsProtocolFromUser(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		value    string
		expected string
	}{
		{"enabled", "1", "https:ssh:file"},
		{"disabled", "0", "https:ssh"},
		{"empty value", "", "https:ssh"},
		{"unknown value", "invalid", "https:ssh"},
		{"boolean string", "true", "https:ssh"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			config := map[string]string{}

			environment := map[string]string{
				"GIT_PROTOCOL_FROM_USER": tt.value,
			}

			actual := allowedProtocols(config, environment)

			if actual != tt.expected {
				t.Fatalf(
					"expected protocols %q, got %q",
					tt.expected,
					actual,
				)
			}
		})
	}
}

func TestAllowedProtocolsRespectsDefaultGitPolicy(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		policy   string
		fromUser string
		expected string
	}{
		{"always", "always", "1", "https:ssh:file"},
		{"always without user", "always", "0", "https:ssh:file"},
		{"never", "never", "1", ""},
		{"never without user", "never", "0", ""},
		{"user enabled", "user", "1", "https:ssh:file"},
		{"user disabled", "user", "0", ""},
		{"uppercase never", "NEVER", "1", ""},
		{"mixed case always", "Always", "0", "https:ssh:file"},
		{"unknown policy", "invalid", "1", ""},
		{"empty policy", "", "1", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			config := map[string]string{
				"protocol.allow": tt.policy,
			}

			environment := map[string]string{
				"GIT_PROTOCOL_FROM_USER": tt.fromUser,
			}

			actual := allowedProtocols(config, environment)

			if actual != tt.expected {
				t.Fatalf(
					"expected protocols %q, got %q",
					tt.expected,
					actual,
				)
			}
		})
	}
}

func TestAllowedProtocolsRespectsSpecificGitPolicies(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		config   map[string]string
		fromUser string
		expected string
	}{
		{
			name: "disable file",
			config: map[string]string{
				"protocol.file.allow": "never",
			},
			fromUser: "1",
			expected: "https:ssh",
		},
		{
			name: "disable SSH",
			config: map[string]string{
				"protocol.ssh.allow": "never",
			},
			fromUser: "1",
			expected: "https:file",
		},
		{
			name: "disable HTTPS",
			config: map[string]string{
				"protocol.https.allow": "never",
			},
			fromUser: "1",
			expected: "ssh:file",
		},
		{
			name: "allow file despite default denial",
			config: map[string]string{
				"protocol.allow":      "never",
				"protocol.file.allow": "always",
			},
			fromUser: "0",
			expected: "file",
		},
		{
			name: "deny file despite default permission",
			config: map[string]string{
				"protocol.allow":      "always",
				"protocol.file.allow": "never",
			},
			fromUser: "1",
			expected: "https:ssh",
		},
		{
			name: "require user for SSH",
			config: map[string]string{
				"protocol.ssh.allow": "user",
			},
			fromUser: "0",
			expected: "https",
		},
		{
			name: "unknown file policy",
			config: map[string]string{
				"protocol.file.allow": "invalid",
			},
			fromUser: "1",
			expected: "https:ssh",
		},
		{
			name: "empty HTTPS policy",
			config: map[string]string{
				"protocol.https.allow": "",
			},
			fromUser: "1",
			expected: "ssh:file",
		},
		{
			name: "uppercase specific policy",
			config: map[string]string{
				"protocol.ssh.allow": "NEVER",
			},
			fromUser: "1",
			expected: "https:file",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			environment := map[string]string{
				"GIT_PROTOCOL_FROM_USER": tt.fromUser,
			}

			actual := allowedProtocols(tt.config, environment)

			if actual != tt.expected {
				t.Fatalf(
					"expected protocols %q, got %q",
					tt.expected,
					actual,
				)
			}
		})
	}
}

func TestAllowedProtocolsPreservesCombinedRestrictions(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		config      map[string]string
		environment map[string]string
		expected    string
	}{
		{
			name: "global permission cannot override inherited restriction",
			config: map[string]string{
				"protocol.allow": "always",
			},
			environment: map[string]string{
				"GIT_ALLOW_PROTOCOL": "https",
			},
			expected: "https",
		},
		{
			name: "specific permission cannot restore excluded file",
			config: map[string]string{
				"protocol.file.allow": "always",
			},
			environment: map[string]string{
				"GIT_ALLOW_PROTOCOL": "https:ssh",
			},
			expected: "https:ssh",
		},
		{
			name: "empty inherited permissions deny all protocols",
			config: map[string]string{
				"protocol.allow": "always",
			},
			environment: map[string]string{
				"GIT_ALLOW_PROTOCOL": "",
			},
			expected: "",
		},
		{
			name: "specific denial restricts inherited permissions",
			config: map[string]string{
				"protocol.ssh.allow": "never",
			},
			environment: map[string]string{
				"GIT_ALLOW_PROTOCOL": "https:ssh",
			},
			expected: "https",
		},
		{
			name: "unsupported protocol cannot be enabled",
			config: map[string]string{
				"protocol.http.allow": "always",
			},
			environment: map[string]string{
				"GIT_ALLOW_PROTOCOL": "http:https",
			},
			expected: "https",
		},
		{
			name: "user restriction applies to inherited file permission",
			config: map[string]string{
				"protocol.file.allow": "user",
			},
			environment: map[string]string{
				"GIT_ALLOW_PROTOCOL":     "file",
				"GIT_PROTOCOL_FROM_USER": "0",
			},
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			actual := allowedProtocols(tt.config, tt.environment)

			if actual != tt.expected {
				t.Fatalf(
					"expected protocols %q, got %q",
					tt.expected,
					actual,
				)
			}
		})
	}
}

func TestRepositoryReadTransportConfigReturnsLocalPolicy(t *testing.T) {
	isolateGitConfig(t)

	ctx := context.Background()
	repository := newTestRepository(t)

	_, err := repository.Run(
		ctx,
		"config",
		"--local",
		"protocol.file.allow",
		"never",
	)
	if err != nil {
		t.Fatalf("unable to configure file transport: %v", err)
	}

	config, err := repository.readTransportConfig(ctx)
	if err != nil {
		t.Fatalf("unable to read transport configuration: %v", err)
	}

	actual, exists := config["protocol.file.allow"]
	if !exists {
		t.Fatal("expected file transport policy")
	}

	if actual != "never" {
		t.Fatalf("expected file policy %q, got %q", "never", actual)
	}
}

func TestRepositoryReadTransportConfigReturnsEmptyConfiguration(t *testing.T) {
	isolateGitConfig(t)

	repository := newTestRepository(t)

	config, err := repository.readTransportConfig(
		context.Background(),
	)
	if err != nil {
		t.Fatalf("unexpected configuration error: %v", err)
	}

	if config == nil {
		t.Fatal("expected a non-nil configuration map")
	}

	if len(config) != 0 {
		t.Fatalf("expected empty configuration, got %v", config)
	}
}

func TestRepositoryReadTransportConfigFiltersUnrelatedKeys(t *testing.T) {
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_COUNT", "0")
	t.Setenv("GIT_CONFIG_PARAMETERS", "")

	ctx := context.Background()
	repository := newTestRepository(t)

	settings := map[string]string{
		"protocol.allow":       "never",
		"protocol.https.allow": "always",
		"protocol.ssh.allow":   "user",
		"protocol.file.allow":  "never",
		"protocol.http.allow":  "always",
		"protocol.git.allow":   "always",
		"protocol.version":     "2",
		"user.name":            "NomadRelay Tests",
	}

	for key, value := range settings {
		_, err := repository.Run(
			ctx,
			"config",
			"--local",
			key,
			value,
		)
		if err != nil {
			t.Fatalf("unable to configure %q: %v", key, err)
		}
	}

	actual, err := repository.readTransportConfig(ctx)
	if err != nil {
		t.Fatalf("unable to read transport configuration: %v", err)
	}

	expected := map[string]string{
		"protocol.allow":       "never",
		"protocol.https.allow": "always",
		"protocol.ssh.allow":   "user",
		"protocol.file.allow":  "never",
	}

	if !maps.Equal(actual, expected) {
		t.Fatalf("expected configuration %v, got %v", expected, actual)
	}
}

func TestRepositoryReadTransportConfigUsesLastConfiguredValue(t *testing.T) {
	isolateGitConfig(t)

	ctx := context.Background()
	repository := newTestRepository(t)

	values := []string{
		"always",
		"user",
		"never",
	}

	for _, value := range values {
		_, err := repository.Run(
			ctx,
			"config",
			"--local",
			"--add",
			"protocol.file.allow",
			value,
		)
		if err != nil {
			t.Fatalf("unable to configure file policy %q: %v", value, err)
		}
	}

	config, err := repository.readTransportConfig(ctx)
	if err != nil {
		t.Fatalf("unable to read transport configuration: %v", err)
	}

	actual, exists := config["protocol.file.allow"]
	if !exists {
		t.Fatal("expected file transport policy")
	}

	if actual != "never" {
		t.Fatalf("expected last policy %q, got %q", "never", actual)
	}
}

func TestRepositoryReadTransportConfigPreservesEmptyValues(t *testing.T) {
	isolateGitConfig(t)

	ctx := context.Background()
	repository := newTestRepository(t)

	_, err := repository.Run(
		ctx,
		"config",
		"--local",
		"protocol.file.allow",
		"",
	)
	if err != nil {
		t.Fatalf("unable to configure empty file policy: %v", err)
	}

	config, err := repository.readTransportConfig(ctx)
	if err != nil {
		t.Fatalf("unable to read transport configuration: %v", err)
	}

	actual, exists := config["protocol.file.allow"]
	if !exists {
		t.Fatal("expected explicitly empty file transport policy")
	}

	if actual != "" {
		t.Fatalf("expected empty file policy, got %q", actual)
	}
}

func TestRepositoryReadTransportConfigPreservesGitErrors(t *testing.T) {
	isolateGitConfig(t)

	ctx := context.Background()
	repository := newTestRepository(t)

	path := filepath.Join(repository.directory, ".git", "config")

	err := os.WriteFile(
		path,
		[]byte("[invalid configuration\n"),
		0644,
	)
	if err != nil {
		t.Fatalf("unable to write invalid Git configuration: %v", err)
	}

	config, err := repository.readTransportConfig(ctx)

	if err == nil {
		t.Fatal("expected Git configuration error")
	}

	if config != nil {
		t.Fatalf("expected nil configuration, got %v", config)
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

	if len(exitError.Stderr) == 0 {
		t.Fatal("expected Git configuration diagnostics")
	}
}

func TestRepositoryReadTransportConfigPreservesContextCancellation(t *testing.T) {
	isolateGitConfig(t)

	repository := newTestRepository(t)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	config, err := repository.readTransportConfig(ctx)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context cancellation, got %v", err)
	}

	if config != nil {
		t.Fatalf("expected nil configuration, got %v", config)
	}

	var commandError *CommandError

	if !errors.As(err, &commandError) {
		t.Fatalf("expected *CommandError, got %T: %v", err, err)
	}

	if commandError.Command != "config" {
		t.Fatalf("expected config command, got %q", commandError.Command)
	}
}
