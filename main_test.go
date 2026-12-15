package main

import "testing"

func TestCapitalize(t *testing.T) {
	if got := capitalize("bRIDGE"); got != "Bridge" {
		t.Errorf("obtenu %q, attendu Bridge", got)
	}
}
