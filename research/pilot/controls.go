package main

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const specDir = ".zazz/specifications/"

type evidenceSet map[citation]bool
type citation struct {
	file string
	n    int
	text string
}

var numberedHit = regexp.MustCompile(`^([0-9]+)[:-](.*)$`)

func gradeBlind(out string, gold evidenceSet) (complete, exact bool, missing, extra int) {
	file := ""
	seen := evidenceSet{}
	for line := range strings.Lines(out) {
		line = strings.TrimSuffix(line, "\n")
		if strings.HasPrefix(line, specDir) {
			file = line
			continue
		}
		if line == "" || line == "--" {
			continue
		}
		m := numberedHit.FindStringSubmatch(line)
		if m == nil {
			extra++
			continue
		}
		k := citation{file, must(strconv.Atoi(m[1])), m[2]}
		if !gold[k] || seen[k] {
			extra++
		} else {
			seen[k] = true
		}
	}
	missing = len(gold) - len(seen)
	return missing == 0 && len(gold) > 0, missing == 0 && extra == 0 && len(gold) > 0, missing, extra
}

func permutations(ts []string) []string {
	if len(ts) == 1 {
		return []string{regexp.QuoteMeta(ts[0])}
	}
	var patterns []string
	for i, t := range ts {
		rest := append(append([]string{}, ts[:i]...), ts[i+1:]...)
		for _, tail := range permutations(rest) {
			patterns = append(patterns, regexp.QuoteMeta(t)+".*"+tail)
		}
	}
	return patterns
}

type invocation struct {
	program, stdin string
	args           []string
}

func searchCommand(method string, query, files []string, manifest string) invocation {
	var patterns []string
	switch method {
	case "go":
		return invocation{lab + "/zazz-index-discover", manifest, append([]string{z}, query...)}
	case "awk":
		return invocation{"awk", "", append([]string{"-v", "query=" + strings.Join(query, ";"), sectionSearch}, files...)}
	case "context", "narrow":
		args := []string{"-c", "grep.threads=1", "grep", "--heading", "--no-color", "-inE"}
		if method == "context" {
			args = append(args, "-C5")
		}
		for _, clause := range query {
			terms := strings.Split(clause, "+")
			if method == "context" {
				patterns = append(patterns, regexp.QuoteMeta(terms[0]))
			} else {
				patterns = append(patterns, permutations(terms)...)
			}
		}
		return invocation{"git", "", append(args, "-e", strings.Join(patterns, "|"), "--", specDir+"*.md")}
	case "rg":
		// Match a single block. An interior blank belongs to the block only if
		// another indented line follows. The lookaheads cannot cross a sibling.
		const block = `[^\n]*(?:\n+[ \t][^\n]*)*`
		for _, clause := range query {
			pattern := ""
			for _, q := range strings.Split(clause, "+") {
				pattern += "(?=" + block + strings.ReplaceAll(regexp.QuoteMeta(q), " ", `\s+`) + ")"
			}
			patterns = append(patterns, pattern)
		}
		expr := `^(?:[-*+] |[0-9]+[.)] |\| [a-z]+[0-9][.0-9]* \|)(?:` + strings.Join(patterns, "|") + ")" + block
		return invocation{"rg", "", append([]string{"--no-config", "--heading", "--color", "never", "-niUP", "-e", expr, "--"}, files...)}
	}
	panic(method)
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
     printf "%s",output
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

type observation struct {
	ID, Status             string
	Complete, Exact        bool
	Missing, Extra, Tokens int
	MS                     float64
	out, errout            string
}
type discoveryBatch struct {
	Method       string
	Width, Round int
	WallMS       float64
	Rows         []observation
}

func (o *observation) execute(c invocation) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, c.program, c.args...)
	cmd.Dir = z
	cmd.Env = append(os.Environ(), "HOME="+cache, "XDG_CACHE_HOME="+cache, "LC_ALL=C")
	cmd.Stdin = strings.NewReader(c.stdin)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	t := time.Now()
	err := cmd.Run()
	o.MS = float64(time.Since(t)) / 1e6
	o.out, o.errout = stdout.String(), stderr.String()
	switch {
	case err == nil && len(o.out) > 0:
		o.Status = "ok"
	case err == nil || ((c.program == "git" || c.program == "rg") && cmd.ProcessState != nil && cmd.ProcessState.ExitCode() == 1 && o.errout == "" && o.out == ""):
		o.Status = "empty"
	default:
		o.Status = "error"
	}
}
