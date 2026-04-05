package search

import "testing"

func TestMatch(t *testing.T) {
	line := "hEllo world"
	pat := "worlD"

	if !match(line, pat, true) {
		t.Errorf("expected line to match pattern")
	}
}
