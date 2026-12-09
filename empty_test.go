package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestRunSkipsEmptyMarkdown(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "empty.md")
	if err := os.WriteFile(path, []byte(""), 0o644); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := run([]string{path}, &out); err != nil {
		t.Fatal(err)
	}
	if out.Len() != 0 {
		t.Fatalf("got %q, want no output", out.String())
	}
}
