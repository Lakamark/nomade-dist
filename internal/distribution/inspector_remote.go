package distribution

import "context"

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
	if err := i.assertCompleteHistory(ctx); err != nil {
		return Unknown, err
	}

	extracted, err := i.repository.ResolveCommit(ctx, extractedCommit)
	if err != nil {
		return Unknown, err
	}

	distribution, err := i.repository.FetchBranch(ctx, remote, branch)
	if err != nil {
		return Unknown, err
	}

	return i.compareResolvedCommits(ctx, extracted, distribution)
}
