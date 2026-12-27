package git

import "context"

// IsRemoteEmpty reports whether an accessible remote repository
// advertises no Git references.
//
// All advertised references are considered, including branches
// and tags. A missing branch alone does not imply an empty
// repository.
//
// Transport failures, authentication errors and canceled
// operations return an error and must never indicate emptiness.
//
// The operation does not fetch objects or modify references.
func (r *Repository) IsRemoteEmpty(
	ctx context.Context,
	remote string,
) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}

	if err := validateRemote(remote); err != nil {
		return false, err
	}

	environment, err := r.buildFetchEnvironment(ctx)
	if err != nil {
		return false, err
	}

	timeout := r.fetchTimeout
	if timeout <= 0 {
		timeout = defaultFetchTimeout
	}

	probeCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	output, err := r.runWithEnvironment(
		probeCtx,
		environment,
		"ls-remote",
		"--",
		remote,
	)
	if err != nil {
		return false, err
	}

	if err := probeCtx.Err(); err != nil {
		return false, err
	}

	return output == "", nil
}
