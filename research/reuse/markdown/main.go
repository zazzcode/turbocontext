package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
)

const base = ".zazz/ephemeral/context-graph/reuse/mdfreeze/"

func read(f string) string {
	data, err := os.ReadFile(f)
	if err != nil {
		panic(err)
	}
	return string(data)
}

var word = regexp.MustCompile("[a-z0-9]{4,}")

func terms(s string) map[string]bool {
	out := map[string]bool{}
	for _, w := range word.FindAllString(strings.ToLower(s), -1) {
		switch w {
		case "where", "what", "when", "which", "from", "that", "with", "does", "should", "through", "would", "could", "will", "their", "have", "about", "this":
			continue
		}
		out[w] = true
	}
	return out
}

type Section struct {
	Path, Heading, Anchor, Raw string
	Line                       int
	Body                       []string
}

func (s Section) loc() string { return fmt.Sprintf("%s:%d", s.Path, s.Line) }

type Edge struct {
	Label, Source, Target string
	Line                  int
}
type Store struct {
	docs         map[string]bool
	sections     []Section
	posts, heads map[string][]int
	in           map[string][]string
	out          map[int][]Edge
}

var heading = regexp.MustCompile(`^#{1,6} (.+)$`)
var slug = regexp.MustCompile(`[^a-z0-9_ -]`)
var link = regexp.MustCompile(`\[([^\[\]]*)\]\(([^ )]+\.md)(#[^ )]*)?\)`)

func (s *Store) add(f string) {
	lines := strings.Split(read(f), "\n")
	var part *Section
	fence := ""
	for i, l := range lines {
		text := strings.TrimSpace(l)
		if fence != "" {
			if strings.HasPrefix(text, fence) {
				fence = ""
			}
			if part != nil {
				part.Body = append(part.Body, "")
			}
			continue
		}
		if strings.HasPrefix(text, "~~~") || strings.HasPrefix(text, "```") {
			fence = text[:3]
			l = ""
		}
		if v := heading.FindStringSubmatch(l); v != nil {
			a := strings.ReplaceAll(slug.ReplaceAllString(strings.ToLower(v[1]), ""), " ", "-")
			s.sections = append(s.sections, Section{Path: f, Line: i + 1, Heading: v[1], Anchor: f + "#" + a})
			part = &s.sections[len(s.sections)-1]
		}
		if part != nil {
			part.Body = append(part.Body, l)
		}
	}
}
func (s *Store) edges(i int) []Edge {
	p := s.sections[i]
	var out []Edge
	for j, l := range p.Body {
		if !strings.Contains(l, "](") {
			continue
		}
		for _, v := range link.FindAllStringSubmatch(l, -1) {
			f := filepath.Join(filepath.Dir(p.Path), v[2])
			if s.docs[f] && !strings.Contains(v[2], ":") && filepath.IsLocal(f) {
				out = append(out, Edge{v[1], p.Path, f + v[3], p.Line + j})
			}
		}
	}
	return out
}
func build(graph bool) *Store {
	s := &Store{docs: map[string]bool{}, posts: map[string][]int{}, heads: map[string][]int{}}
	for row := range strings.Lines(read(base + "manifest")) {
		_, f, _ := strings.Cut(strings.TrimSpace(row), "\t")
		s.docs[f] = true
		s.add(f)
	}
	if graph {
		s.in = map[string][]string{}
		s.out = map[int][]Edge{}
	}
	for i, p := range s.sections {
		s.sections[i].Raw = strings.Join(p.Body, "\n")
		for w := range terms(s.sections[i].Raw) {
			s.posts[w] = append(s.posts[w], i)
		}
		for w := range terms(p.Heading) {
			s.heads[w] = append(s.heads[w], i)
		}
		if graph {
			for _, edge := range s.edges(i) {
				s.out[i] = append(s.out[i], edge)
				s.in[edge.Target] = append(s.in[edge.Target], fmt.Sprintf("%s:%d", edge.Source, edge.Line))
			}
		}
	}
	return s
}
func (s *Store) find(q string) int {
	rank := make([]int, len(s.sections))
	hits := make([]int, len(rank))
	for w := range terms(q) {
		for _, i := range s.posts[w] {
			rank[i]++
			hits[i]++
		}
		for _, i := range s.heads[w] {
			rank[i] += 2
		}
	}
	best, score := -1, 0
	for i, n := range rank {
		if hits[i] < 2 {
			continue
		}
		if n > score {
			best = i
			score = n
		} else if n == score {
			best = -1
		}
	}
	return best
}
func (s *Store) ask(q []string) string {
	i := s.find(q[2])
	if i < 0 {
		return "none"
	}
	p := s.sections[i]
	var extra []string
	switch q[1] {
	case "follow":
		edges := s.out[i]
		if s.out == nil {
			edges = s.edges(i)
		}
		for _, edge := range edges {
			ok := true
			for w := range terms(q[3]) {
				if !terms(edge.Label)[w] {
					ok = false
				}
			}
			if ok {
				extra = append(extra, fmt.Sprintf("%d=%s", edge.Line, edge.Target))
			}
		}
	case "in":
		if s.in != nil {
			extra = slices.Clone(s.in[p.Anchor])
		} else {
			for j, v := range s.sections {
				if !strings.Contains(v.Raw, filepath.Base(p.Anchor)) {
					continue
				}
				for _, edge := range s.edges(j) {
					if edge.Target == p.Anchor {
						extra = append(extra, fmt.Sprintf("%s:%d", edge.Source, edge.Line))
					}
				}
			}
		}
	}
	slices.Sort(extra)
	return strings.TrimSpace(p.loc() + " " + strings.Join(extra, " "))
}

type Result struct {
	ID, Op, Answer string
	US             float64
}
type Batch struct {
	Graph           bool
	Round, Sections int
	Build, Wall     float64
	Rows            []Result
}

func main() {
	var questions [][]string
	for line := range strings.Lines(read(base + "questions.tsv")) {
		questions = append(questions, strings.Split(strings.TrimSpace(line), "\t"))
	}
	stores := map[bool]*Store{}
	for round := 0; round <= 100; round++ {
		for arm := range 2 {
			graph := (arm+round)%2 == 1
			b := Batch{Graph: graph, Round: round, Rows: make([]Result, len(questions))}
			if round == 0 {
				t := time.Now()
				stores[graph] = build(graph)
				b.Build = float64(time.Since(t)) / 1e6
			}
			s := stores[graph]
			b.Sections = len(s.sections)
			t := time.Now()
			var wg sync.WaitGroup
			for k := range 4 {
				wg.Go(func() {
					for i := k; i < len(questions); i += 4 {
						q := questions[(i+round)%len(questions)]
						start := time.Now()
						a := s.ask(q)
						b.Rows[i] = Result{q[0], q[1], a, float64(time.Since(start)) / 1e3}
					}
				})
			}
			wg.Wait()
			b.Wall = float64(time.Since(t)) / 1e6
			if err := json.NewEncoder(os.Stdout).Encode(b); err != nil {
				panic(err)
			}
		}
	}
}
