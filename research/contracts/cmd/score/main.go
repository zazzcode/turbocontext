package main

import (
	"encoding/json"
	"fmt"
	"github.com/tiktoken-go/tokenizer"
	"math"
	"os"
	"slices"
	"strings"
)

type Setup struct {
	MS                                          float64
	HeapDelta, BridgeRSS, Blocks, Owners, Calls int
	Kinds                                       map[string]int
}
type Batch struct {
	Method       string
	Width, Round int
	Setup        Setup
	WallMS       float64
	Rows         []Row
}
type Stat struct {
	Count, Exact, Errors, Calls, Stream, Visible, Missing, Extra, Docs, Owners, Facts, Rejects, FalsePos int
	MS                                                                                                   float64
	Durations, Search, Rate                                                                              []float64
	Failed                                                                                               map[string]bool
}

var meter = must(tokenizer.Get(tokenizer.O200kBase))

func tokens(s string) int {
	if s == "" {
		return 0
	}
	return must(meter.Count(s))
}
func p95(d []float64) float64 { slices.Sort(d); return d[int(math.Ceil(float64(len(d))*.95))-1] }
func (s *Stat) add(r Row, k Key) {
	g := grade(r, k)
	s.Count++
	s.Missing += g.Missing
	s.Extra += g.Extra
	if g.Doc {
		s.Docs++
	}
	if g.Owner {
		s.Owners++
	}
	if g.Facts {
		s.Facts++
	}
	if g.Exact {
		s.Exact++
	} else {
		s.Failed[r.ID] = true
	}
	if k.Doc == "" && g.Exact {
		s.Rejects++
	}
	if !g.Doc && r.Block.Path != "" {
		s.FalsePos++
	}
	s.Errors += len(r.Errors)
	s.Calls += r.Calls
	s.Durations = append(s.Durations, r.MS)
	s.Search = append(s.Search, r.SearchMS)
	s.Visible += tokens(r.Answer)
	for _, part := range r.Streams {
		s.Stream += tokens(part)
	}
}
func names(m map[string]bool) string {
	var a []string
	for k := range m {
		a = append(a, k)
	}
	slices.Sort(a)
	return strings.Join(a, ", ")
}

var methods = []string{"awk", "rg", "go", "flat", "light", "graphify"}

func score(d string, gold map[string]Key) {
	fmt.Println("# Frozen contract replay")
	stats := map[string]*Stat{}
	seen := map[string]bool{}
	answers := map[string]string{}
	fmt.Println("\n## Setup\n\n| Workers | Method | ms | Retained MiB | Bridge peak MiB | Setup calls | Blocks | Owners |\n|---:|---|---:|---:|---:|---:|---:|---:|")
	detail := must(os.Create(d + "/grades.tsv"))
	defer detail.Close()
	fmt.Fprintln(detail, "method\twidth\tround\tid\texact\tdoc\towner\tfacts\tmissing\textra\tcalls\terrors\tstreams\tvisible\tms\tsearch_ms\tpassage\tresolved")
	for row := range strings.Lines(read(d + "/raw.jsonl")) {
		var b Batch
		assert(json.Unmarshal([]byte(row), &b) == nil, "decode")
		batchID := fmt.Sprint(b.Method, b.Width, b.Round)
		assert(!seen[batchID] && len(b.Rows) == 16 && b.Round >= 0 && b.Round <= 2, "batch ", batchID)
		seen[batchID] = true
		k := fmt.Sprint(b.Width, b.Round > 0, b.Method)
		if stats[k] == nil {
			stats[k] = &Stat{Failed: map[string]bool{}}
		}
		s := stats[k]
		if b.Setup.Blocks > 0 {
			p := b.Setup
			fmt.Printf("| %d | %s | %.1f | %.2f | %.2f | %d | %d | %d |\n", b.Width, b.Method, p.MS, float64(p.HeapDelta)/1048576, float64(p.BridgeRSS)/1048576, p.Calls, p.Blocks, p.Owners)
		}
		exact := s.Exact
		ids := map[string]bool{}
		for _, r := range b.Rows {
			key, ok := gold[r.ID]
			assert(ok && !ids[r.ID] && !strings.HasPrefix(r.ID, "F"), r.ID)
			ids[r.ID] = true
			stream := s.Stream
			s.add(r, key)
			g := grade(r, key)
			fmt.Fprintf(detail, "%s\t%d\t%d\t%s\t%t\t%t\t%t\t%t\t%d\t%d\t%d\t%d\t%d\t%d\t%.3f\t%.3f\t%s:%d\t%s\n", b.Method, b.Width, b.Round, r.ID, g.Exact, g.Doc, g.Owner, g.Facts, g.Missing, g.Extra, r.Calls, len(r.Errors), s.Stream-stream, tokens(r.Answer), r.MS, r.SearchMS, r.Block.Path, r.Block.Start, strings.Join(r.Facts, " "))
			keyid := b.Method + r.ID
			if prior, ok := answers[keyid]; ok && prior != r.Answer {
				fmt.Fprintln(os.Stderr, "changed output", keyid, b.Width, b.Round)
			}
			answers[keyid] = r.Answer
		}
		ms := b.WallMS + b.Setup.MS
		s.MS += ms
		s.Rate = append(s.Rate, 1000*float64(s.Exact-exact)/ms)
	}
	assert(len(seen) == 36, "expected 36 batches")
	outputCheck(answers)
	for _, warm := range []bool{false, true} {
		title := "Fresh including setup"
		if warm {
			title = "Reused, two repeats"
		}
		fmt.Printf("\n## %s\n\n", title)
		fmt.Println("| Width | Route | Exact | Passage | Wrong passage | No match correct | Missing lines | Extra lines | Errors | Calls | Child tokens per exact | Visible per exact | Search p95 ms | Task p95 ms | Wall s | Exact/s | Batch rates | Misses |\n|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|---|")
		for _, w := range []int{1, 4} {
			for _, m := range methods {
				s := stats[fmt.Sprint(w, warm, m)]
				ok := float64(s.Exact)
				fmt.Printf("| %d | %s | %d/%d | %d | %d | %d | %d | %d | %d | %d | %.1f | %.1f | %.2f | %.1f | %.2f | %.2f | %.2f | %s |\n", w, m, s.Exact, s.Count, s.Docs, s.FalsePos, s.Rejects, s.Missing, s.Extra, s.Errors, s.Calls, float64(s.Stream)/ok, float64(s.Visible)/ok, p95(s.Search), p95(s.Durations), s.MS/1000, 1000*ok/s.MS, s.Rate, names(s.Failed))
			}
		}
	}
	for _, w := range []string{"1", "4"} {
		audit(d, w, gold)
	}
}
func main() {
	d := os.Args[1]
	gold := keys()
	score(d, gold)
	if len(os.Args) > 2 {
		peerScore(os.Args[2], gold)
	}
}

// Compare rendered bytes separately from the structured grading result.
func outputCheck(answers map[string]string) {
	fmt.Println("\n## Visible output against the flat control\n\n| Method | Identical answers | Tokens per 16 |\n|---|---:|---:|")
	for _, m := range methods {
		count, identical, total := 0, 0, 0
		for id, answer := range answers {
			if strings.HasPrefix(id, "flat") {
				got, ok := answers[m+strings.TrimPrefix(id, "flat")]
				assert(ok, "missing comparison")
				if answer == got {
					identical++
				}
				total += tokens(got)
				count++
			}
		}
		assert(count == 16, "comparison set")
		fmt.Printf("| %s | %d | %d |\n", m, identical, total)
	}
}
