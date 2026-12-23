package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

var clone = os.Getenv("GRAPHIFY_ROOT")

var lab string
var methods = []string{"rg", "light", "awk", "graphify", "go", "flat"}

type Batch struct {
	Method       string
	Width, Round int
	Setup        Setup
	WallMS       float64
	Rows         []Result
}

func parallel(n, width int, f func(int) Result) []Result {
	out := make([]Result, n)
	jobs := make(chan int, n)
	for i := range n {
		jobs <- i
	}
	close(jobs)
	var wg sync.WaitGroup
	for range width {
		wg.Go(func() {
			for i := range jobs {
				out[i] = f(i)
			}
		})
	}
	wg.Wait()
	return out
}
func questions(path string) []Query {
	var qs []Query
	for line := range strings.Lines(read(lab + "/freeze/" + path)) {
		v := strings.Split(strings.TrimSpace(line), "\t")
		qs = append(qs, Query{v[0], v[1], v[2]})
	}
	return qs
}
func real(root string) Corpus {
	c := Corpus{Root: root, allowed: map[string]bool{}}
	for _, name := range []string{"specs", "tests"} {
		for line := range strings.Lines(read(lab + "/freeze/" + name)) {
			_, f, _ := strings.Cut(strings.TrimSpace(line), "\t")
			check(filepath.IsLocal(f), "scope")
			if name == "specs" {
				c.Docs = append(c.Docs, f)
				c.allowed[f] = true
			} else {
				c.Tests = append(c.Tests, f)
			}
		}
	}
	return c
}

type Record struct {
	Mention      mention
	Kind, Target string
}

func (e *Engine) records() []Record {
	var records []Record
	for _, b := range e.Index.Rows {
		for _, m := range mentions(b) {
			d, s := e.G.resolve(m)
			if s == "" {
				s = fmt.Sprintf("%s:%d", d.Path, d.Line)
			}
			records = append(records, Record{m, e.G.Edges[m], s})
		}
	}
	return records
}
func benchmark(c Corpus, dir string) {
	qs := questions("questions.tsv")
	out := json.NewEncoder(os.Stdout)
	for k, width := range []int{1, 4} {
		engines := map[string]*Engine{}
		for round := range 3 {
			for i := range methods {
				m := methods[(i+round*2+k*3)%len(methods)]
				b := Batch{Method: m, Width: width, Round: round}
				if round == 0 {
					e := &Engine{Corpus: c, Method: m}
					b.Setup = e.build()
					engines[m] = e
					if e.G != nil {
						data := must(json.Marshal(e.records()))
						check(os.WriteFile(fmt.Sprintf("%s/%s-%d.json", dir, m, width), data, 0600) == nil, "audit")
					}
				}
				start := time.Now()
				b.Rows = parallel(len(qs), width, func(i int) Result { return engines[m].retrieve(qs[(i+round)%len(qs)]) })
				b.WallMS = elapsed(start)
				errs := 0
				for _, r := range b.Rows {
					errs += len(r.Errors)
				}
				check(out.Encode(b) == nil, "save")
				fmt.Fprintf(os.Stderr, "%d %d %s setup %.1f ms wall %.1f ms errors %d\n", width, round, m, b.Setup.MS, b.WallMS, errs)
			}
		}
	}
}
func main() {
	root := must(os.Getwd())
	lab = root + "/.zazz/ephemeral/context-graph/links"
	dir := os.Args[2]
	check(strings.HasPrefix(dir, lab+"/run/") && filepath.Clean(dir) == dir, "output scope")
	switch os.Args[1] {
	case "peer":
		peers(dir)
	case "real":
		benchmark(real(root), dir)
	default:
		panic("mode")
	}
}
