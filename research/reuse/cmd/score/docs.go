package main

import (
	"encoding/json"
	"fmt"
	"github.com/tiktoken-go/tokenizer"
	"math"
	"slices"
	"strings"
)

func docs(d string) {
	gold := map[string]string{}
	for row := range strings.Lines(read(".zazz/ephemeral/context-graph/reuse/mdfreeze/private.tsv")) {
		parts := strings.Fields(row)
		gold[parts[0]] = strings.Join(parts[1:], " ")
	}
	type Batch struct {
		Graph           bool
		Round, Sections int
		Build, Wall     float64
		Rows            []struct {
			ID, Op, Answer string
			US             float64
		}
	}
	type Stats struct {
		Build, Cold, Elapsed              float64
		Count, Correct, Visible, Sections int
		Times                             map[string][]float64
	}
	stats := map[bool]*Stats{}
	seen := map[string]bool{}
	meter := must(tokenizer.Get(tokenizer.O200kBase))
	first := map[string]string{}
	for line := range strings.Lines(read(d + "/md.jsonl")) {
		var b Batch
		assert(json.Unmarshal([]byte(line), &b) == nil && len(b.Rows) == len(gold), "md batch")
		id := fmt.Sprint(b.Graph, b.Round)
		assert(!seen[id], "duplicate")
		seen[id] = true
		if b.Round == 0 {
			stats[b.Graph] = &Stats{Build: b.Build, Cold: b.Wall, Sections: b.Sections, Times: map[string][]float64{}}
		}
		s := stats[b.Graph]
		if b.Round > 0 {
			s.Elapsed += b.Wall
		}
		ids := map[string]bool{}
		for _, r := range b.Rows {
			assert(!ids[r.ID], "duplicate")
			ids[r.ID] = true
			if a, ok := first[r.ID]; ok {
				assert(a == r.Answer, "unstable ", r.ID)
			} else {
				first[r.ID] = r.Answer
			}
			if b.Round == 0 {
				s.Visible += must(meter.Count(r.Answer))
			} else {
				s.Times[r.Op] = append(s.Times[r.Op], r.US)
			}
			s.Count++
			if r.Answer == gold[r.ID] {
				s.Correct++
			}
		}
	}
	assert(len(seen) == 202, "md run")
	for _, g := range []bool{false, true} {
		s := stats[g]
		fmt.Printf("links=%t sections=%d correct=%d/%d visible/batch=%d setup=%.3f ms first=%.3f ms warm mean=%.3f ms\n", g, s.Sections, s.Correct, s.Count, s.Visible, s.Build, s.Cold, s.Elapsed/100)
		for _, op := range []string{"find", "follow", "in"} {
			arr := s.Times[op]
			slices.Sort(arr)
			fmt.Printf("%s median %.2f p95 %.2f us\n", op, arr[len(arr)/2], arr[int(math.Ceil(float64(len(arr))*.95))-1])
		}
	}
}
