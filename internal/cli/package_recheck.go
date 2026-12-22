package cli

import (
	"context"
	"errors"
	"fmt"

	"github.com/Lakamark/nomade-dist/internal/config"
	"github.com/Lakamark/nomade-dist/internal/git"
)

// recheckSource ensures that the approved package configuration
// and extracted revision still match the current repository.
//
// A user may change the configuration or source history while
// the publication confirmation prompt remains open.
func recheckSource(
	ctx context.Context,
	repository *git.Repository,
	path string,
	snapshot git.Preparation,
) error {
	configuration, err := config.Load(path)
	if err != nil {
		return errors.New(configurationDiagnostic(err))
	}

	pkg, err := configuration.Package(snapshot.Name)
	if err != nil {
		return err
	}

	if pkg.Remote() != snapshot.Remote ||
		pkg.Branch() != snapshot.Branch ||
		pkg.Prefix() != snapshot.Prefix {
		return fmt.Errorf("configuration changed during inspection")
	}

	commit, err := repository.SplitSubtreeCached(
		ctx,
		"HEAD",
		snapshot.Prefix,
	)
	if err != nil {
		return err
	}

	if commit != snapshot.Commit {
		return fmt.Errorf("source changed during inspection")
	}

	return nil
}
