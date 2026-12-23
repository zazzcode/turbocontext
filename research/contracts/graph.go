package main

import (
	"bytes"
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
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"
)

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
func read(p string) string        { return string(must(os.ReadFile(p))) }
func num(s string) int            { return must(strconv.Atoi(s)) }
func digest(s string) string      { return fmt.Sprintf("%x", sha256.Sum256([]byte(s))) }
func elapsed(t time.Time) float64 { return float64(time.Since(t)) / 1e6 }

type target struct {
	Name, Path string
	Line       int
}
type mention struct {
	Doc  string
	Line int
	Name string
}

var testName = regexp.MustCompile("^Test[A-Za-z0-9_]+$")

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

type Graph struct {
	ByName map[string][]target
	Edges  map[mention]string
	Owners map[string]int
}

func (g *Graph) resolve(m mention) (target, string) {
	ds := g.ByName[m.Name]
	if len(ds) == 0 {
		return target{}, "absent"
	}
	if len(ds) > 1 {
		return target{}, "ambiguous"
	}
	if g.Edges != nil && g.Edges[m] == "" {
		return target{}, "unresolved"
	}
	return ds[0], ""
}

type Edge struct {
	Doc, To, Kind string
	Index, Line   int
}
type Setup struct {
	MS                                float64
	HeapDelta, BridgeRSS, BridgeBytes int64
	Blocks, Owners, Calls             int
	Kinds                             map[string]int
}

var inline = regexp.MustCompile("`(Test[A-Za-z0-9_]+)(?:/[^`]+)?`")
var link = regexp.MustCompile(`\]\(([^)# ]+\.md)(?:#[^)]*)?\)`)

func mentions(b Block) []mention {
	var result []mention
	for i, line := range b.Lines {
		for _, m := range inline.FindAllStringSubmatch(line, -1) {
			result = append(result, mention{b.Path, b.Start + i, m[1]})
		}
	}
	return result
}
func links(doc, data string, emit func(Edge)) {
	for i, line := range strings.Split(data, "\n") {
		for _, m := range link.FindAllStringSubmatch(line, -1) {
			emit(Edge{Doc: doc, Line: i + 1, To: filepath.Join(filepath.Dir(doc), m[1]), Kind: "explicit"})
		}
	}
}
func ownerFor(doc string) string { return filepath.Join(filepath.Dir(doc), "README.md") }
func (e *Engine) owner(doc string) string {
	name := ownerFor(doc)
	line := 0
	if e.G != nil {
		line = e.G.Owners[doc]
	} else if e.allowed[name] {
		links(name, read(filepath.Join(e.Root, name)), func(x Edge) {
			if x.To == doc && line == 0 {
				line = x.Line
			}
		})
	}
	if line == 0 {
		return "unlinked"
	}
	return fmt.Sprintf("%s:%d", name, line)
}
func (e *Engine) build() Setup {
	s := Setup{Kinds: map[string]int{}}
	if e.Method != "flat" && e.Method != "light" && e.Method != "graphify" {
		return s
	}
	before := heap()
	start := time.Now()
	e.Index = newIndex()
	for _, f := range e.Docs {
		blocks(f, read(filepath.Join(e.Root, f)), e.Index.add)
	}
	s.Blocks = len(e.Index.Rows)
	if e.Method != "flat" {
		e.makeGraph(&s)
	}
	s.MS = elapsed(start)
	s.HeapDelta = heap() - before
	runtime.KeepAlive(e)
	return s
}
func heap() int64 {
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return int64(m.HeapAlloc)
}
func (e *Engine) makeGraph(s *Setup) {
	var defs []target
	g := &Graph{map[string][]target{}, map[mention]string{}, map[string]int{}}
	for _, path := range e.Tests {
		defs = append(defs, functions(path, read(filepath.Join(e.Root, path)))...)
	}
	for _, d := range defs {
		g.ByName[d.Name] = append(g.ByName[d.Name], d)
	}
	add := func(x Edge) {
		if x.To != "" {
			if e.allowed[x.To] && ownerFor(x.To) == x.Doc && g.Owners[x.To] == 0 {
				g.Owners[x.To] = x.Line
			}
			return
		}
		d := defs[x.Index]
		if len(g.ByName[d.Name]) != 1 {
			return
		}
		m := mention{x.Doc, x.Line, d.Name}
		if g.Edges[m] == "" {
			g.Edges[m] = x.Kind
			s.Kinds[x.Kind]++
		}
	}
	if e.Method == "light" {
		ids := map[string]int{}
		for i, d := range defs {
			ids[d.Name] = i
		}
		for _, b := range e.Index.Rows {
			for _, m := range mentions(b) {
				if i, ok := ids[m.Name]; ok {
					add(Edge{Doc: m.Doc, Line: m.Line, Index: i, Kind: "literal"})
				}
			}
		}
		for _, f := range e.Docs {
			if filepath.Base(f) == "README.md" {
				links(f, read(filepath.Join(e.Root, f)), add)
			}
		}
	} else {
		payload := must(json.Marshal(struct {
			Docs []string
			Defs []target
		}{e.Docs, defs}))
		cmd := exec.Command("python3.14", "-ISB", lab+"/bridge.py", clone)
		cmd.Dir = e.Root
		cmd.Stdin = bytes.NewReader(payload)
		cmd.Stderr = os.Stderr
		data := must(cmd.Output())
		s.Calls++
		s.BridgeBytes = int64(len(data))
		s.BridgeRSS = cmd.ProcessState.SysUsage().(*syscall.Rusage).Maxrss
		var edges []Edge
		check(json.Unmarshal(data, &edges) == nil, "bridge output")
		for _, x := range edges {
			add(x)
		}
	}
	s.Owners = len(g.Owners)
	e.G = g
}
