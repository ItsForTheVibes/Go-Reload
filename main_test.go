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
		{"Ready, set, go (up) !", "Ready, set, GO !"},
		{"I should stop SHOUTING (low)", "I should stop shouting"},
		{"Welcome to the Brooklyn bridge (cap)", "Welcome to the Brooklyn Bridge"},
		{"(up) hello world", "hello world"},
		{"hello (nope) world", "hello (nope) world"},
	}

	for _, tt := range tests {
		if got := processText(tt.in); got != tt.want {
			t.Errorf("processText(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}
