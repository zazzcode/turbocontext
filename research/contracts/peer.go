package main

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type Peer struct {
	Method             string
	Step               int
	Fingerprint        string
	CheckMS, RefreshMS float64
	Setup              Setup
	Row                Result
}

func write(f, data string) {
	check(os.MkdirAll(filepath.Dir(f), 0700) == nil, "fixture directory")
	check(os.WriteFile(f, []byte(data), 0600) == nil, "fixture write")
}
func seed(root string) {
	check(os.Mkdir(root, 0700) == nil, "refuse to reuse fixture")
	file, body := "", ""
	for line := range strings.Lines(read(lab + "/freeze/edits.txt")) {
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]\n") {
			if file != "" {
				write(root+"/"+file, body)
			}
			file, body = strings.TrimSuffix(line[1:], "]\n"), ""
			if file == "END" {
				return
			}
			check(filepath.IsLocal(file), "fixture path")
		} else {
			body += line
		}
	}
	panic("missing end")
}
func replaceSame(f, old, next string) {
	info := must(os.Stat(f))
	initial := read(f)
	data := strings.Replace(initial, old, next, 1)
	check(data != initial && len(data) == len(initial), "expected same length edit")
	write(f, data)
	check(os.Chtimes(f, info.ModTime(), info.ModTime()) == nil, "set mtime")
	after := must(os.Stat(f))
	check(after.ModTime().Equal(info.ModTime()) && after.Size() == info.Size(), "metadata mismatch")
}
func edit(root string, i int) {
	dir := root + "/" + specDir
	doc := dir + "ship.md"
	moved := root + "/one/move_test.go"
	dup := root + "/two/other_test.go"
	switch i {
	case 0:
		seed(root)
	case 1:
		check(os.Rename(root+"/one/ship_test.go", moved) == nil, "move test")
	case 2:
		replaceSame(doc, "TestParcel", "TestReturn")
	case 3:
		write(dup, strings.Replace(read(moved), "package one", "package two", 1))
	case 4:
		check(os.Remove(dup) == nil, "remove fixture duplicate")
		replaceSame(doc, "TestReturn", "TestAbsent")
	case 5:
		replaceSame(doc, "TestAbsent", "TestReturn")
		check(os.Rename(doc, dir+"post.md") == nil, "move doc")
	case 6:
		replaceSame(dir+"README.md", "ship.md", "post.md")
		write(moved, "\n"+read(moved))
	case 7:
		replaceSame(moved, "send() }", "       }")
	}
}
func snapshot(root string) (Corpus, string) {
	c := Corpus{Root: root, allowed: map[string]bool{}}
	var s strings.Builder
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		check(d.Type().IsRegular(), "unexpected fixture entry")
		f := must(filepath.Rel(root, path))
		fmt.Fprintf(&s, "%s\t%s\n", f, digest(read(path)))
		if strings.HasSuffix(f, ".md") {
			c.Docs = append(c.Docs, f)
			c.allowed[f] = true
		}
		if strings.HasSuffix(f, "_test.go") {
			c.Tests = append(c.Tests, f)
		}
		return nil
	})
	check(err == nil, err)
	return c, digest(s.String())
}
func peers(dir string) {
	out := json.NewEncoder(os.Stdout)
	q := questions("peer.tsv")[0]
	for _, method := range methods {
		root := dir + "/parcel-" + method
		prior := ""
		var e *Engine
		for i := range 8 {
			edit(root, i)
			p := Peer{Method: method, Step: i}
			t := time.Now()
			c, stamp := snapshot(root)
			p.CheckMS = elapsed(t)
			p.Fingerprint = stamp
			if stamp != prior {
				e = &Engine{Corpus: c, Method: method}
				p.Setup = e.build()
				prior = stamp
			}
			p.RefreshMS = elapsed(t)
			q.ID = fmt.Sprint("F", i)
			p.Row = e.retrieve(q)
			_, after := snapshot(root)
			check(stamp == after, "concurrent change")
			check(out.Encode(p) == nil, "write peer")
		}
		fmt.Fprintln(os.Stderr, "peer finished", method)
	}
}
