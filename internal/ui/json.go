package ui

import (
	"encoding/json"
	"strings"

	"charm.land/lipgloss/v2"
)

// JSON styles are initialized once and reused across highlighting
// operations to avoid rebuilding terminal styles for every token.
//
// These styles must remain immutable after initialization.
var (
	jsonKeyStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color(HeadingColor))

	jsonStringStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color(SuccessColor))

	jsonNumberStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color(BrandColor))

	jsonErrorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color(ErrorColor))

	jsonMutedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color(MutedColor))
)

// ColorizeJSON applies syntax highlighting to encoded JSON
// while preserving its original content and whitespace.
//
// Invalid JSON is returned unchanged.
//
// The caller is responsible for determining whether ANSI
// colors are supported by the output destination.
func ColorizeJSON(data []byte) string {
	if !json.Valid(data) {
		return string(data)
	}

	var output strings.Builder
	output.Grow(len(data))

	for i := 0; i < len(data); {
		start := i
		style := &jsonMutedStyle

		switch data[i] {
		case '"':
			i = jsonStringEnd(data, i)

			style = &jsonStringStyle

			if isJSONKey(data, i) {
				style = &jsonKeyStyle
			}

		case '-', '0', '1', '2', '3', '4',
			'5', '6', '7', '8', '9':
			i = jsonNumberEnd(data, i)
			style = &jsonNumberStyle

		case 't':
			i += len("true")
			style = &jsonStringStyle

		case 'f':
			i += len("false")
			style = &jsonErrorStyle

		case 'n':
			i += len("null")

		case '{', '}', '[', ']', ':', ',':
			i++

		default:
			output.WriteByte(data[i])
			i++

			continue
		}

		output.WriteString(
			style.Render(string(data[start:i])),
		)
	}

	return output.String()
}

// jsonStringEnd returns the exclusive end position of a JSON
// string, including its closing quotation mark.
//
// Escaped characters are skipped to prevent escaped quotation
// marks from terminating the string prematurely.
//
// The input must contain valid JSON.
func jsonStringEnd(data []byte, start int) int {
	for i := start + 1; i < len(data); i++ {
		switch data[i] {
		case '\\':
			i++

		case '"':
			return i + 1
		}
	}

	return len(data)
}

// isJSONKey determines whether a completed JSON string is an
// object key by inspecting the next non-whitespace character.
func isJSONKey(data []byte, end int) bool {
	for i := end; i < len(data); i++ {
		switch data[i] {
		case ' ', '\t', '\r', '\n':
			continue

		default:
			return data[i] == ':'
		}
	}

	return false
}

// jsonNumberEnd returns the exclusive end position of a JSON
// number, preserving its original decimal and exponent notation.
//
// The input must contain valid JSON.
func jsonNumberEnd(data []byte, start int) int {
	i := start

	for i < len(data) {
		switch data[i] {
		case '0', '1', '2', '3', '4',
			'5', '6', '7', '8', '9',
			'-', '+', '.', 'e', 'E':
			i++

		default:
			return i
		}
	}

	return i
}
