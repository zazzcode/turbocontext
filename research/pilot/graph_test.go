package main

import (
	"strings"
	"testing"
)

func TestDeclarations(t *testing.T) {
	s := "package p\n// func TestDecoy()\nfunc (r R) TestOther() {}\nfunc TestReal(t *testing.T) {}\nfunc helper() {}\n"
	defs := functions("z.go", s)
	if len(defs) != 1 || defs[0] != (target{"TestReal", "z.go", 4}) {
		t.Fatal(defs)
	}
}
func TestDuplicateNamesAbstain(t *testing.T) {
	defs := []target{{"TestA", "a.go", 9}, {"TestA", "b.go", 3}, {"TestB", "a.go", 15}}
	edges := []edge{{"x", 1, 0, "a"}, {"x", 2, 2, "b"}, {"x", 2, 2, "b"}}
	g, k := bind(defs, edges)
	if len(g) != 1 || k["b"] != 1 || g[mention{"x", 2, "TestB"}] != defs[2] {
		t.Fatal(g, k)
	}
	if _, ok := g[mention{"x", 1, "TestA"}]; ok {
		t.Fatal("guessed ambiguous target")
	}
}
func TestFreezeAndSource(t *testing.T) {
	if digest(read("freeze/lock.sha256")) != lock {
		t.Fatal("freeze changed")
	}
}
func TestMissingOrWrongDeclaration(t *testing.T) {
	doc := specDir + "x.md"
	d := target{"TestSample", "a.go", 7}
	k := key{evidenceSet{{doc, 8, "1. `TestSample`"}: true}, []target{d}}
	for i, ds := range [][]target{{d}, nil, {{"TestSample", "b.go", 7}}, {{"TestSample", "a.go", 9}}} {
		a := answer{doc: doc + "\n8:1. `TestSample`\n", defs: ds}
		a.score(k)
		if a.Exact != (i == 0) || a.Complete != (i == 0) {
			t.Fatal(i, a)
		}
	}
	bad := answer{doc: doc + "\n8:1. `TestSample`\n", defs: []target{d}, Errors: 1}
	bad.score(k)
	if bad.Complete {
		t.Fatal("error hidden")
	}
}
func TestMentionLocation(t *testing.T) {
	s := specDir + "sample.md\n13: `TestExample` and `TestOther`\n14:TestFake\n"
	ms := mentions(s)
	if len(ms) != 2 || ms[0].Line != 13 || !strings.HasSuffix(ms[1].Doc, "sample.md") {
		t.Fatal(ms)
	}
}
