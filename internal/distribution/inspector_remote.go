package distribution

import (
	"context"

	"github.com/Lakamark/nomade-dist/internal/git"
)

// InspectRemote determines the synchronization status between
// an extracted package commit and a remote distribution branch.
//
// The extracted revision is resolved before fetching the remote
// branch to avoid unnecessary network operations.
//
// Both resolved commit identifiers are compared directly without
// additional revision resolution.
func (i *Inspector) InspectRemote(
	ctx context.Context,
	extractedCommit string,
	remote string,
	branch string,
) (Status, error) {
	status, _, err := i.InspectRemoteWithCommit(ctx, extractedCommit, remote, branch)

	return status, err
}

// InspectRemoteWithCommit also returns the exact remote commit compared.
func (i *Inspector) InspectRemoteWithCommit(
	ctx context.Context,
	extractedCommit string,
	remote string,
	branch string,
) (Status, string, error) {
	if err := i.assertCompleteHistory(ctx); err != nil {
		return Unknown, "", err
	}

	extracted, err := i.repository.ResolveCommit(ctx, extractedCommit)
	if err != nil {
		return Unknown, "", err
	}

	distribution, err := i.repository.FetchBranch(ctx, remote, branch)
	if err != nil {
		// Only inspect advertised references when Git explicitly
		// reports that the requested remote branch is missing.
		if !git.IsMissingRemoteBranch(err, branch) {
			return Unknown, "", err
		}

		empty, probeErr := i.repository.IsRemoteEmpty(ctx, remote)
		if probeErr != nil {
			return Unknown, "", probeErr
		}

		if empty {
			return NotInitialized, "", nil
		}

		return Unknown, "", err
	}

	status, err := i.compareResolvedCommits(ctx, extracted, distribution)
	if err != nil {
		return Unknown, "", err
	}

	return status, distribution, nil
}
