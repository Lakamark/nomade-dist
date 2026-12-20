package distribution

import "testing"

func TestShouldPrepare(t *testing.T) {
	t.Parallel()

	for _, status := range []Status{Unknown, UpToDate, UpdateAvailable, DistributionAhead, Diverged, Unrelated, Status(255)} {
		create, err := status.ShouldPrepare()
		wantError := status != UpToDate && status != UpdateAvailable
		if create != (status == UpdateAvailable) || (err != nil) != wantError {
			t.Errorf("status %d: create=%t err=%v", status, create, err)
		}
	}
}
