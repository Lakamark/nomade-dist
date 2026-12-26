package ui

import (
	"strings"
	"testing"
)

// BenchmarkColorizeJSON measures syntax highlighting performance
// and memory allocations across different JSON document sizes.
func BenchmarkColorizeJSON(b *testing.B) {
	small := `{"name":"Git","ok":true,"detail":"available"}`

	tests := []struct {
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
	}

	for _, tt := range tests {
		b.Run(tt.name, func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(tt.data)))

			for b.Loop() {
				ColorizeJSON(tt.data)
			}
		})
	}
}
