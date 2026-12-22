package cli

import "fmt"

// packageCount formats a package count using the appropriate
// singular or plural label.
func packageCount(count int) string {
	if count == 1 {
		return "1 package"
	}

	return fmt.Sprintf("%d packages", count)
}
