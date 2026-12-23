// Local, pinned-corpus CLI for the documented navigation experiment.
package main

import (
	"crypto/sha1"
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

var assigned = os.Getenv("ZAZZLES_RESEARCH_ROOT")

const usage = "Usage: zazz-docs find 'question' | in 'question' | follow 'question' 'link label words'"

var contents map[string]string

func read(f string) string { return contents[f] }
func snapshot() (map[string]string, error) {
	wd, err := os.Getwd()
	if err != nil {
		return nil, err
	}
	root, err := filepath.EvalSymlinks(wd)
	if err != nil || root != assigned {
		return nil, fmt.Errorf("run only in the assigned zazz-context-graph root")
	}
	git := exec.Command("git", "rev-parse", "--show-toplevel", "HEAD", "--symbolic-full-name", "HEAD")
	git.Env = []string{"PATH=" + os.Getenv("PATH"), "GIT_OPTIONAL_LOCKS=0"}
	state, err := git.Output()
	if err != nil || string(state) != assigned+"\n0a5f6042421947bd59ea2b5b1f3927f6a92b0066\nrefs/heads/zazz-context-graph\n" {
		return nil, fmt.Errorf("checkout changed")
	}
	dir, err := os.OpenRoot(root)
	if err != nil {
		return nil, err
	}
	defer dir.Close()
	manifest := base + "manifest"
	data, err := dir.ReadFile(manifest)
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(data)) != "e02ca3a6d6d1e6c0ba6f455f96dd17e3047f85a665319ff4a107c811015f4362" {
		return nil, fmt.Errorf("changed document manifest")
	}
	files := map[string]string{manifest: string(data)}
	for row := range strings.Lines(string(data)) {
		fields := strings.Fields(row)
		if len(fields) != 4 {
			return nil, fmt.Errorf("unsupported manifest")
		}
		f := fields[3]
		full := filepath.Join(root, f)
		actual, err := filepath.EvalSymlinks(full)
		if err != nil || actual != full {
			return nil, fmt.Errorf("missing or redirected document %s", f)
		}
		info, err := dir.Lstat(f)
		if err != nil || !info.Mode().IsRegular() || info.Size() > 2<<20 {
			return nil, fmt.Errorf("invalid document %s", f)
		}
		src, err := dir.ReadFile(f)
		if err != nil {
			return nil, err
		}
		h := sha1.New()
		fmt.Fprintf(h, "blob %d\x00", len(src))
		h.Write(src)
		if fmt.Sprintf("%x", h.Sum(nil)) != fields[1] {
			return nil, fmt.Errorf("document changed (%s), use direct search", f)
		}
		files[f] = string(src)
	}
	return files, nil
}
func run(args []string) error {
	if len(args) == 1 && args[0] == "--help" {
		fmt.Println(usage)
		return nil
	}
	if !(len(args) == 2 && (args[0] == "find" || args[0] == "in") || len(args) == 3 && args[0] == "follow" && len(terms(args[2])) > 0) {
		return fmt.Errorf("%s", usage)
	}
	var err error
	contents, err = snapshot()
	if err != nil {
		return err
	}
	s := build(args[0] == "in")
	q := append([]string{"local"}, args...)
	answer := s.ask(q)
	if _, err := snapshot(); err != nil {
		return err
	}
	if answer == "none" {
		fmt.Println("No unique match. Try more specific words or direct search.")
		return nil
	}
	fields := strings.Fields(answer)
	fmt.Println(fields[0], s.sections[s.find(args[1])].Heading)
	if len(fields) == 1 && args[0] != "find" {
		fmt.Println("No matching explicit links in scope.")
	}
	for _, item := range fields[1:] {
		fmt.Println(item)
	}
	return nil
}
func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
}
