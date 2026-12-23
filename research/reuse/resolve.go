package main

import (
	"bytes"
	"context"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

type Corpus struct {
	Root        string
	Docs, Tests []string
	allowed     map[string]bool
}
type Engine struct {
	server *Server
	Corpus
	Method string
	Index  *Index
	G      *Graph
}
type Query struct{ ID, Op, Text string }
type Result struct {
	server                     *Server
	RPC                        int
	ID, Answer, Owner, Outcome string
	Block                      Block
	Facts, Streams, Errors     []string
	Calls                      int
	MS, SearchMS               float64
}

func (r *Result) call(root, cmd string, args ...string) string {
	if cmd == "gopls" && r.server != nil {
		return r.semantic(root, args)
	}
	c, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	p := exec.CommandContext(c, cmd, args...)
	p.Dir = root
	var out, errout bytes.Buffer
	p.Stdout = &out
	p.Stderr = &errout
	err := p.Run()
	r.Calls++
	r.Streams = append(r.Streams, out.String(), errout.String())
	if err != nil && !(cmd == "rg" && p.ProcessState != nil && p.ProcessState.ExitCode() == 1 && out.Len()+errout.Len() == 0) {
		r.Errors = append(r.Errors, fmt.Sprint(cmd, " ", err))
		return ""
	}
	return out.String()
}

var location = regexp.MustCompile(`^([^:]+):([0-9]+):func (Test[A-Za-z0-9_]+)\(`)

func (e *Engine) direct(r *Result, ms []mention) *Graph {
	g := &Graph{ByName: map[string][]target{}}
	var names []string
	for _, m := range ms {
		if !slices.Contains(names, m.Name) {
			names = append(names, m.Name)
		}
	}
	if len(names) == 0 {
		return g
	}
	args := []string{"--no-config", "-nH", "--color", "never", "-e", "^func (" + strings.Join(names, "|") + ")\\(", "--"}
	out := r.call(e.Root, "rg", append(args, e.Tests...)...)
	for row := range strings.Lines(out) {
		v := location.FindStringSubmatch(row)
		check(v != nil && slices.Contains(e.Tests, v[1]), "invalid rg candidate")
		d := target{v[3], v[1], num(v[2])}
		g.ByName[d.Name] = append(g.ByName[d.Name], d)
	}
	return g
}

var spanEnd = regexp.MustCompile(`-[0-9]+(:|$)`)

func startPosition(s string) string { return spanEnd.Split(strings.TrimSpace(s), 2)[0] }
func (r *Result) identity(root, pos, name string) string {
	raw := r.call(root, "gopls", "definition", pos)
	first, _, _ := strings.Cut(raw, "\n")
	if first == "" {
		r.Errors = append(r.Errors, "no definition")
		return ""
	}
	check(strings.HasPrefix(first, root+"/"), "wrong gopls root ", first)
	addr := startPosition(strings.TrimPrefix(first, root+"/"))
	if !strings.Contains(first, "defined here as func "+name+"(") {
		r.Errors = append(r.Errors, "identity mismatch")
		return ""
	}
	return addr
}
func helper(root string, d target) (string, string) {
	fs := token.NewFileSet()
	src := must(parser.ParseFile(fs, d.Path, read(filepath.Join(root, d.Path)), parser.SkipObjectResolution))
	var name, pos string
	for _, decl := range src.Decls {
		f, ok := decl.(*ast.FuncDecl)
		if !ok || fs.PositionFor(f.Name.Pos(), false).Line != d.Line {
			continue
		}
		ast.Inspect(f.Body, func(n ast.Node) bool {
			if name != "" {
				return false
			}
			if call, ok := n.(*ast.CallExpr); ok {
				if id, ok := call.Fun.(*ast.Ident); ok {
					name = id.Name
					pos = fs.PositionFor(id.Pos(), false).String()
				}
			}
			return true
		})
	}
	return name, pos
}
func (r *Result) trace(root string, d target) {
	name, pos := helper(root, d)
	if name == "" {
		r.Errors = append(r.Errors, "missing helper")
		return
	}
	addr := r.identity(root, pos, name)
	if addr == "" {
		return
	}
	r.Facts = append(r.Facts, name+"="+addr)
	refs := r.call(root, "gopls", "references", "-d", addr)
	if refs == "" {
		r.Errors = append(r.Errors, "empty references")
	}
	for s := range strings.Lines(refs) {
		check(strings.HasPrefix(s, root+"/"), "wrong refs root")
		addr := startPosition(strings.TrimPrefix(s, root+"/"))
		r.Facts = append(r.Facts, "ref="+addr)
	}
}
func (r *Result) render() {
	slices.Sort(r.Facts)
	if r.Block.Path == "" {
		r.Answer = r.Outcome + "\n"
		return
	}
	r.Answer = r.Block.String() + "owner=" + r.Owner + "\n" + strings.Join(r.Facts, "\n") + "\n"
}
func (e *Engine) retrieve(q Query) (r Result) {
	r.server = e.server
	start := time.Now()
	defer func() { r.render(); r.MS = elapsed(start) }()
	r.ID = q.ID
	r.Block = e.find(&r, q.Text)
	if r.Block.Path == "" {
		r.Outcome = "none"
		r.SearchMS = elapsed(start)
		return
	}
	r.Owner = e.owner(r.Block.Path)
	ms := mentions(r.Block)
	if len(ms) == 0 {
		r.Facts = append(r.Facts, "unnamed")
	}
	g := e.G
	if g == nil {
		g = e.direct(&r, ms)
	}
	var targets []target
	for _, m := range ms {
		d, status := g.resolve(m)
		if status != "" {
			r.Facts = append(r.Facts, m.Name+"="+status)
			continue
		}
		if !slices.Contains(targets, d) {
			targets = append(targets, d)
		}
	}
	r.SearchMS = elapsed(start)
	for _, d := range targets {
		pos := fmt.Sprintf("%s:%d", d.Path, d.Line)
		if r.identity(e.Root, pos+":6", d.Name) != pos+":6" {
			r.Errors = append(r.Errors, "bad declaration")
			continue
		}
		r.Facts = append(r.Facts, d.Name+"="+pos)
		if q.Op == "refs" {
			r.trace(e.Root, d)
		}
	}
	r.Facts = slices.Compact(r.Facts)
	return
}
