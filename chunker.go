package main

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// Chunk is one Markdown slice with byte offsets into the source file.
type Chunk struct {
	Path    string `json:"path"`
	Heading string `json:"heading,omitempty"`
	Level   int    `json:"level,omitempty"`
	Start   int    `json:"start"`
	End     int    `json:"end"`
	Text    string `json:"text"`
}

type section struct {
	start   int
	end     int
	heading string
	level   int
}

type headingPos struct {
	pos     int
	heading string
	level   int
}

// ChunkMarkdown splits src into heading sections, then caps each section at
// maxChars runes. Offsets are byte positions in the original source.
func ChunkMarkdown(src string, maxChars int) ([]Chunk, error) {
	if maxChars < 1 {
		return nil, fmt.Errorf("max-chars must be at least 1")
	}
	if src == "" {
		return nil, nil
	}
	sections := splitSections(src)
	var chunks []Chunk
	for _, sec := range sections {
		chunks = append(chunks, chunkSection(src, sec, maxChars)...)
	}
	return chunks, nil
}

func splitSections(src string) []section {
	heads := findHeadings(src)
	if len(heads) == 0 {
		return []section{{start: 0, end: len(src)}}
	}
	var out []section
	if heads[0].pos > 0 {
		out = append(out, section{start: 0, end: heads[0].pos})
	}
	for i, h := range heads {
		end := len(src)
		if i+1 < len(heads) {
			end = heads[i+1].pos
		}
		out = append(out, section{start: h.pos, end: end, heading: h.heading, level: h.level})
	}
	return out
}

func findHeadings(src string) []headingPos {
	var out []headingPos
	for pos := 0; pos < len(src); {
		lineEnd := strings.IndexByte(src[pos:], '\n')
		end := len(src)
		if lineEnd >= 0 {
			end = pos + lineEnd
		}
		line := src[pos:end]
		if heading, level, ok := parseHeading(line); ok {
			out = append(out, headingPos{pos: pos, heading: heading, level: level})
		}
		if lineEnd < 0 {
			break
		}
		pos = end + 1
	}
	return out
}

func parseHeading(line string) (string, int, bool) {
	i := 0
	for i < len(line) && line[i] == ' ' && i < 4 {
		i++
	}
	if i > 3 || i >= len(line) || line[i] != '#' {
		return "", 0, false
	}
	level := 0
	for i < len(line) && line[i] == '#' && level < 7 {
		i++
		level++
	}
	if level == 0 || level > 6 {
		return "", 0, false
	}
	if i < len(line) && line[i] != ' ' && line[i] != '\t' {
		return "", 0, false
	}
	text := strings.TrimSpace(line[i:])
	return text, level, true
}

func chunkSection(src string, sec section, maxChars int) []Chunk {
	if sec.end <= sec.start {
		return nil
	}
	var out []Chunk
	start := sec.start
	for start < sec.end {
		if utf8.RuneCountInString(src[start:sec.end]) <= maxChars {
			out = append(out, makeChunk(src, sec, start, sec.end))
			break
		}
		cut := findCut(src, start, sec.end, maxChars)
		if cut <= start {
			cut = advanceRunes(src, start, maxChars, sec.end)
		}
		out = append(out, makeChunk(src, sec, start, cut))
		start = cut
		for start < sec.end && (src[start] == '\n' || src[start] == '\r') {
			start++
		}
	}
	return out
}

func findCut(src string, start, end, maxChars int) int {
	limit := advanceRunes(src, start, maxChars, end)
	if limit >= end {
		return end
	}
	window := src[start:limit]
	if idx := strings.LastIndex(window, "\n\n"); idx >= 0 {
		return start + idx + 2
	}
	if idx := strings.LastIndex(window, "\n"); idx >= 0 {
		return start + idx + 1
	}
	return limit
}

func advanceRunes(src string, start, maxRunes, end int) int {
	i := start
	count := 0
	for i < end && count < maxRunes {
		_, size := utf8.DecodeRuneInString(src[i:end])
		if size <= 0 {
			break
		}
		i += size
		count++
	}
	return i
}

func makeChunk(src string, sec section, start, end int) Chunk {
	return Chunk{
		Heading: sec.heading,
		Level:   sec.level,
		Start:   start,
		End:     end,
		Text:    src[start:end],
	}
}
