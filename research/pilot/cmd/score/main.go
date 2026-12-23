package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"slices"
	"strings"
)

type row struct {
	ID                                                                              string
	Calls, Tokens, Rendered, Verified, MissingLines, ExtraLines, Errors, Unresolved int
	Complete, Exact                                                                 bool
	MS                                                                              float64
}
type batch struct {
	Method       string
	Width, Round int
	WallMS       float64
	Rows         []row
}
type build struct {
	Method                     string
	MS                         float64
	Declarations, Edges, Bytes int
	Confidence                 map[string]int
}

func main() {
	var r struct {
		Freeze  string
		Builds  []build
		Batches []batch
	}
	if err := json.NewDecoder(os.Stdin).Decode(&r); err != nil {
		panic(err)
	}
	if r.Freeze != "3fec4bd954813f346d28fecbb54f23fc67740e178edd3dba7203409fa35fa0fd" || len(r.Batches) != 30 || len(r.Builds) != 2 {
		panic("unexpected run")
	}
	fmt.Print("# Graph extension scorecard\n\n")
	costs := map[string]float64{}
	for _, b := range r.Builds {
		fmt.Printf("- %s built %d usable links against %d test declarations in %.1f ms. Serialized edge candidates used %d bytes. Confidence counts were %v.\n", b.Method, b.Edges, b.Declarations, b.MS, b.Bytes, b.Confidence)
		costs[b.Method] = b.MS
	}
	fmt.Print("\nStreams count all captured tool stdout and stderr. Rendered counts the document output with compact verified citations. Both are O200k tokens per complete task including misses in the numerator. Calls include the lookup, optional rg locator and gopls. The graph build is a setup phase. Cold wall time charges one build per first batch. Warm batches reuse it. Rates are complete tasks per second. p95 covers all task attempts. No OS cache flush.\n")
	methods := []string{"awk", "rg", "go", "light", "graphify"}
	for _, first := range []bool{true, false} {
		if first {
			fmt.Print("\n## First batches with builds\n\n")
		} else {
			fmt.Print("\n## Two repeated batches per width\n\n")
		}
		fmt.Println("| Workers | Route | Complete | Exact | Verified | Calls | Errors | Streams | Rendered | p95 ms | Wall s | Rate | Missed tasks |")
		fmt.Println("| ---: | --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | --- |")
		for _, w := range []int{1, 2} {
			for _, m := range methods {
				var ms []float64
				var missed []string
				wall := 0.
				if first {
					wall = costs[m]
				}
				n, correct, exact, verified, calls, errs, tok, out := 0, 0, 0, 0, 0, 0, 0, 0
				for _, b := range r.Batches {
					if b.Width != w || b.Method != m || (b.Round == 0) != first {
						continue
					}
					wall += b.WallMS
					for _, a := range b.Rows {
						n++
						if a.Complete {
							correct++
						} else if !slices.Contains(missed, a.ID) {
							missed = append(missed, a.ID)
						}
						if a.Exact {
							exact++
						}
						verified += a.Verified
						calls += a.Calls
						errs += a.Errors
						tok += a.Tokens
						out += a.Rendered
						ms = append(ms, a.MS)
					}
				}
				if first && n != 8 || !first && n != 16 {
					panic("missing rows")
				}
				slices.Sort(ms)
				per := func(t int) string {
					if correct == 0 {
						return "—"
					}
					return fmt.Sprintf("%.1f", float64(t)/float64(correct))
				}
				fmt.Printf("| %d | %s | %d/%d | %d | %d | %d | %d | %s | %s | %.0f | %.2f | %.2f | %s |\n", w, m, correct, n, exact, verified, calls, errs, per(tok), per(out), ms[int(math.Ceil(.95*float64(n)))-1], wall/1000, 1000*float64(correct)/wall, strings.Join(missed, ", "))
			}
		}
	}
}
