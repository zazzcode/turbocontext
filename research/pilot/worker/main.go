// Offline worker for one frozen corpus. The replay supervisor checks the
// assignment on both sides of the batch. Never read paths supplied by queries.
package main

import (
	"bytes"
	"crypto/sha1"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const manifest = "510568b39e123ad710b5842ce8f4f1c282a438d7dd98eed99fcb476e42814cbe"

var heading = regexp.MustCompile("(?i)^## (?:[0-9]+[.] )?(?:acceptance(?: criteria)?|capability checks) *$")
var item = regexp.MustCompile(`^(?:[-*+] |[0-9]+[.)] |\| [A-Za-z]+[0-9][.0-9]* \|)`)

func matches(lines []string, clauses [][]string) bool {
	text := strings.ToLower(strings.Join(strings.Fields(strings.Join(lines, " ")), " "))
	for _, and := range clauses {
		all := true
		for _, q := range and {
			if !strings.Contains(text, q) {
				all = false
				break
			}
		}
		if all {
			return true
		}
	}
	return false
}

func discover(out *bytes.Buffer, file string, src []byte, clauses [][]string) {
	lines := strings.Split(string(src), "\n")
	active, printed := false, false
	fence := ""
	for i := 0; i < len(lines); i++ {
		line := lines[i]
		trim := strings.TrimLeft(line, " ")
		if fence != "" {
			if strings.HasPrefix(trim, fence) && strings.Trim(trim[len(fence):], " "+fence[:1]) == "" {
				fence = ""
			}
			continue
		}
		if strings.HasPrefix(trim, "```") || strings.HasPrefix(trim, "~~~") {
			fence = trim[:len(trim)-len(strings.TrimLeft(trim, trim[:1]))]
			continue
		}
		if strings.HasPrefix(line, "## ") || strings.HasPrefix(line, "# ") {
			active = heading.MatchString(line)
			continue
		}
		if !active || !item.MatchString(line) {
			continue
		}
		end := i + 1
		if line[0] != '|' {
			for end < len(lines) && (lines[end] == "" || strings.HasPrefix(lines[end], " ") || strings.HasPrefix(lines[end], "\t")) {
				end++
			}
			for end > i+1 && lines[end-1] == "" {
				end--
			}
		}
		if matches(lines[i:end], clauses) {
			if !printed {
				fmt.Fprintln(out, file)
				printed = true
			}
			for j := i; j < end; j++ {
				fmt.Fprintf(out, "%d:%s\n", j+1, lines[j])
			}
		}
		i = end - 1
	}
}

func run(root string, list []byte, query []string) (string, error) {
	cwd, err := os.Getwd()
	if err != nil || root != cwd || !filepath.IsAbs(root) || len(query) == 0 || fmt.Sprintf("%x", sha256.Sum256(list)) != manifest {
		return "", fmt.Errorf("invalid replay assignment")
	}
	var clauses [][]string
	for _, c := range query {
		terms := strings.Split(strings.ToLower(c), "+")
		for _, t := range terms {
			if strings.TrimSpace(t) == "" {
				return "", fmt.Errorf("empty term")
			}
		}
		clauses = append(clauses, terms)
	}
	dir, err := os.OpenRoot(root)
	if err != nil {
		return "", err
	}
	defer dir.Close()
	var out bytes.Buffer
	for row := range strings.Lines(string(list)) {
		meta, file, _ := strings.Cut(strings.TrimSuffix(row, "\n"), "\t")
		info, err := dir.Lstat(file)
		if err != nil || !info.Mode().IsRegular() || info.Size() > 2<<20 {
			return "", fmt.Errorf("invalid file")
		}
		data, err := dir.ReadFile(file)
		if err != nil {
			return "", err
		}
		// Git blob identity, including same-time local edits.
		h := sha1.New()
		fmt.Fprintf(h, "blob %d\x00", len(data))
		h.Write(data)
		if fmt.Sprintf("100644 %x 0", h.Sum(nil)) != meta {
			return "", fmt.Errorf("changed corpus")
		}
		discover(&out, file, data, clauses)
	}
	return out.String(), nil
}

func main() {
	if len(os.Args) < 3 {
		os.Exit(2)
	}
	b, err := io.ReadAll(io.LimitReader(os.Stdin, 1<<20))
	if err != nil {
		os.Exit(2)
	}
	s, err := run(os.Args[1], b, os.Args[2:])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	fmt.Print(s)
}
