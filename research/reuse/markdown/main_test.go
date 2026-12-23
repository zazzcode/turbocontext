package main

import "testing"

func TestTie(t *testing.T) {
	s := Store{sections: []Section{{}, {}}, posts: map[string][]int{"fresh": {0, 1}, "cake": {0, 1}}}
	if s.find("fresh cake") != -1 {
		t.Fatal("guessed on tie")
	}
}
func TestLink(t *testing.T) {
	s := Store{sections: []Section{{Path: "doc/x.md", Line: 5, Body: []string{"[rule](../rule.md#use) [escape](../../doc/x.md)"}}}, docs: map[string]bool{"rule.md": true}}
	if e := s.edges(0); len(e) != 1 || e[0].Target != "rule.md#use" || e[0].Line != 5 {
		t.Fatal(e)
	}
}
