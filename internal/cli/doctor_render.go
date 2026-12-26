package cli

import (
	"encoding/json"
	"fmt"
	"io"

	terminalui "github.com/Lakamark/nomade-dist/internal/ui"
)

// writeDoctorResults renders local diagnostics as JSON,
// an interactive table or plain text.
func (ui display) writeDoctorResults(
	out io.Writer,
	checks []check,
	opts options,
) error {
	if opts.json {
		return json.NewEncoder(out).Encode(checks)
	}

	if ui.rich {
		rows := make([][]string, len(checks))

		for i, result := range checks {
			detail := printable(result.Detail)

			if result.Name == repositoryHeadLabel && result.OK {
				detail = fmt.Sprintf("%.7s", detail)
			}

			rows[i] = []string{
				ui.doctorLabel(result.OK),
				printable(result.Name),
				detail,
			}
		}

		_, err := fmt.Fprintf(
			out,
			"\n  %s\n\n%s\n",
			terminalui.RenderHeading(
				"Environment diagnostics",
				ui.color,
			),
			terminalui.RenderDoctorTable(rows, ui.color),
		)

		return err
	}

	for _, result := range checks {
		label := ui.doctorLabel(result.OK)

		_, err := fmt.Fprintf(
			out,
			"%s %s: %s\n",
			label,
			result.Name,
			result.Detail,
		)
		if err != nil {
			return err
		}
	}

	return nil
}

// doctorLabel returns the appropriate diagnostic status label
// for interactive and plain terminal output.
func (ui display) doctorLabel(ok bool) string {
	if ui.rich {
		return terminalui.DoctorIndicator(ok, ui.color)
	}

	if ok {
		return "OK"
	}

	return "FAIL"
}
