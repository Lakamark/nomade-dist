package workflow

import (
	"context"
	"fmt"

	"github.com/Lakamark/nomade-dist/internal/distribution"
	"github.com/Lakamark/nomade-dist/internal/git"
)

// ValidatePublication verifies that the inspected distribution
// still matches the original preparation.
//
// This operation does not publish or modify references.
func (b *PackageBuilder) ValidatePublication(
	ctx context.Context,
	snapshot git.Preparation,
	status distribution.Status,
	target string,
	expected string,
) error {
	if target != expected {
		return fmt.Errorf("remote branch changed since preparation")
	}

	if status != distribution.UpdateAvailable {
		return fmt.Errorf("cannot publish: %s", status)
	}

	current, err := b.repository.PreparedTarget(ctx, snapshot)
	if err != nil {
		return err
	}

	if current != expected {
		return fmt.Errorf("preparation changed during inspection")
	}

	return nil
}
