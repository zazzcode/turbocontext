package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestLocalCommand(t *testing.T) {
	if assigned == "" {
		t.Skip("requires private historical Zazzles checkout")
	}
	exe := filepath.Join(t.TempDir(), "zazz-docs")
	if out, err := exec.Command("go", "build", "-o", exe, ".").CombinedOutput(); err != nil {
		t.Fatal(err, string(out))
	}
	if err := exec.Command(exe, "find", "execution records").Run(); err == nil {
		t.Fatal("accepted wrong root")
	}
	get := func(name string) []string {
		b, err := os.ReadFile(filepath.Join(assigned, base, name+".tsv"))
		if err != nil {
			t.Fatal(err)
		}
		return strings.Split(strings.TrimSpace(string(b)), "\n")
	}
	keys := map[string]string{}
	for _, s := range get("private") {
		p := strings.Fields(s)
		keys[p[0]] = strings.Join(p[1:], " ")
	}
	qs := get("questions")
	if len(qs) != 14 {
		t.Fatal(len(qs))
	}
	for _, s := range qs {
		p := strings.Split(s, "\t")
		cmd := exec.Command(exe, p[1:]...)
		cmd.Dir = assigned
		b, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatal(err, string(b))
		}
		lines := strings.Split(strings.TrimSpace(string(b)), "\n")
		got := strings.Fields(lines[0])[0]
		if strings.HasPrefix(lines[0], "No unique match.") {
			got = "none"
		}
		for _, l := range lines[1:] {
			if !strings.HasPrefix(l, "No matching explicit") {
				got += " " + l
			}
		}
		if got != keys[p[0]] {
			t.Errorf("%s: %s", p[0], got)
		}
	}
}
