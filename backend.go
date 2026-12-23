package main

import (
	"fmt"
	"strings"
)

// A language owns its file policy and opens one concurrent resolver per snapshot.
// The worker owns retries, response ordering and shutdown.
type language interface {
	includes(path string) bool
	open(root string, snapshot files) (resolver, error)
}

type resolver interface {
	resolve(Query, files) Answer
	close()
}

type goLanguage struct{}

func (goLanguage) includes(path string) bool {
	return path == "go.mod" || path == "go.sum" || strings.HasSuffix(path, ".go")
}

func (goLanguage) open(root string, data files) (resolver, error) {
	if _, ok := data["go.mod"]; !ok {
		return nil, fmt.Errorf("select go.mod in a Go module root")
	}
	server, err := openServer(root)
	if err != nil {
		return nil, err
	}
	return server, nil
}
