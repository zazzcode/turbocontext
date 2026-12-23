package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
)

var lab string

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

func write(f, data string) {
	check(os.MkdirAll(filepath.Dir(f), 0700) == nil, "fixture directory")
	check(os.WriteFile(f, []byte(data), 0600) == nil, "fixture write")
}
func seed(root string) {
	check(os.Mkdir(root, 0700) == nil, "refuse to reuse fixture")
	file, body := "", ""
	for line := range strings.Lines(read(lab + "/freeze/fixture.txt")) {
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

func changed(a, b map[string]string) []string {
	var diff []string
	for f, v := range a {
		if b[f] != v {
			diff = append(diff, f)
		}
	}
	for f := range b {
		if _, ok := a[f]; !ok {
			diff = append(diff, f)
		}
	}
	slices.Sort(diff)
	return diff
}
func stamp(root string, files []string) map[string]string {
	hashes := map[string]string{}
	for _, f := range files {
		hashes[f] = digest(read(filepath.Join(root, f)))
	}
	return hashes
}
func flat(c Corpus) *Engine {
	e := &Engine{Corpus: c, Method: "flat", Index: newIndex()}
	for _, f := range c.Docs {
		blocks(f, read(filepath.Join(c.Root, f)), e.Index.add)
	}
	return e
}

type Batch struct {
	Mode                           string
	Width, Round, Dropped          int
	Wall, Setup, Checks, DiscardMS float64
	Rows, Rejected                 []Result
	Changes                        []string
}

func emit(b Batch) {
	check(json.NewEncoder(os.Stdout).Encode(b) == nil, "save")
	errs, rpc := 0, 0
	for _, r := range b.Rows {
		errs += len(r.Errors)
		rpc += r.RPC
	}
	fmt.Fprintf(os.Stderr, "%s %d %d %.1f ms %d errors %d RPC\n", b.Mode, b.Width, b.Round, b.Wall, errs, rpc)
}
func bench(root string) {
	c := real(root)
	files := slices.Clone(c.Docs)
	for s := range strings.Lines(read(lab + "/freeze/go-scope")) {
		_, f, _ := strings.Cut(strings.TrimSpace(s), "\t")
		files = append(files, f)
	}
	qs := questions("questions.tsv")
	initial := stamp(root, files)
	for k, w := range []int{1, 4} {
		var engines [2]*Engine
		for round := range 4 {
			for j := range 2 {
				i := (j + k + round) % 2
				b := Batch{Mode: []string{"cli", "shared"}[i], Width: w, Round: round}
				start := time.Now()
				check(len(changed(initial, stamp(root, files))) == 0, "drift before")
				b.Checks = elapsed(start)
				if round == 0 {
					t := time.Now()
					engines[i] = flat(c)
					if i == 1 {
						engines[i].server = openServer(root)
					}
					b.Setup = elapsed(t)
				}
				b.Rows = parallel(len(qs), w, func(p int) Result { return engines[i].retrieve(qs[(p+round)%len(qs)]) })
				t := time.Now()
				check(len(changed(initial, stamp(root, files))) == 0, "drift after")
				b.Checks += elapsed(t)
				b.Wall = elapsed(start)
				emit(b)
			}
		}
		engines[1].server.close()
	}
}
func edit(root string, i int) {
	f := root + "/rail/"
	switch i {
	case 1:
		replaceSame(f+"peer.go", "north()", "south()")
	case 2:
		replaceSame(f+"route.go", "func north() {}\nfunc south() {}", "func south() {}\nfunc north() {}")
	case 3:
		check(os.Rename(f+"peer.go", f+"other.go") == nil, "move")
	case 4:
		write(f+"new.go", "package rail\n\nfunc spare() { north() }\n")
	case 5:
		check(os.Remove(f+"other.go") == nil, "remove fixture caller")
	case 6:
		replaceSame(f+"track_test.go", "north() }\nfunc TestSouth(t *testing.T) { south()", "south() }\nfunc TestSouth(t *testing.T) { north()")
	case 7:
		write(f+"route.go", "\n"+read(f+"route.go"))
	}
}
func snapshot(c Corpus) map[string]string {
	files := append(slices.Clone(c.Docs), "go.mod")
	for _, d := range must(os.ReadDir(c.Root + "/rail")) {
		files = append(files, "rail/"+d.Name())
	}
	return stamp(c.Root, files)
}
func peers(dir string) {
	qs := questions("peer.tsv")
	for _, mode := range []string{"cli", "silent", "notify", "restart"} {
		c := Corpus{Root: dir + "/rail-" + mode, Docs: []string{specDir + "README.md", specDir + "platform.md"}, Tests: []string{"rail/track_test.go"}, allowed: map[string]bool{}}
		for _, d := range c.Docs {
			c.allowed[d] = true
		}
		seed(c.Root)
		var prev map[string]string
		var e *Engine
		for i := range 8 {
			if i < 7 {
				edit(c.Root, i)
			}
			b := Batch{Mode: mode, Width: 4, Round: i}
			start := time.Now()
			for attempt := range 2 {
				t := time.Now()
				now := snapshot(c)
				b.Checks += elapsed(t)
				t = time.Now()
				b.Changes = changed(prev, now)
				if e == nil {
					e = flat(c)
					if mode != "cli" {
						e.server = openServer(c.Root)
					}
				} else if len(b.Changes) > 0 {
					switch mode {
					case "notify":
						e.server.update(prev, now)
					case "restart":
						e.server.close()
						e.server = openServer(c.Root)
					}
				}
				b.Setup += elapsed(t)
				prev = now
				b.Rows = parallel(4, 4, func(p int) Result { return e.retrieve(qs[p%2]) })
				if i == 7 && attempt == 0 {
					edit(c.Root, 7)
				}
				t = time.Now()
				diff := changed(now, snapshot(c))
				b.Checks += elapsed(t)
				if len(diff) == 0 {
					break
				}
				check(attempt == 0, "repeated drift")
				b.Dropped = len(b.Rows)
				b.Rejected = b.Rows
				b.DiscardMS = elapsed(start)
			}
			b.Wall = elapsed(start)
			emit(b)
		}
		e.server.close()
	}
}
func main() {
	root := must(os.Getwd())
	lab = root + "/.zazz/ephemeral/context-graph/reuse"
	folder := os.Args[2]
	check(filepath.Clean(folder) == folder && strings.HasPrefix(folder, lab+"/run/"), "bad output")
	switch os.Args[1] {
	case "real":
		bench(root)
	case "peer":
		peers(folder)
	default:
		panic("mode")
	}
}
