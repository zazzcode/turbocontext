package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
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
