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

// Static JSON tokens are rendered once and reused throughout
// syntax highlighting to avoid repeated terminal formatting
// and temporary allocations for identical content.
var (
	jsonObjectOpen  = jsonMutedStyle.Render("{")
	jsonObjectClose = jsonMutedStyle.Render("}")
	jsonArrayOpen   = jsonMutedStyle.Render("[")
	jsonArrayClose  = jsonMutedStyle.Render("]")
	jsonColon       = jsonMutedStyle.Render(":")
	jsonComma       = jsonMutedStyle.Render(",")

	jsonTrue  = jsonStringStyle.Render("true")
	jsonFalse = jsonErrorStyle.Render("false")
	jsonNull  = jsonMutedStyle.Render("null")
)

// ColorizeJSON applies syntax highlighting to encoded JSON
// while preserving its original content and whitespace.
//
// Invalid JSON is returned unchanged.
//
// Static tokens reuse pre-rendered terminal sequences.
// Dynamic tokens preserve their original representation.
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
		switch data[i] {
		case '"':
			end := jsonStringEnd(data, i)
			style := &jsonStringStyle

			if isJSONKey(data, end) {
				style = &jsonKeyStyle
			}

			output.WriteString(
				style.Render(string(data[i:end])),
			)

			i = end

		case '-', '0', '1', '2', '3', '4',
			'5', '6', '7', '8', '9':
			end := jsonNumberEnd(data, i)

			output.WriteString(
				jsonNumberStyle.Render(string(data[i:end])),
			)

			i = end

		case 't':
			output.WriteString(jsonTrue)
			i += len("true")

		case 'f':
			output.WriteString(jsonFalse)
			i += len("false")

		case 'n':
			output.WriteString(jsonNull)
			i += len("null")

		case '{':
			output.WriteString(jsonObjectOpen)
			i++

		case '}':
			output.WriteString(jsonObjectClose)
			i++

		case '[':
			output.WriteString(jsonArrayOpen)
			i++

		case ']':
			output.WriteString(jsonArrayClose)
			i++

		case ':':
			output.WriteString(jsonColon)
			i++

		case ',':
			output.WriteString(jsonComma)
			i++

		default:
			output.WriteByte(data[i])
			i++
		}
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
