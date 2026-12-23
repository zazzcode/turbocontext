package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func fixture(t *testing.T, dir string) {
	raw, err := os.ReadFile("testdata/portable/files.txt")
	if err != nil {
		t.Fatal(err)
	}
	name, text := "", ""
	for l := range strings.Lines(string(raw)) {
		if strings.HasPrefix(l, "[") && strings.HasSuffix(l, "]\n") {
			if name != "" {
				put(t, dir, name, text)
			}
			name, text = strings.TrimSuffix(l[1:], "]\n"), ""
			if name == "END" {
				return
			}
		} else {
			text += l
		}
	}
	t.Fatal("missing end")
}
func put(t *testing.T, dir, f, s string) {
	if !filepath.IsLocal(f) {
		t.Fatal(f)
	}
	path := filepath.Join(dir, f)
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(s), 0600); err != nil {
		t.Fatal(err)
	}
}
func mutate(t *testing.T, root, step string) {
	switch step {
	case "orchard1":
		for _, file := range []string{"core/bins.go", "README.md", "notes/farming.md"} {
			b, err := os.ReadFile(filepath.Join(root, file))
			if err != nil {
				t.Fatal(err)
			}
			s := strings.NewReplacer("Crate weights", "Shipping weights", "crate-weights", "shipping-weights").Replace(string(b))
			if file == "core/bins.go" {
				s = "\n" + s
			}
			put(t, root, file, s)
		}
	case "harbor1":
		put(t, root, "tug.go", "package harbor\n\nfunc Tow() { Moor() }\n")
	case "harbor2":
		if err := os.Remove(filepath.Join(root, "tug.go")); err != nil {
			t.Fatal(err)
		}
	}
}
func rows(t *testing.T, name string) []string {
	b, err := os.ReadFile("testdata/portable/" + name + ".tsv")
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimSpace(string(b)), "\n")
}
func TestPortableGo(t *testing.T) {
	runPortable(t, []string{"orchard", "harbor"}, 0, 14)
}
func TestPortableMarkdown(t *testing.T) {
	runPortable(t, []string{"paper"}, 14, 18)
}
func runPortable(t *testing.T, projects []string, start, end int) {
	t.Helper()
	tmp := t.TempDir()
	fixture(t, tmp)
	exe := os.Getenv("TURBOCONTEXT_TEST_BIN")
	if exe == "" {
		exe = filepath.Join(tmp, "turbocontext")
		if out, err := exec.Command("go", "build", "-o", exe, ".").CombinedOutput(); err != nil {
			t.Fatalf("%s %v", out, err)
		}
	}
	questions := rows(t, "questions")
	var all []Answer
	for _, name := range projects {
		root := filepath.Join(tmp, name)
		scope := "."
		if name == "orchard" {
			scope = ".,core,notes"
		}
		ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
		defer cancel()
		p := exec.CommandContext(ctx, exe, "-scope", scope, "batch")
		p.Dir = root
		p.Stderr = os.Stderr
		if name == "paper" {
			p.Env = []string{"PATH=/missing"}
		}
		in, err := p.StdinPipe()
		if err != nil {
			t.Fatal(err)
		}
		out, err := p.StdoutPipe()
		if err != nil {
			t.Fatal(err)
		}
		if err := p.Start(); err != nil {
			t.Fatal(err)
		}
		dec := json.NewDecoder(out)
		for _, step := range []string{"0", "1", "2"} {
			var qs []Query
			for i, line := range questions {
				a := strings.Split(line, "\t")
				if a[0] != name || a[1] != step {
					continue
				}
				q := Query{ID: fmt.Sprint(i + 1), Op: a[2], Query: a[3]}
				if len(a) > 4 {
					q.Label = a[4]
				}
				qs = append(qs, q)
			}
			if len(qs) == 0 {
				continue
			}
			mutate(t, root, name+step)
			if err := json.NewEncoder(in).Encode(qs); err != nil {
				t.Fatal(err)
			}
			var got []Answer
			if err := dec.Decode(&got); err != nil {
				t.Fatal(err)
			}
			if len(got) != len(qs) {
				t.Fatal("batch length")
			}
			all = append(all, got...)
		}
		in.Close()
		if err := p.Wait(); err != nil {
			t.Fatal(err)
		}
		cancel()
	}
	gold := rows(t, "expected")
	if len(all) != end-start || len(gold) != 18 || len(questions) != len(gold) {
		t.Fatal("lost answers")
	}
	for offset, a := range all {
		i := start + offset
		got := strings.TrimSpace(a.Status + " " + a.At + " " + strings.Join(a.Links, " "))
		t.Log(a.ID, got, a.Error)
		if a.ID != fmt.Sprint(i+1) || got != strings.Join(strings.Fields(gold[i]), " ") {
			t.Errorf("want %q", gold[i])
		}
	}
}
