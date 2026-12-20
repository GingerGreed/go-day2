package main

import "testing"

func TestFormatBytes(t *testing.T) {
	tests := []struct {
		name string
		bytes uint64
		want string
	}{
		{name: "zero", bytes: 0, want: "0 B"},
		{name: "kilobyte", bytes: 1024, want: "1.0 kB"},
		{name: "gigabyte", bytes: 1073741824, want: "1.1 GB"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := FormatBytes(tt.bytes); got != tt.want {
				t.Errorf("FormatBytes(%d) = %q, want %q", tt.bytes, got, tt.want)
			}
		})
	}
}

func TestFormatNumber(t *testing.T) {
	tests := []struct {
		name string
		n int
		want string
	}{
		{name: "hundred", n: 100, want: "100"},
		{name: "thousand", n: 1000, want: "1,000"},
		{name: "million", n: 1000000, want: "1,000,000"},
		{name: "negative", n: -5000, want: "-5,000"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := FormatNumber(tt.n); got != tt.want {
				t.Errorf("FormatNumber(%d) = %q, want %q", tt.n, got, tt.want)
			}
		})
	}
}
