package main

import "testing"

func TestCapitalize(t *testing.T) {
	if got := capitalize("bRIDGE"); got != "Bridge" {
		t.Errorf("obtenu %q, attendu Bridge", got)
	}
}

func TestProcessText(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"hello     world", "hello world"},
		{"line one\nline two", "line one\nline two"},
		{"windows\r\nline", "windows\nline"},
		{"", ""},
		{"   ", ""},
	}

	for _, tt := range tests {
		if got := processText(tt.in); got != tt.want {
			t.Errorf("processText(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}
