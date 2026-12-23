package main

import (
	"encoding/json"
	"fmt"
	"net/url"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

type Location struct {
	URI   string
	Range struct{ Start, End struct{ Line, Character int } }
}

func units(s string, bytes int) int { return len(utf16.Encode([]rune(s[:bytes]))) }
func offset(s string, n int) int {
	for i, r := range s {
		if n == 0 {
			return i
		}
		n -= utf16.RuneLen(r)
	}
	if n == 0 {
		return len(s)
	}
	return -1
}

func position(root, query string, data files) (Obj, error) {
	parts := strings.Split(query, ":")
	if len(parts) != 3 || !strings.HasSuffix(parts[0], ".go") {
		return nil, fmt.Errorf("use path.go:line:byte-column")
	}
	src, ok := data[parts[0]]
	if !ok {
		return nil, fmt.Errorf("outside selected Go files")
	}
	n, e := strconv.Atoi(parts[1])
	col, e2 := strconv.Atoi(parts[2])
	lines := strings.Split(src, "\n")
	if e != nil || e2 != nil || n < 1 || n > len(lines) || col < 1 || col > len(lines[n-1]) || !utf8.ValidString(lines[n-1][:col-1]) {
		return nil, fmt.Errorf("invalid position")
	}
	return Obj{"textDocument": Obj{"uri": uri(filepath.Join(root, parts[0]))}, "position": Obj{"line": n - 1, "character": units(lines[n-1], col-1)}}, nil
}
func location(root string, l Location, data files) (string, string, error) {
	u, err := url.Parse(l.URI)
	if err != nil || u.Scheme != "file" || u.Host != "" {
		return "", "", fmt.Errorf("invalid URI")
	}
	rel, err := filepath.Rel(root, u.Path)
	src, ok := data[rel]
	if err != nil || !ok || !filepath.IsLocal(rel) || !strings.HasSuffix(rel, ".go") {
		return "", "", fmt.Errorf("Go target outside selected scope")
	}
	a, b := l.Range.Start, l.Range.End
	lines := strings.Split(src, "\n")
	if a.Line < 0 || a.Line >= len(lines) || b.Line != a.Line {
		return "", "", fmt.Errorf("unexpected range")
	}
	line := lines[a.Line]
	i, j := offset(line, a.Character), offset(line, b.Character)
	if i < 0 || j <= i {
		return "", "", fmt.Errorf("invalid symbol range")
	}
	return fmt.Sprintf("%s:%d:%d", rel, a.Line+1, i+1), line[i:j], nil
}
func (s *Server) resolve(q Query, data files) Answer {
	args, err := position(s.root, q.Query, data)
	if err != nil {
		return failure(err.Error())
	}
	raw, err := s.request("textDocument/definition", args)
	if err != nil {
		return failure(err.Error())
	}
	var defs []Location
	if json.Unmarshal(raw, &defs) != nil || len(defs) == 0 {
		return failure("no verified definition")
	}
	if len(defs) > 1 {
		return Answer{Status: "ambiguous"}
	}
	addr, name, err := location(s.root, defs[0], data)
	if err != nil {
		return failure(err.Error())
	}
	answer := Answer{At: addr, Name: name, Status: "ok"}
	if q.Op == "definition" {
		return answer
	}
	args, err = position(s.root, addr, data)
	if err != nil {
		return failure(err.Error())
	}
	args["context"] = Obj{"includeDeclaration": true}
	raw, err = s.request("textDocument/references", args)
	if err != nil {
		return failure(err.Error())
	}
	var refs []Location
	if json.Unmarshal(raw, &refs) != nil {
		return failure("invalid references")
	}
	found := false
	for _, r := range refs {
		at, symbol, err := location(s.root, r, data)
		if err != nil {
			return failure(err.Error())
		}
		if symbol != name {
			return failure("reference spelling differs, inspect directly")
		}
		if at == addr {
			found = true
		} else {
			answer.Links = append(answer.Links, at)
		}
	}
	if !found {
		return failure("declaration absent from references")
	}
	slices.Sort(answer.Links)
	return answer
}
