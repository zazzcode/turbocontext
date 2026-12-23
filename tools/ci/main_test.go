package main

import "testing"

func TestSelection(t *testing.T) {
	for _, tc := range []struct {
		paths string
		docs  bool
	}{
		{"README.md\x00", true},
		{".zazz/project/vision.md\x00.agents/skills/demo/SKILL.md\x00", true},
		{"docs/a b.MD\x00docs/a\nb.mdc\x00", true},
		{"main.go\x00docs/main.md\x00", false},
		{"docs/main.md\x00main.go\x00", false},
		{".github/workflows/ci.yml\x00", false},
		{"go.mod\x00", false},
		{"testdata/changed.md\x00", false},
		{"research/pilot/freeze/protocol.md\x00", false},
		{"tools/ci/testdata/x.md\x00", false},
		{"docs/no-terminator.md", false},
		{"", false},
	} {
		if got := docsOnly([]byte(tc.paths)); got != tc.docs {
			t.Errorf("%q docs_only=%t", tc.paths, got)
		}
	}
	if selectDocs("000000", "HEAD") || selectDocs("unavailable-commit", "HEAD") {
		t.Fatal("unverified comparison skipped tests")
	}
}
