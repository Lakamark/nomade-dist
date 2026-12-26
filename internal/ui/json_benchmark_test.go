package ui

import (
	"strings"
	"testing"
)

// BenchmarkColorizeJSON measures syntax highlighting performance
// and memory allocations across token-dense, string-heavy and
// mixed JSON documents.
//
// The benchmark covers both typical CLI reports and larger
// documents to detect performance and allocation regressions.
func BenchmarkColorizeJSON(b *testing.B) {
	small := `{"name":"Git","ok":true,"detail":"available"}`

	mixed := `{"name":"core","ok":true,"detail":"` +
		strings.Repeat("x", 512) +
		`"}`

	documents := []struct {
		name string
		data []byte
	}{
		{
			name: "small",
			data: []byte(small),
		},
		{
			name: "medium",
			data: []byte(
				"[" + strings.Repeat(small+",", 99) + small + "]",
			),
		},
		{
			name: "large",
			data: []byte(
				"[" + strings.Repeat(small+",", 999) + small + "]",
			),
		},
		{
			name: "long_string_64KiB",
			data: []byte(
				`{"message":"` +
					strings.Repeat("x", 64*1024) +
					`"}`,
			),
		},
		{
			name: "long_string_1MiB",
			data: []byte(
				`{"message":"` +
					strings.Repeat("x", 1024*1024) +
					`"}`,
			),
		},
		{
			name: "mixed",
			data: []byte(
				"[" + strings.Repeat(mixed+",", 99) + mixed + "]",
			),
		},
	}

	for _, document := range documents {
		b.Run(document.name, func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(document.data)))

			for b.Loop() {
				ColorizeJSON(document.data)
			}
		})
	}
}
