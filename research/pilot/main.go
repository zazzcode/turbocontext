package main

import (
	"encoding/json"
	"fmt"
	"github.com/tiktoken-go/tokenizer"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
)

type answer struct {
	ID                                                                              string
	Calls, Tokens, Rendered, Verified, MissingLines, ExtraLines, Errors, Unresolved int
	Complete, Exact                                                                 bool
	MS                                                                              float64
	doc                                                                             string
	streams                                                                         []string
	defs                                                                            []target
}

func (a *answer) call(c invocation) string {
	var o observation
	o.execute(c)
	a.Calls++
	a.streams = append(a.streams, o.out, o.errout)
	if o.Status != "ok" {
		a.Errors++
		return ""
	}
	return o.out
}

var location = regexp.MustCompile("^([^:]+):([0-9]+):func (Test[A-Za-z0-9_]+)\\(")

func (a *answer) retrieve(method, clause string, c corpus, g graph) {
	t := time.Now()
	defer func() { a.MS = elapsed(t) }()
	control := method
	if g != nil {
		control = "go"
	}
	a.doc = a.call(searchCommand(control, []string{clause}, c.Docs, c.Manifest))
	ms := mentions(a.doc)
	if len(ms) == 0 {
		a.Unresolved++
		return
	}
	var names []string
	for _, m := range ms {
		if !slices.Contains(names, m.Name) {
			names = append(names, m.Name)
		}
	}
	found := map[string][]target{}
	if g == nil {
		args := []string{"--no-config", "-nH", "--color", "never", "-e", "^func (" + strings.Join(names, "|") + ")\\(", "--"}
		out := a.call(invocation{"rg", "", append(args, c.Tests...)})
		for row := range strings.Lines(out) {
			if v := location.FindStringSubmatch(row); v != nil {
				found[v[3]] = append(found[v[3]], target{v[3], v[1], num(v[2])})
			}
		}
	} else {
		for _, m := range ms {
			d, ok := g[m]
			if !ok {
				a.Unresolved++
				continue
			}
			if !slices.Contains(found[d.Name], d) {
				found[d.Name] = append(found[d.Name], d)
			}
		}
	}
	for _, name := range names {
		choices := found[name]
		if len(choices) != 1 {
			a.Unresolved++
			continue
		}
		d := choices[0]
		check(slices.Contains(c.Tests, d.Path), "unsafe target")
		pos := fmt.Sprintf("%s:%d:6", d.Path, d.Line)
		out := a.call(invocation{"gopls", "", []string{"definition", pos}})
		first, _, _ := strings.Cut(out, "\n")
		if !strings.HasPrefix(first, filepath.Join(z, pos)+"-") || !strings.Contains(first, "defined here as func "+name+"(") {
			a.Unresolved++
			continue
		}
		a.defs = append(a.defs, d)
	}
}

type key struct {
	lines evidenceSet
	defs  []target
}

func loadKeys(c corpus) map[string]key {
	gold := map[string]key{}
	for row := range strings.Lines(read(lab + "/freeze/private.tsv")) {
		v := strings.Split(strings.TrimSpace(row), "\t")
		k := gold[v[0]]
		if k.lines == nil {
			k.lines = evidenceSet{}
		}
		doc := specDir + "audit/" + v[1] + ".md"
		check(slices.Contains(c.Docs, doc) && slices.Contains(c.Tests, v[5]), "gold scope")
		lines := strings.Split(read(z+"/"+doc), "\n")
		for n := num(v[2]); n <= num(v[3]); n++ {
			k.lines[citation{doc, n, lines[n-1]}] = true
		}
		d := target{v[4], v[5], num(v[6])}
		check(strings.HasPrefix(strings.Split(read(z+"/"+d.Path), "\n")[d.Line-1], "func "+d.Name+"("), "bad declaration ", v[0])
		k.defs = append(k.defs, d)
		gold[v[0]] = k
	}
	return gold
}

var meter = must(tokenizer.Get(tokenizer.O200kBase))

func (a *answer) score(k key) {
	complete, exact, missing, extra := gradeBlind(a.doc, k.lines)
	a.MissingLines = missing
	a.ExtraLines = extra
	a.Verified = len(a.defs)
	right := len(k.defs) == len(a.defs)
	output := a.doc
	for _, d := range a.defs {
		right = right && slices.Contains(k.defs, d)
		output += fmt.Sprintf("%s:%d %s\n", d.Path, d.Line, d.Name)
	}
	a.Complete = complete && right && a.Errors == 0 && a.Unresolved == 0
	a.Exact = exact && a.Complete
	a.Rendered = must(meter.Count(output))
	for _, s := range a.streams {
		a.Tokens += must(meter.Count(s))
	}
	a.streams = nil
	a.doc = ""
}

type batch struct {
	Method       string
	Width, Round int
	WallMS       float64
	Rows         []answer
}

func main() {
	z = must(os.Getwd())
	lab = z + "/.zazz/ephemeral/context-graph"
	clone = must(filepath.EvalSymlinks(os.Args[1]))
	cache = must(filepath.Abs(os.Args[2]))
	check(must(os.Stat(cache)).IsDir(), "missing scratch home")
	c := verify()
	keys := loadKeys(c)
	var ids, terms []string
	for row := range strings.Lines(read(lab + "/freeze/questions.tsv")) {
		v := strings.Split(strings.TrimSpace(row), "\t")
		ids = append(ids, v[0])
		terms = append(terms, v[2])
	}
	check(len(keys) == 8 && len(ids) == 8, "cases")
	methods := []string{"awk", "light", "rg", "graphify", "go"}
	graphs := map[string]graph{}
	var builds []build
	for _, m := range []string{"light", "graphify"} {
		g, b := buildGraph(c, m)
		graphs[m] = g
		builds = append(builds, b)
		fmt.Fprintln(os.Stderr, m, b.Edges, "edges", b.MS, "ms")
	}
	var batches []batch
	for _, width := range []int{1, 2} {
		for round := range 3 {
			for j := range methods {
				m := methods[(j+round+width-1)%len(methods)]
				b := batch{Method: m, Width: width, Round: round, Rows: make([]answer, len(ids))}
				tasks := make(chan int, len(ids))
				for i, id := range ids {
					b.Rows[i].ID = id
					tasks <- (i + round) % len(ids)
				}
				close(tasks)
				var wg sync.WaitGroup
				start := time.Now()
				for range width {
					wg.Go(func() {
						for i := range tasks {
							b.Rows[i].retrieve(m, terms[i], c, graphs[m])
						}
					})
				}
				wg.Wait()
				b.WallMS = elapsed(start)
				for i := range b.Rows {
					b.Rows[i].score(keys[ids[i]])
				}
				batches = append(batches, b)
			}
			fmt.Fprintln(os.Stderr, "finished width", width, "round", round)
		}
	}
	verify()
	check(json.NewEncoder(os.Stdout).Encode(map[string]any{"freeze": lock, "builds": builds, "batches": batches}) == nil, "output")
}
