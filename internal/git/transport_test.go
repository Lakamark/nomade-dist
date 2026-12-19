package git

import "testing"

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
