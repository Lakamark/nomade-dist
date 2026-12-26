package ui

import (
	"fmt"
	"time"

	"github.com/Lakamark/nomade-dist/internal/distribution"
)

// RenderInventoryTable renders the package inventory using
// the shared terminal table presentation.
func RenderInventoryTable(rows [][]string, color bool) string {
	headers := []string{
		"PACKAGE",
		"SOURCE",
		"BRANCH",
		"PREPARED",
	}

	return renderTable(headers, rows, color)
}

// RenderDistributionStatusTable renders the inspection results
// of multiple packages using the shared terminal table layout.
//
// Each row contains the package name, distribution branch,
// inspection status and optional diagnostic details.
func RenderDistributionStatusTable(
	rows [][]string,
	color bool,
) string {
	headers := []string{
		"PACKAGE",
		"BRANCH",
		"STATUS",
		"DETAILS",
	}

	return renderTable(headers, rows, color)
}

// InventoryStatusIndicator renders an inventory status using
// the semantic indicators shared with individual package reports.
//
// Inspection failures represent operational errors and are
// displayed separately from distribution synchronization states.
//
// Unrecognized values fall back to the unknown status.
func InventoryStatusIndicator(
	status string,
	color bool,
) string {
	if status == "failed" {
		return colorize("✗ failed", ErrorColor, color)
	}

	statuses := [...]distribution.Status{
		distribution.UpToDate,
		distribution.NotInitialized,
		distribution.UpdateAvailable,
		distribution.DistributionAhead,
		distribution.Diverged,
		distribution.Unrelated,
	}

	for _, candidate := range statuses {
		if candidate.String() == status {
			return RenderStatusLabel(candidate, false, color)
		}
	}

	return RenderStatusLabel(distribution.Unknown, false, color)
}

// PreparationIndicator returns a human-readable preparation
// state with a distinct symbol and optional semantic color.
func PreparationIndicator(state string, color bool) string {
	switch state {
	case "yes":
		return colorize("● Yes", SuccessColor, color)
	case "no":
		return colorize("○ No", MutedColor, color)
	case "incomplete":
		return colorize("◐ Incomplete", WarningColor, color)
	default:
		return state
	}
}

// RenderInventorySummary formats the inventory completion
// message with semantic success and duration colors.
func RenderInventorySummary(
	count string,
	elapsed time.Duration,
	color bool,
) string {
	success := colorize("✓", SuccessColor, color)
	duration := formatDuration(elapsed, color)

	return fmt.Sprintf("%s %s found in %s", success, count, duration)
}

// RenderDistributionStatusSummary formats the completion
// summary of a multi-package distribution inspection.
//
// Successful inspections include packages whose distribution
// status requires further action. Only inspection errors count
// toward the failed total.
//
// The caller must provide a positive package count and a
// failure count between zero and the total package count.
func RenderDistributionStatusSummary(
	total int,
	failed int,
	elapsed time.Duration,
	color bool,
) string {
	symbol := "✓"
	foreground := SuccessColor

	var message string

	switch {
	case failed == total:
		symbol = "✗"
		foreground = ErrorColor

		if total == 1 {
			message = "1 package inspection failed"
		} else {
			message = fmt.Sprintf(
				"All %d package inspections failed",
				total,
			)
		}

	case failed > 0:
		symbol = "⚠"
		foreground = WarningColor

		message = fmt.Sprintf(
			"%d of %d packages inspected successfully",
			total-failed,
			total,
		)

	case total == 1:
		message = "1 package inspected"

	default:
		message = fmt.Sprintf(
			"All %d packages inspected",
			total,
		)
	}

	indicator := colorize(symbol, foreground, color)
	duration := formatDuration(elapsed, color)

	return fmt.Sprintf(
		"%s %s in %s",
		indicator,
		message,
		duration,
	)
}
