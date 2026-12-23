package main

import (
	"fmt"
	"maps"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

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

func (s *Store) add(f, data string) {
	lines := strings.Split(data, "\n")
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
func build(snapshot files) *Store {
	s := &Store{docs: map[string]bool{}, posts: map[string][]int{}, heads: map[string][]int{}, in: map[string][]string{}, out: map[int][]Edge{}}
	for _, f := range slices.Sorted(maps.Keys(snapshot)) {
		if strings.HasSuffix(f, ".md") {
			s.docs[f] = true
			s.add(f, snapshot[f])
		}
	}
	for i, p := range s.sections {
		s.sections[i].Raw = strings.Join(p.Body, "\n")
		for w := range terms(s.sections[i].Raw) {
			s.posts[w] = append(s.posts[w], i)
		}
		for w := range terms(p.Heading) {
			s.heads[w] = append(s.heads[w], i)
		}
		{
			for _, edge := range s.edges(i) {
				s.out[i] = append(s.out[i], edge)
				s.in[edge.Target] = append(s.in[edge.Target], fmt.Sprintf("%s:%d", edge.Source, edge.Line))
			}
		}
	}
	return s
}
func (s *Store) find(q string) (int, int) {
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
	return best, score
}

func (s *Store) doc(q Query) Answer {
	i, score := s.find(q.Query)
	if score == 0 {
		return Answer{Status: "none"}
	}
	if i < 0 {
		return Answer{Status: "ambiguous"}
	}
	p := s.sections[i]
	a := Answer{Status: "ok", At: p.loc(), Heading: p.Heading}
	switch q.Op {
	case "in":
		a.Links = slices.Clone(s.in[p.Anchor])
	case "follow":
		filter := terms(q.Label)
		if q.Label != "" && len(filter) == 0 {
			return failure("use longer link words")
		}
		for _, edge := range s.out[i] {
			ok := true
			label := terms(edge.Label)
			for w := range filter {
				if !label[w] {
					ok = false
					break
				}
			}
			if ok {
				a.Links = append(a.Links, fmt.Sprintf("%d=%s", edge.Line, edge.Target))
			}
		}
	}
	slices.Sort(a.Links)
	return a
}
