// Command ci selects the Markdown fast path from a complete Git comparison.
package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path"
	"strings"
)

func docsOnly(raw []byte) bool {
	if len(raw) == 0 || raw[len(raw)-1] != 0 {
		return false
	}
	for _, name := range bytes.Split(raw[:len(raw)-1], []byte{0}) {
		file := string(name)
		if strings.Contains("/"+file+"/", "/testdata/") || strings.HasPrefix(file, "research/") || strings.HasPrefix(file, "tools/") {
			return false
		}
		switch strings.ToLower(path.Ext(file)) {
		case ".md", ".markdown", ".mdx", ".mdc":
		default:
			return false
		}
	}
	return true
}

func selectDocs(base, head string) bool {
	if base == "" || head == "" || strings.Trim(base, "0") == "" {
		return false
	}
	// Disabling rename detection keeps both paths in the comparison.
	raw, err := exec.Command("git", "diff", "--name-only", "-z", "--no-renames", "--no-relative", "--no-ext-diff", "--end-of-options", base, head, "--").Output()
	return err == nil && docsOnly(raw)
}

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: ci BASE HEAD")
		os.Exit(2)
	}
	fmt.Printf("docs_only=%t\n", selectDocs(os.Args[1], os.Args[2]))
}
