package main

import "testing"

func TestFormatBytes(t *testing.T) {
    tests := []struct {
        input    uint64
        expected string
    }{
        {0, "0 B"},
        {1024, "1.0 kB"},
        {1073741824, "1.1 GB"},
    }

    for _, tt := range tests {
        got := FormatBytes(tt.input)
        if got != tt.expected {
            t.Errorf("FormatBytes(%d) = %q, want %q", tt.input, got, tt.expected)
        }
    }
}

func TestFormatNumber(t *testing.T) {
    tests := []struct {
        input    int
        expected string
    }{
        {100, "100"},
        {1000, "1,000"},
        {1000000, "1,000,000"},
        {-5000, "-5,000"},
    }

    for _, tt := range tests {
        got := FormatNumber(tt.input)
        if got != tt.expected {
            t.Errorf("FormatNumber(%d) = %q, want %q", tt.input, got, tt.expected)
        }
    }
}
