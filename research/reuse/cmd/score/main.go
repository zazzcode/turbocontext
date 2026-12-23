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

type Batch struct {
	Mode                           string
	Round, Width, Dropped          int
	Wall, Setup, Checks, DiscardMS float64
	Rows, Rejected                 []Row
}

func peerKeys() map[string]Key {
	out := map[string]Key{}
	for row := range strings.Lines(read(dir + "peer-private.tsv")) {
		parts := strings.Fields(row)
		for i, id := range []string{"N", "S"} {
			helper, l, _ := strings.Cut(parts[1+i*2], ":")
			test := []string{"TestNorth", "TestSouth"}[i]
			doc := []string{"1. Northbound trains accept paper tickets. ", "2. Southbound trains accept mobile tickets. "}[i]
			at := fmt.Sprintf("rail/track_test.go:%d", 5+i)
			def := "rail/route.go:" + l + ":6"
			facts := []string{test + "=" + at, helper + "=" + def, "ref=" + at + ":32", "ref=" + def}
			if f := parts[2+i*2]; f != "-" {
				facts = append(facts, "ref=rail/"+f+":3:16")
			}
			slices.Sort(facts)
			out[parts[0]+id] = Key{prefix + "platform.md", prefix + "README.md:2", 3 + i, []string{doc + "`" + test + "`"}, facts}
		}
	}
	return out
}

type Stats struct {
	Total, Exact, Errors, Wrong, Calls, RPC, Tokens, Drops int
	Wall, Setup, Checks, Discard                           float64
	Times                                                  []float64
}

func main() {
	d := os.Args[1]
	docs(d)
	meter := must(tokenizer.Get(tokenizer.O200kBase))
	report := must(os.Create(d + "/grades.tsv"))
	defer report.Close()
	fmt.Fprintln(report, "case\tmode\twidth\tround\tid\texact\terrors\tvisible\tms\tfacts")
	base := map[string]string{}
	for _, kind := range []string{"real", "peer"} {
		gold := keys()
		peer := kind == "peer"
		if peer {
			gold = peerKeys()
		}
		stats := map[string]*Stats{}
		seen := map[string]bool{}
		for line := range strings.Lines(read(d + "/" + kind + ".jsonl")) {
			var b Batch
			assert(json.Unmarshal([]byte(line), &b) == nil, "batch")
			group := fmt.Sprintf("%s-%d", b.Mode, b.Width)
			key := fmt.Sprint(group, b.Round)
			assert(!seen[key], "duplicate")
			seen[key] = true
			if !peer {
				if b.Round == 0 {
					group += "-fresh"
				} else {
					group += "-reused"
				}
			}
			if stats[group] == nil {
				stats[group] = &Stats{}
			}
			s := stats[group]
			s.Wall += b.Wall
			s.Setup += b.Setup
			s.Checks += b.Checks
			s.Drops += b.Dropped
			s.Discard += b.DiscardMS
			assert(len(b.Rows) == map[bool]int{true: 4, false: 12}[peer], group)
			counts := map[string]int{}
			for _, r := range b.Rows {
				id := r.ID
				if peer {
					id = fmt.Sprint(b.Round) + id
				}
				counts[id]++
				k, ok := gold[id]
				assert(ok, "unknown")
				g := grade(r, k)
				s.Total++
				if g.Exact {
					s.Exact++
				} else if len(r.Errors) > 0 {
					s.Errors++
				} else {
					s.Wrong++
				}
				if !peer {
					if v, ok := base[id]; ok {
						assert(v == r.Answer, "answer drift ", id)
					} else {
						base[id] = r.Answer
					}
				}
				s.Calls += r.Calls
				s.RPC += r.RPC
				tokens := must(meter.Count(r.Answer))
				s.Tokens += tokens
				s.Times = append(s.Times, r.MS)
				fmt.Fprintf(report, "%s\t%s\t%d\t%d\t%s\t%t\t%d\t%d\t%.3f\t%s\n", kind, b.Mode, b.Width, b.Round, id, g.Exact, len(r.Errors), tokens, r.MS, strings.Join(r.Facts, " "))
			}
			for _, count := range counts {
				assert(count == map[bool]int{true: 2, false: 1}[peer], "repeated id")
			}
		}
		assert(len(seen) == map[bool]int{true: 32, false: 16}[peer], "missing batches")
		fmt.Println(kind, "group exact/total errors wrong procs rpc visible/exact p95ms wallms exact/s setupms checksms dropped discardms")
		var groups []string
		for k := range stats {
			groups = append(groups, k)
		}
		slices.Sort(groups)
		for _, k := range groups {
			s := stats[k]
			slices.Sort(s.Times)
			fmt.Printf("%s %d/%d %d %d %d %d %.2f %.2f %.2f %.2f %.2f %.2f %d %.1f\n", k, s.Exact, s.Total, s.Errors, s.Wrong, s.Calls, s.RPC, float64(s.Tokens)/float64(s.Exact), s.Times[int(math.Ceil(.95*float64(s.Total)))-1], s.Wall, 1000*float64(s.Exact)/s.Wall, s.Setup, s.Checks, s.Drops, s.Discard)
		}
	}
}
