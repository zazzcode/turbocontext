package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

const prefix = ".zazz/specifications/"
const dir = ".zazz/ephemeral/context-graph/links/freeze/"

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}
func assert(ok bool, v ...any) {
	if !ok {
		panic(fmt.Sprint(v...))
	}
}
func read(path string) string { return string(must(os.ReadFile(path))) }
func n(s string) int          { return must(strconv.Atoi(s)) }

type Key struct {
	Doc, Owner   string
	First        int
	Lines, Facts []string
}
type Row struct {
	ID, Answer, Owner, Outcome string
	Block                      struct {
		Path  string
		Start int
		Lines []string
	}
	Facts, Streams, Errors []string
	Calls                  int
	MS, SearchMS           float64
}

func refs(name, raw string) []string {
	out := []string{name}
	for _, v := range strings.Fields(raw) {
		f, locs, _ := strings.Cut(v, ":")
		for _, p := range strings.Split(locs, ",") {
			out = append(out, "ref="+f+":"+p)
		}
	}
	return out
}
func keys() map[string]Key {
	data := map[string]Key{}
	for _, set := range []string{"private.tsv", "peer-private.tsv"} {
		for row := range strings.Lines(read(dir + set)) {
			v := strings.Split(strings.TrimSpace(row), "\t")
			id := v[0]
			if v[1] == "none" {
				data[id] = Key{}
				continue
			}
			doc := prefix + v[1] + ".md"
			a, b, _ := strings.Cut(v[2], "-")
			k := Key{Doc: doc, First: n(a), Facts: strings.Fields(v[4]), Owner: v[3]}
			if v[3] != "unlinked" {
				k.Owner = filepath.Dir(doc) + "/README.md:" + v[3]
			}
			if set == "private.tsv" {
				k.Lines = strings.Split(read(doc), "\n")[n(a)-1 : n(b)]
				idx := strings.Split(read(filepath.Dir(doc)+"/README.md"), "\n")[n(v[3])-1]
				assert(strings.Contains(idx, "]("+filepath.Base(doc)+")"), "owner ", id)
				for _, fact := range k.Facts {
					name, addr, _ := strings.Cut(fact, "=")
					if f, l, ok := strings.Cut(addr, ":"); ok {
						assert(strings.HasPrefix(strings.Split(read(f), "\n")[n(l)-1], "func "+name+"("), id)
					}
				}
			} else {
				name, _, _ := strings.Cut(v[4], "=")
				k.Lines = []string{"1. Overnight parcel dispatch requires a delivery receipt. `" + name + "`"}
				if len(v) > 5 {
					k.Facts = append(k.Facts, refs(v[5], v[6])...)
				}
			}
			data[id] = k
		}
	}
	for row := range strings.Lines(read(dir + "references.tsv")) {
		v := strings.Split(strings.TrimSpace(row), "\t")
		k := data[v[0]]
		k.Facts = append(k.Facts, refs(v[1], v[2])...)
		data[v[0]] = k
	}
	for _, k := range data {
		slices.Sort(k.Facts)
	}
	return data
}

type Grade struct {
	Missing, Extra           int
	Exact, Doc, Owner, Facts bool
}

func grade(r Row, k Key) Grade {
	var v Grade
	v.Missing = len(k.Lines)
	v.Extra = len(r.Block.Lines)
	if k.Doc == r.Block.Path {
		for i, s := range r.Block.Lines {
			j := i + r.Block.Start - k.First
			if j >= 0 && j < len(k.Lines) && s == k.Lines[j] {
				v.Missing--
				v.Extra--
			}
		}
	}
	v.Doc = v.Missing+v.Extra == 0 && k.Doc == r.Block.Path
	v.Owner = k.Owner == r.Owner
	v.Facts = slices.Equal(k.Facts, r.Facts)
	v.Exact = v.Doc && v.Owner && v.Facts && len(r.Errors) == 0 && (k.Doc != "" || r.Outcome == "none")
	return v
}
