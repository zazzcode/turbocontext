package main

import (
	"os"
	"reflect"
	"testing"
)

func TestRanking(t *testing.T) {
	data := "## Acceptance\n~~~\n1. false test\n~~~\n1. Small branch\n   sends parcels\n2. Small store\n"
	idx := newIndex()
	blocks("a", data, idx.add)
	for q, want := range map[string]int{"small sends parcels": 5, "false test": 0, "store": 0, "small branch store": 0} {
		if b := idx.lookup(words(q)); b.Start != want {
			t.Errorf("%q got %v", q, b)
		}
	}
	a := parallel(20, 1, func(i int) Result { return Result{ID: "q", Answer: idx.lookup(words("small branch")).Path} })
	b := parallel(20, 4, func(i int) Result { return Result{ID: "q", Answer: idx.lookup(words("small branch")).Path} })
	if !reflect.DeepEqual(a, b) {
		t.Fatal("unstable parallel results")
	}
}
func TestExactMention(t *testing.T) {
	d := target{"TestExample", "pkg/x_test.go", 2}
	g := &Graph{ByName: map[string][]target{d.Name: {d}}, Edges: map[mention]string{{"d", 1, d.Name}: "INFERRED"}}
	if _, s := g.resolve(mention{"d", 2, d.Name}); s != "unresolved" {
		t.Fatal(s)
	}
	g.ByName[d.Name] = append(g.ByName[d.Name], d)
	if _, s := g.resolve(mention{"d", 1, d.Name}); s != "ambiguous" {
		t.Fatal(s)
	}
	if _, s := g.resolve(mention{"d", 1, "TestOther"}); s != "absent" {
		t.Fatal(s)
	}
}
func TestFilePrefilters(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(root+"/example.md", []byte("## Acceptance\n1. Small branch\n   sends parcels\n"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, method := range []string{"rg", "awk", "go"} {
		e := Engine{Method: method, Corpus: Corpus{Root: root, Docs: []string{"example.md"}, allowed: map[string]bool{"example.md": true}}}
		r := Result{}
		if got := e.find(&r, "small parcels"); got.Start != 2 || len(r.Errors) > 0 {
			t.Fatal(method, got, r)
		}
	}
}
func TestEditDetection(t *testing.T) {
	lab = must(os.Getwd())
	root := t.TempDir() + "/fixture"
	seen := map[string]bool{}
	for i := range 8 {
		edit(root, i)
		_, stamp := snapshot(root)
		if seen[stamp] {
			t.Fatal("edit missed", i)
		}
		seen[stamp] = true
		_, same := snapshot(root)
		if stamp != same {
			t.Fatal("unstable snapshot")
		}
	}
}
