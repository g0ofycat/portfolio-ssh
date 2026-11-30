package main

import (
	"strings"
	"testing"
)

func TestSanitizeUser(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"mov", "mov"},
		{"evil\x1b]52;c;YQ==\x07user", "evil]52;c;YQ==user"},
		{"\n\r\t", "visitor"},
		{strings.Repeat("a", 100), strings.Repeat("a", 64)},
		{"", "visitor"},
	}
	for _, tc := range tests {
		if got := sanitizeUser(tc.in); got != tc.want {
			t.Errorf("sanitizeUser(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}
