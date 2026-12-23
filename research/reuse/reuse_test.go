package main

import (
	"slices"
	"testing"
)

func TestPositions(t *testing.T) {
	s := "βx😀abc"
	if units(s, 7) != 4 || offset(s, 4) != 7 {
		t.Fatal("offset mismatch")
	}
}
func TestChanges(t *testing.T) {
	a := map[string]string{"x": "x", "y": "a", "w": "x"}
	b := map[string]string{"x": "x", "y": "b", "z": "z"}
	if !slices.Equal(changed(a, b), []string{"w", "y", "z"}) {
		t.Fatal("missed change")
	}
}
