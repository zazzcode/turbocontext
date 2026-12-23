package main

import (
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

const specDir = ".zazz/specifications/"

type Block struct {
	Path  string
	Start int
	Lines []string
}

func (b Block) String() string {
	var s strings.Builder
	for i, line := range b.Lines {
		fmt.Fprintf(&s, "%s:%d %s\n", b.Path, b.Start+i, line)
	}
	return s.String()
}

var heading = regexp.MustCompile("(?i)^## (?:[0-9]+[.] )?(?:acceptance(?: criteria)?|capability checks) *$")
var item = regexp.MustCompile(`^(?:[-*+] |[0-9]+[.)] |\| [A-Za-z]+[0-9][.0-9]* \|)`)

func blocks(file, src string, yield func(Block)) {
	lines := strings.Split(string(src), "\n")
	active := false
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
		yield(Block{file, i + 1, lines[i:end:end]})
		i = end - 1
	}
}

const sectionSearch = `
BEGIN {nc=split(tolower(query),clause,";")}
function flush(    i,j,n,a,yes,t) {
 if (!start) return
 t=tolower(body)
 gsub(/[ \t]+/," ",t)
 for(i=1;i<=nc;i++) {
   n=split(clause[i],a,/[+]/); yes=1
   for (j=1;j<=n;j++) if (!index(t,a[j])) yes=0
   if (yes) {
     if (shown!=file) {print file;shown=file}
     break
   }
 }
 start=0; output=body=pending=""
}
FNR==1 {flush(); active=0; file=FILENAME}
/^##? / {flush(); active=(tolower($0) ~ /^## ([0-9]+[.] )?(acceptance( criteria)?|capability checks) *$/);next}
!active {next}
start && /^$/ {pending=pending FNR ":\n";next}
start && /^[ \t]/ {output=output pending FNR ":" $0 "\n";pending="";body=body " " $0;next}
{flush()}
/^([-*+] |[0-9]+[.)] |[|] [A-Za-z]+[0-9][.0-9]* [|])/ {
 start=FNR; body=$0; output=FNR ":" $0 "\n"
 if (/^[|]/) flush()
}
END {flush()}
`

var lex = regexp.MustCompile("[a-z0-9]{4,}")

func words(s string) []string {
	var terms []string
	for _, w := range lex.FindAllString(strings.ToLower(s), -1) {
		switch w {
		case "what", "which", "where", "when", "does", "that", "this", "with", "from", "have", "will", "would", "should", "about", "into", "through", "their", "there", "could", "also":
			continue
		}
		if !slices.Contains(terms, w) {
			terms = append(terms, w)
		}
	}
	return terms
}

type Index struct {
	Rows []Block
	Hits map[string][]int
}

func newIndex() *Index { return &Index{Hits: map[string][]int{}} }
func (idx *Index) add(b Block) {
	for _, w := range words(strings.Join(b.Lines, " ")) {
		idx.Hits[w] = append(idx.Hits[w], len(idx.Rows))
	}
	idx.Rows = append(idx.Rows, b)
}

type Best struct {
	Score  int
	Chosen Block
}

func (r *Best) offer(b Block, n int) {
	if n < 2 || n < r.Score {
		return
	}
	if n == r.Score {
		r.Chosen = Block{}
		return
	}
	r.Score = n
	r.Chosen = b
}
func (idx *Index) lookup(q []string) Block {
	scores := make([]int, len(idx.Rows))
	for _, w := range q {
		for _, i := range idx.Hits[w] {
			scores[i]++
		}
	}
	var best Best
	for i, n := range scores {
		best.offer(idx.Rows[i], n)
	}
	return best.Chosen
}
func (e *Engine) find(r *Result, query string) Block {
	query, _, _ = strings.Cut(query, "?")
	q := words(query)
	if e.Index != nil {
		return e.Index.lookup(q)
	}
	if len(q) < 2 {
		return Block{}
	}
	paths := e.Docs
	switch e.Method {
	case "rg":
		const block = `[^\n]*(?:\n+[ \t][^\n]*)*`
		pattern := item.String() + block + "(?:" + strings.Join(q, "|") + ")"
		paths = strings.Fields(r.call(e.Root, "rg", append([]string{"--no-config", "-ilUP", "-e", pattern, "--"}, paths...)...))
	case "awk":
		paths = strings.Fields(r.call(e.Root, "awk", append([]string{"-v", "query=" + strings.Join(q, ";"), sectionSearch}, paths...)...))
	}
	var best Best
	for _, path := range paths {
		check(e.allowed[path], "unexpected search result")
		blocks(path, read(filepath.Join(e.Root, path)), func(b Block) {
			body := strings.ToLower(strings.Join(b.Lines, " "))
			n := 0
			for _, w := range q {
				if strings.Contains(body, w) {
					n++
				}
			}
			if n < 2 || n < best.Score {
				return
			}
			n = 0
			for _, w := range words(body) {
				if slices.Contains(q, w) {
					n++
				}
			}
			best.offer(b, n)
		})
	}
	return best.Chosen
}
