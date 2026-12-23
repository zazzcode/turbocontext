package main

import (
	"bytes"
	"testing"
)

func TestDiscoveryBoundaries(t *testing.T) {
	const doc = "# Test\n## 4. Acceptance criteria\n~~~md\n1. lamp signal\n~~~\n1. Lamp\n   signal\n\n   - nested\n2. lamp\n3. signal\n\n## Notes\n- lamp signal\n## Capability checks\n| A3.1 | Lamp signal |\n| A3.2 | noise |\n"
	var out bytes.Buffer
	discover(&out, "doc", []byte(doc), [][]string{{"lamp signal"}, {"lamp", "signal"}})
	if want := "doc\n6:1. Lamp\n7:   signal\n8:\n9:   - nested\n16:| A3.1 | Lamp signal |\n"; out.String() != want {
		t.Fatalf("%q", out.String())
	}
}
func TestRejectUnpinnedList(t *testing.T) {
	if got, err := run(t.TempDir(), []byte("bad"), []string{"lamp"}); err == nil || got != "" {
		t.Fatal("unverified corpus")
	}
}
