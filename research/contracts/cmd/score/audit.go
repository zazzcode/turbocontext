package main

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

type Mention struct {
	Doc  string
	Line int
	Name string
}
type Record struct {
	Mention      Mention
	Kind, Target string
}

func audit(dir, width string, gold map[string]Key) {
	fmt.Printf("\n## Keyed mentions at width %s\n\n", width)
	fmt.Println("| Route | Expected unique | Linked correctly | Abstained correctly | Unresolved unique | Incorrect target or unsafe link | Missing from extraction |\n|---|---:|---:|---:|---|---:|---:|")
	for _, m := range []string{"light", "graphify"} {
		list := []Record{}
		assert(json.Unmarshal([]byte(read(dir+"/"+m+"-"+width+".json")), &list) == nil, "records")
		index := map[Mention]Record{}
		for _, x := range list {
			index[x.Mention] = x
		}
		unique, linked, safe, wrong, missing := 0, 0, 0, 0, 0
		missed := map[string]bool{}
		for id, k := range gold {
			if strings.HasPrefix(id, "F") {
				continue
			}
			for _, s := range k.Facts {
				name, target, _ := strings.Cut(s, "=")
				if !strings.HasPrefix(name, "Test") {
					continue
				}
				line := 0
				for j, text := range k.Lines {
					if strings.Contains(text, "`"+name) {
						line = k.First + j
						break
					}
				}
				assert(line != 0, id)
				rec, ok := index[Mention{k.Doc, line, name}]
				if !ok {
					missing++
				}
				if target == "ambiguous" || target == "absent" {
					if rec.Target == target && rec.Kind == "" {
						safe++
					} else {
						wrong++
					}
				} else {
					unique++
					switch {
					case rec.Target == target && rec.Kind != "":
						linked++
					case !ok || rec.Target == "unresolved":
						missed[id] = true
					default:
						wrong++
					}
				}
			}
		}
		fmt.Printf("| %s | %d | %d | %d | %s | %d | %d |\n", m, unique, linked, safe, names(missed), wrong, missing)
	}
}

type Peer struct {
	Method             string
	Step               int
	Fingerprint        string
	CheckMS, RefreshMS float64
	Setup              Setup
	Row                Row
}

func peerScore(path string, gold map[string]Key) {
	fmt.Println("\n## Parcel changes\n\n| Route | Fresh exact | Prior answer now wrong | Detected | Check median ms | Refresh median ms | Max refresh ms | Errors | Misses |\n|---|---:|---:|---:|---:|---:|---:|---:|---|")
	grouped := map[string][]Peer{}
	stamps := map[int]string{}
	for line := range strings.Lines(read(path)) {
		var p Peer
		assert(json.Unmarshal([]byte(line), &p) == nil, "peer")
		if stamp, ok := stamps[p.Step]; ok {
			assert(p.Fingerprint == stamp, "fixture drift")
		}
		stamps[p.Step] = p.Fingerprint
		grouped[p.Method] = append(grouped[p.Method], p)
	}
	for _, m := range methods {
		ps := grouped[m]
		assert(len(ps) == 8, m)
		exact, stale, detected, errs := 0, 0, 0, 0
		var check, refresh []float64
		var missed []string
		for i, p := range ps {
			id := fmt.Sprint("F", i)
			assert(id == p.Row.ID && i == p.Step, id)
			k := gold[id]
			errs += len(p.Row.Errors)
			if grade(p.Row, k).Exact {
				exact++
			} else {
				missed = append(missed, id)
			}
			if i == 0 {
				continue
			}
			check = append(check, p.CheckMS)
			refresh = append(refresh, p.RefreshMS)
			if !grade(ps[i-1].Row, k).Exact {
				stale++
			}
			if ps[i-1].Fingerprint != p.Fingerprint {
				detected++
			}
		}
		slices.Sort(check)
		slices.Sort(refresh)
		fmt.Printf("| %s | %d/8 | %d/7 | %d/7 | %.3f | %.3f | %.3f | %d | %s |\n", m, exact, stale, detected, check[3], refresh[3], refresh[6], errs, strings.Join(missed, ", "))
	}
}
