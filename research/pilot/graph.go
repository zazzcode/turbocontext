package main

import (
	"bytes"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

const lock = "3fec4bd954813f346d28fecbb54f23fc67740e178edd3dba7203409fa35fa0fd"

var z, lab, cache, clone string

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}
func check(b bool, v ...any) {
	if !b {
		panic(fmt.Sprint(v...))
	}
}
func read(p string) string { return string(must(os.ReadFile(p))) }
func num(s string) int     { return must(strconv.Atoi(s)) }
func git(dir string, args ...string) string {
	c := exec.Command("git", args...)
	c.Dir = dir
	return string(must(c.Output()))
}
func digest(s string) string      { return fmt.Sprintf("%x", sha256.Sum256([]byte(s))) }
func elapsed(t time.Time) float64 { return float64(time.Since(t)) / 1e6 }

type corpus struct {
	Docs, Tests []string
	Manifest    string
}

func verify() corpus {
	check(git(z, "rev-parse", "--show-toplevel", "HEAD", "--symbolic-full-name", "HEAD") == z+"\n0a5f6042421947bd59ea2b5b1f3927f6a92b0066\nrefs/heads/zazz-context-graph\n", "assignment")
	check(git(clone, "rev-parse", "HEAD") == "2229fd5871a460d383406b889fe3ba1f7108a418\n" && git(clone, "status", "--porcelain", "--", "graphify") == "", "Graphify source drift")
	base := lab + "/freeze/"
	frozen := read(base + "lock.sha256")
	check(digest(frozen) == lock, "freeze drift")
	for row := range strings.Lines(frozen) {
		h, f, _ := strings.Cut(strings.TrimSpace(row), "  ")
		check(digest(read(base+f)) == h, "changed ", f)
	}
	scope := func(file string, globs ...string) []string {
		listing := read(base + file)
		check(git(z, append([]string{"ls-files", "-s", "--"}, globs...)...) == listing, "changed manifest")
		var files []string
		for row := range strings.Lines(listing) {
			meta, f, _ := strings.Cut(strings.TrimSuffix(row, "\n"), "\t")
			p := filepath.Join(z, f)
			check(filepath.IsLocal(f) && must(filepath.EvalSymlinks(p)) == p && must(os.Lstat(p)).Mode().IsRegular(), "unsafe file")
			data := read(p)
			check(meta == fmt.Sprintf("100644 %x 0", sha1.Sum([]byte(fmt.Sprintf("blob %d\x00", len(data))+data))), "dirty ", f)
			files = append(files, f)
		}
		return files
	}
	return corpus{scope("specs", specDir+"*.md"), scope("tests", "agent/*_test.go", "audit/*_test.go"), read(base + "specs")}
}

type target struct {
	Name, Path string
	Line       int
}
type mention struct {
	Doc  string
	Line int
	Name string
}
type edge struct {
	Doc         string
	Line, Index int
	Kind        string
}
type graph map[mention]target
type build struct {
	Method                     string
	MS                         float64
	Declarations, Edges, Bytes int
	Confidence                 map[string]int
}

var testName = regexp.MustCompile("^Test[A-Za-z0-9_]+$")
var inline = regexp.MustCompile("\x60(Test[A-Za-z0-9_]+)\x60")

func functions(path, data string) []target {
	fs := token.NewFileSet()
	src := must(parser.ParseFile(fs, path, data, parser.SkipObjectResolution))
	var defs []target
	for _, d := range src.Decls {
		if f, ok := d.(*ast.FuncDecl); ok && f.Recv == nil && testName.MatchString(f.Name.Name) {
			pos := fs.PositionFor(f.Name.Pos(), false)
			if pos.Column == 6 {
				defs = append(defs, target{f.Name.Name, path, pos.Line})
			}
		}
	}
	return defs
}
func bind(defs []target, edges []edge) (graph, map[string]int) {
	count := map[string]int{}
	for _, t := range defs {
		count[t.Name]++
	}
	g := graph{}
	kinds := map[string]int{}
	for _, e := range edges {
		d := defs[e.Index]
		if count[d.Name] != 1 {
			continue
		}
		key := mention{e.Doc, e.Line, d.Name}
		if _, ok := g[key]; !ok {
			g[key] = d
			kinds[e.Kind]++
		}
	}
	return g, kinds
}
func buildGraph(c corpus, method string) (graph, build) {
	t := time.Now()
	var defs []target
	for _, f := range c.Tests {
		defs = append(defs, functions(f, read(z+"/"+f))...)
	}
	var edges []edge
	if method == "light" {
		index := map[string]int{}
		for i, d := range defs {
			index[d.Name] = i
		}
		for _, doc := range c.Docs {
			for i, line := range strings.Split(read(z+"/"+doc), "\n") {
				for _, m := range inline.FindAllStringSubmatch(line, -1) {
					if j, ok := index[m[1]]; ok {
						edges = append(edges, edge{doc, i + 1, j, "literal-unique"})
					}
				}
			}
		}
	} else {
		payload := must(json.Marshal(struct {
			Docs []string
			Defs []target
		}{c.Docs, defs}))
		cmd := exec.Command("python3.14", "-ISB", lab+"/component.py", clone)
		cmd.Dir = z
		cmd.Stdin = bytes.NewReader(payload)
		cmd.Stderr = os.Stderr
		data := must(cmd.Output())
		check(json.Unmarshal(data, &edges) == nil, "graph response")
	}
	g, kinds := bind(defs, edges)
	return g, build{method, elapsed(t), len(defs), len(g), len(must(json.Marshal(edges))), kinds}
}
func mentions(s string) []mention {
	var ms []mention
	doc := ""
	for line := range strings.Lines(s) {
		if strings.HasPrefix(line, specDir) {
			doc = strings.TrimSpace(line)
			continue
		}
		m := numberedHit.FindStringSubmatch(strings.TrimSuffix(line, "\n"))
		if m != nil {
			for _, v := range inline.FindAllStringSubmatch(m[2], -1) {
				key := mention{doc, num(m[1]), v[1]}
				if !slices.Contains(ms, key) {
					ms = append(ms, key)
				}
			}
		}
	}
	return ms
}
