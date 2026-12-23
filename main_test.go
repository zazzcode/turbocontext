package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestScope(t *testing.T) {
	dir := t.TempDir()
	for _, f := range []string{"notes.md", "ignore.txt", "go.mod", ".env", "sub/main.go", "sub/vendor/dep.go", "sub/.z/file.go"} {
		path := filepath.Join(dir, f)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("test"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	f, err := snapshot(dir, []string{".", "sub"}, goLanguage{})
	if err != nil || len(f) != 3 {
		t.Fatal(f, err)
	}
	if _, err := snapshot(dir, []string{"../"}, goLanguage{}); err == nil {
		t.Fatal("escaped")
	}
	if err := os.Symlink(filepath.Join(dir, "notes.md"), filepath.Join(dir, "redirect.md")); err != nil {
		t.Fatal(err)
	}
	if _, err := snapshot(dir, []string{"redirect.md"}, goLanguage{}); err == nil {
		t.Fatal("accepted symlink")
	}
}
func TestUTF(t *testing.T) {
	if offset("β😀X", 3) != 6 || offset("β😀X", 2) != -1 || units("β😀X", 6) != 3 {
		t.Fatal("UTF-16 offsets")
	}
}
func TestLinks(t *testing.T) {
	s := build(files{"a.md": "## Lucky number\n[Path](b.md#green-beans)\n~~~\n[Path](b.md#green-beans)\n~~~", "b.md": "## Green beans\n"})
	got := s.doc(Query{Op: "in", Query: "green beans"})
	if got.Status != "ok" || len(got.Links) != 1 || got.Links[0] != "a.md:2" {
		t.Fatal(got)
	}
}
