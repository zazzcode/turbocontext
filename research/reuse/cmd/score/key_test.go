package main

import "testing"

func TestRequiredEvidence(t *testing.T) {
	k := Key{Doc: "p", First: 4, Lines: []string{"a", "b"}, Owner: "idx:1", Facts: []string{"a=ambiguous", "b=p:3", "ref=p:2:1"}}
	var row Row
	row.Block.Path = "p"
	row.Block.Start = 4
	row.Block.Lines = k.Lines
	row.Owner = k.Owner
	row.Facts = k.Facts
	if !grade(row, k).Exact {
		t.Fatal("correct answer rejected")
	}
	for _, mutate := range []func(*Row){
		func(r *Row) { r.Owner = "unlinked" },
		func(r *Row) { r.Facts = k.Facts[1:] },
		func(r *Row) { r.Facts = k.Facts[:2] },
		func(r *Row) { r.Block.Start++ },
		func(r *Row) { r.Block.Lines = []string{"a", "b", "c"} },
		func(r *Row) { r.Errors = []string{"failure"} },
	} {
		r := row
		mutate(&r)
		if grade(r, k).Exact {
			t.Fatal("accepted partial answer")
		}
	}
	if grade(Row{}, Key{}).Exact || !grade(Row{Outcome: "none"}, Key{}).Exact {
		t.Fatal("empty versus explicit abstention")
	}
}
