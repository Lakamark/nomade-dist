package ui

import "fmt"

// RenderDoctorTable renders diagnostic results using the
// shared terminal table with centered status indicators.
func RenderDoctorTable(rows [][]string, color bool) string {
	headers := []string{
		"STATUS",
		"CHECK",
		"DETAILS",
	}

	return renderTable(headers, rows, color, 0)
}

// DoctorIndicator returns a diagnostic status symbol with
// an optional semantic success or error color.
func DoctorIndicator(ok bool, color bool) string {
	if ok {
		return colorize("✓", SuccessColor, color)
	}

	return colorize("✗", ErrorColor, color)
}

// RenderDoctorSummary formats diagnostic results using
// a shared status indicator, readable wording and elapsed time.
func RenderDoctorSummary(
	total int,
	failed int,
	elapsed float64,
	color bool,
) string {
	indicator := DoctorIndicator(failed == 0, color)
	duration := colorize(
		fmt.Sprintf("%.2fs", elapsed),
		MutedColor,
		color,
	)

	var message string

	switch {
	case total == 1 && failed > 0:
		message = "1 check failed"
	case total == 1:
		message = "1 check passed"
	case failed > 0:
		message = fmt.Sprintf("%d of %d checks failed", failed, total)
	default:
		message = fmt.Sprintf("All %d checks passed", total)
	}

	return fmt.Sprintf("%s %s in %s", indicator, message, duration)
}
