package ui

import (
	"encoding/json"
	"strings"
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
		foreground := MutedColor

		switch data[i] {
		case '"':
			i = jsonStringEnd(data, i)

			foreground = SuccessColor

			if isJSONKey(data, i) {
				foreground = HeadingColor
			}

		case '-', '0', '1', '2', '3', '4',
			'5', '6', '7', '8', '9':
			i = jsonNumberEnd(data, i)
			foreground = BrandColor

		case 't':
			i += len("true")
			foreground = SuccessColor

		case 'f':
			i += len("false")
			foreground = ErrorColor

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
			colorize(string(data[start:i]), foreground, true),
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
