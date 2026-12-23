package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

func ignored(name string) bool {
	switch name {
	case "vendor", "testdata", "node_modules", "ephemeral", "samples", "_test-findings", "runs", "secrets":
		return true
	}
	return strings.HasPrefix(name, ".") && name != ".zazz"
}

// Only scan explicit folders recursively. Opening a file through os.Root
// also bounds reads if an intermediate path changes during the scan.
func snapshot(root string, scope []string, lang language) (files, error) {
	dir, err := os.OpenRoot(root)
	if err != nil {
		return nil, err
	}
	defer dir.Close()
	tree := dir.FS()
	data := files{}
	var total int64
	for _, area := range scope {
		if area == "" || !filepath.IsLocal(area) || filepath.Clean(area) != area {
			return nil, fmt.Errorf("invalid scope %q", area)
		}
		if area != "." {
			for _, part := range strings.Split(area, "/") {
				if ignored(part) {
					return nil, fmt.Errorf("excluded path %q", area)
				}
			}
			p := filepath.Join(root, area)
			actual, err := filepath.EvalSymlinks(p)
			if err != nil || p != actual {
				return nil, fmt.Errorf("missing or redirected path %q", area)
			}
		}
		err := fs.WalkDir(tree, area, func(f string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.IsDir() {
				if f != area && (area == "." || ignored(entry.Name())) {
					return fs.SkipDir
				}
				if f != area {
					if _, err := dir.Stat(f + "/go.mod"); err == nil {
						return fs.SkipDir
					}
				}
				return nil
			}
			if (!lang.includes(f) && !strings.HasSuffix(f, ".md")) || ignored(entry.Name()) {
				return nil
			}
			if _, ok := data[f]; ok {
				return nil
			}
			st, err := entry.Info()
			if err != nil || !st.Mode().IsRegular() || st.Size() > 4<<20 {
				return fmt.Errorf("invalid source %s", f)
			}
			total += st.Size()
			if total > 128<<20 {
				return fmt.Errorf("narrow the source scope")
			}
			src, err := dir.ReadFile(f)
			if err != nil {
				return err
			}
			data[f] = string(src)
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	return data, nil
}
