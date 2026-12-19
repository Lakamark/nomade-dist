package git

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strings"
)

const (
	gitAllowProtocolEnv    = "GIT_ALLOW_PROTOCOL"
	gitProtocolFromUserEnv = "GIT_PROTOCOL_FROM_USER"
	lcAllEnv               = "LC_ALL"
)

// remoteSchemePattern matches explicit URL schemes.
var remoteSchemePattern = regexp.MustCompile(
	`^([A-Za-z][A-Za-z0-9+.-]*)://`,
)

// transportProtocol defines a supported Git transport
// and its default permission policy.
type transportProtocol struct {
	name          string
	defaultPolicy string
}

// supportedProtocols defines supported transports
// in deterministic order.
var supportedProtocols = []transportProtocol{
	{name: "https", defaultPolicy: "always"},
	{name: "ssh", defaultPolicy: "always"},
	{name: "file", defaultPolicy: "user"},
}

// resolvePolicy returns the effective Git configuration policy
// for this transport, falling back to its default policy.
func (p transportProtocol) resolvePolicy(
	config map[string]string,
) string {
	key := "protocol." + p.name + ".allow"

	if policy, exists := config[key]; exists {
		return strings.ToLower(policy)
	}

	if policy, exists := config["protocol.allow"]; exists {
		return strings.ToLower(policy)
	}

	return p.defaultPolicy
}

// supportsRemoteScheme reports whether a remote URL scheme
// is supported by the distribution transport policy.
func supportsRemoteScheme(scheme string) bool {
	scheme = strings.ToLower(scheme)

	for _, protocol := range supportedProtocols {
		if protocol.name == scheme {
			return true
		}
	}

	return false
}

// allowedProtocols returns the intersection of supported transports,
// inherited permissions and Git configuration policies.
func allowedProtocols(
	config map[string]string,
	environment map[string]string,
) string {
	var inherited []string

	if value, exists := environment[gitAllowProtocolEnv]; exists {
		inherited = strings.Split(value, ":")
	}

	value, exists := environment[gitProtocolFromUserEnv]
	fromUser := !exists || value == "1"

	allowed := make([]string, 0, len(supportedProtocols))

	for _, protocol := range supportedProtocols {
		if inherited != nil &&
			!slices.Contains(inherited, protocol.name) {
			continue
		}

		policy := protocol.resolvePolicy(config)

		if policy == "always" || (policy == "user" && fromUser) {
			allowed = append(allowed, protocol.name)
		}
	}

	return strings.Join(allowed, ":")
}

// readTransportConfig reads the effective Git transport policies.
func (r *Repository) readTransportConfig(
	ctx context.Context,
) (map[string]string, error) {
	output, err := r.Run(
		ctx,
		"config",
		"--null",
		"--get-regexp",
		`^protocol(\.(file|https|ssh))?\.allow$`,
	)
	if err != nil {
		var exitError *exec.ExitError

		// Git returns exit code 1 when no configuration matches.
		if ctx.Err() == nil &&
			errors.As(err, &exitError) &&
			exitError.ExitCode() == 1 &&
			len(exitError.Stderr) == 0 {
			return make(map[string]string), nil
		}

		return nil, err
	}

	config := make(map[string]string)

	for entry := range strings.SplitSeq(output, "\x00") {
		if entry == "" {
			continue
		}

		key, value, _ := strings.Cut(entry, "\n")
		config[key] = value
	}

	return config, nil
}

// buildFetchEnvironment builds isolated environment overrides
// for Git fetch operations.
func (r *Repository) buildFetchEnvironment(
	ctx context.Context,
) ([]string, error) {
	config, err := r.readTransportConfig(ctx)
	if err != nil {
		return nil, err
	}

	environment := make(map[string]string, 2)

	if value, exists := os.LookupEnv(gitAllowProtocolEnv); exists {
		environment[gitAllowProtocolEnv] = value
	}

	if value, exists := os.LookupEnv(gitProtocolFromUserEnv); exists {
		environment[gitProtocolFromUserEnv] = value
	}

	protocols := allowedProtocols(config, environment)

	return []string{
		gitAllowProtocolEnv + "=" + protocols,
		lcAllEnv + "=C",
	}, nil
}
