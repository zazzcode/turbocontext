package main

import (
	"os"
	"path/filepath"
	"testing"
)

type testLanguage struct {
	opened, closed int
	change         func()
}

func (*testLanguage) includes(path string) bool { return filepath.Ext(path) == ".sample" }
func (l *testLanguage) open(root string, data files) (resolver, error) {
	l.opened++
	return &testResolver{l, data["source.sample"]}, nil
}

type testResolver struct {
	lang  *testLanguage
	value string
}

func (r *testResolver) resolve(Query, files) Answer {
	if r.lang.change != nil {
		r.lang.change()
	}
	return Answer{Status: "ok", Name: r.value}
}
func (r *testResolver) close() { r.lang.closed++ }

func TestBackendLifecycle(t *testing.T) {
	root := t.TempDir()
	l := &testLanguage{}
	w := worker{root: root, scope: []string{"."}, lang: l}
	defer w.shutdown()
	write := func(s string) { put(t, root, "source.sample", s) }
	write("old")
	if _, err := w.batch([]Query{{Op: "find", Query: "source sample"}}); err != nil || l.opened != 0 {
		t.Fatal("document search must work without a language process", err)
	}
	qs := []Query{{Op: "definition", ID: "a"}, {Op: "references", ID: "b"}}
	check := func(want string, opens int) {
		t.Helper()
		a, err := w.batch(qs)
		if err != nil || len(a) != 2 || a[0].Name != want || a[1].Name != want || a[0].ID != "a" || a[1].ID != "b" || l.opened != opens || l.closed != opens-1 {
			t.Fatalf("%+v %v opens %d closes %d", a, err, l.opened, l.closed)
		}
	}
	check("old", 1)
	check("old", 1)
	path := filepath.Join(root, "source.sample")
	st, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	write("new")
	if err := os.Chtimes(path, st.ModTime(), st.ModTime()); err != nil {
		t.Fatal(err)
	}
	check("new", 2)
}

func TestDiscardDuringEdits(t *testing.T) {
	root := t.TempDir()
	l := &testLanguage{}
	w := worker{root: root, scope: []string{"."}, lang: l}
	defer w.shutdown()
	put(t, root, "source.sample", "original")
	// One query per batch here, so only one callback runs at a time.
	changes := 0
	l.change = func() {
		changes++
		if changes == 1 {
			put(t, root, "source.sample", "edited")
		}
	}
	qs := []Query{{Op: "definition"}}
	got, err := w.batch(qs)
	if err != nil || len(got) != 1 || got[0].Name != "edited" || changes != 2 {
		t.Fatal(got, err)
	}
	l.change = func() {
		changes++
		put(t, root, "source.sample", string(rune('a'+changes)))
	}
	if a, err := w.batch(qs); err == nil || a != nil || changes != 4 || w.server != nil {
		t.Fatal("published during repeated edits", a, err)
	}
}
