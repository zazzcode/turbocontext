// Command turbocontext searches Markdown and resolves Go identifiers in saved files.
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
)

type Query struct {
	ID    string `json:"id,omitempty"`
	Op    string `json:"op"`
	Query string `json:"query"`
	Label string `json:"label,omitempty"`
}
type Answer struct {
	ID      string   `json:"id,omitempty"`
	Status  string   `json:"status"`
	At      string   `json:"at,omitempty"`
	Heading string   `json:"heading,omitempty"`
	Name    string   `json:"name,omitempty"`
	Links   []string `json:"links,omitempty"`
	Error   string   `json:"error,omitempty"`
}

func failure(s string) Answer { return Answer{Status: "error", Error: s} }

type files map[string]string
type worker struct {
	root   string
	scope  []string
	last   files
	docs   *Store
	lang   language
	server resolver
}

func (w *worker) shutdown() {
	if w.server != nil {
		w.server.close()
		w.server = nil
	}
}
func (w *worker) batch(qs []Query) ([]Answer, error) {
	for range 2 {
		before, err := snapshot(w.root, w.scope, w.lang)
		if err != nil {
			w.shutdown()
			return nil, err
		}
		if !maps.Equal(before, w.last) {
			w.shutdown()
			w.docs = nil
			w.last = before
		}
		var backendErr error
		for _, q := range qs {
			if q.Op == "definition" || q.Op == "references" {
				if w.server == nil && backendErr == nil {
					w.server, backendErr = w.lang.open(w.root, before)
				}
			} else if w.docs == nil && (q.Op == "find" || q.Op == "in" || q.Op == "follow") {
				w.docs = build(before)
			}
		}
		out := make([]Answer, len(qs))
		var wg sync.WaitGroup
		for k := range min(4, len(qs)) {
			wg.Go(func() {
				for i := k; i < len(qs); i += 4 {
					q := qs[i]
					switch q.Op {
					case "find", "in", "follow":
						out[i] = w.docs.doc(q)
					case "definition", "references":
						if backendErr != nil {
							out[i] = failure(backendErr.Error())
						} else {
							out[i] = w.server.resolve(q, before)
						}
					default:
						out[i] = failure("unknown operation")
					}
					out[i].ID = q.ID
				}
			})
		}
		wg.Wait()
		after, err := snapshot(w.root, w.scope, w.lang)
		if err != nil {
			w.shutdown()
			return nil, err
		}
		if maps.Equal(before, after) {
			if slices.ContainsFunc(out, func(a Answer) bool { return a.Status == "error" }) {
				w.shutdown()
			}
			return out, nil
		}
		w.shutdown()
		w.last = nil
		w.docs = nil
	}
	return nil, fmt.Errorf("files changed repeatedly, batch discarded")
}
func run() error {
	scope := flag.String("scope", ".", "comma-separated local files or folders. Dot means top-level files only")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "Usage: turbocontext [-scope .,docs] find|in|follow QUESTION [LABEL] | definition|references FILE:LINE:COLUMN | batch\nBatch reads one JSON array per line. Use a trusted checkout. All paths relative to current root.")
		flag.PrintDefaults()
	}
	flag.Parse()
	args := flag.Args()
	if len(args) == 0 {
		flag.Usage()
		return fmt.Errorf("operation required")
	}
	wd, err := os.Getwd()
	if err != nil {
		return err
	}
	root, err := filepath.EvalSymlinks(wd)
	if err != nil {
		return err
	}
	w := worker{root: root, lang: goLanguage{}, scope: strings.Split(*scope, ",")}
	defer w.shutdown()
	enc := json.NewEncoder(os.Stdout)
	if args[0] == "batch" && len(args) == 1 {
		sc := bufio.NewScanner(os.Stdin)
		sc.Buffer(nil, 1<<20)
		for sc.Scan() {
			var q []Query
			if err := json.Unmarshal(sc.Bytes(), &q); err != nil || len(q) < 1 || len(q) > 128 {
				return fmt.Errorf("expected a JSON array of 1 to 128 requests")
			}
			out, err := w.batch(q)
			if err != nil {
				return err
			}
			if err := enc.Encode(out); err != nil {
				return err
			}
		}
		return sc.Err()
	}
	if len(args) != 2 && !(args[0] == "follow" && len(args) == 3) {
		return fmt.Errorf("invalid arguments, try -help")
	}
	q := Query{Op: args[0], Query: args[1]}
	if len(args) == 3 {
		q.Label = args[2]
	}
	out, err := w.batch([]Query{q})
	if err != nil {
		return err
	}
	if out[0].Status == "error" {
		return fmt.Errorf("%s", out[0].Error)
	}
	return enc.Encode(out[0])
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
}
