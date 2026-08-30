package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestChunkMarkdownSplitsByHeading(t *testing.T) {
	src := "# Intro\n\nHello.\n\n## Details\n\nMore text.\n"
	chunks, err := ChunkMarkdown(src, 200)
	if err != nil {
		t.Fatal(err)
	}
	if len(chunks) != 2 {
		t.Fatalf("got %d chunks, want 2", len(chunks))
	}
	if chunks[0].Heading != "Intro" || chunks[0].Level != 1 {
		t.Fatalf("first heading = %q level %d", chunks[0].Heading, chunks[0].Level)
	}
	if chunks[1].Heading != "Details" || chunks[1].Level != 2 {
		t.Fatalf("second heading = %q level %d", chunks[1].Heading, chunks[1].Level)
	}
	if chunks[0].Start != 0 {
		t.Fatalf("first start = %d, want 0", chunks[0].Start)
	}
	if !strings.Contains(chunks[1].Text, "More text.") {
		t.Fatalf("second chunk missing body: %q", chunks[1].Text)
	}
}

func TestChunkMarkdownRespectsLimit(t *testing.T) {
	src := "# Title\n\n" + strings.Repeat("word ", 80)
	chunks, err := ChunkMarkdown(src, 40)
	if err != nil {
		t.Fatal(err)
	}
	if len(chunks) < 2 {
		t.Fatalf("got %d chunks, want at least 2", len(chunks))
	}
	for i, c := range chunks {
		if n := utf8.RuneCountInString(c.Text); n > 40 {
			t.Fatalf("chunk %d has %d runes, limit 40", i, n)
		}
		if c.End <= c.Start || c.End > len(src) {
			t.Fatalf("bad offsets in chunk %d: %d..%d", i, c.Start, c.End)
		}
		if c.Text != src[c.Start:c.End] {
			t.Fatalf("chunk %d text does not match offsets", i)
		}
	}
}

func TestChunkMarkdownKeepsUTF8Valid(t *testing.T) {
	src := "# Café\n\n" + strings.Repeat("é", 30) + "\n"
	chunks, err := ChunkMarkdown(src, 10)
	if err != nil {
		t.Fatal(err)
	}
	for i, c := range chunks {
		if !utf8.ValidString(c.Text) {
			t.Fatalf("chunk %d is not valid UTF-8", i)
		}
	}
}

func TestRunWritesJSONL(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "note.md")
	if err := os.WriteFile(path, []byte("# A\n\nbody\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := run([]string{path, "--max-chars", "100"}, &out); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 1 {
		t.Fatalf("got %d output lines, want 1", len(lines))
	}
	var got Chunk
	if err := json.Unmarshal([]byte(lines[0]), &got); err != nil {
		t.Fatal(err)
	}
	if got.Path != filepath.ToSlash(path) || got.Heading != "A" {
		t.Fatalf("unexpected chunk: %+v", got)
	}
}

func TestParseArgsAllowsPathBeforeFlag(t *testing.T) {
	maxChars, paths, err := parseArgs([]string{"docs/", "--max-chars", "42"})
	if err != nil {
		t.Fatal(err)
	}
	if maxChars != 42 || len(paths) != 1 || paths[0] != "docs/" {
		t.Fatalf("got max=%d paths=%v", maxChars, paths)
	}
}
