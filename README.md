# mchunk

A small Go tool for turning Markdown notes into JSONL chunks. I built it to make long docs easier to feed into local search or embedding experiments without pulling in a parser dependency.

## What it does

- Finds ATX headings (`#` through `######`) and starts a new section at each one.
- Keeps text before the first heading as a section with an empty heading.
- Splits any section longer than `--max-chars` at a paragraph break when possible.
- Falls back to a newline, then a UTF-8 rune boundary, so chunks stay valid.
- Prints one JSON object per line with `path`, `heading`, `level`, `start`, `end`, and `text`.
- `start` and `end` are byte offsets into the original file.

## Usage

```sh
go install github.com/nw3295/mchunk@latest
mchunk docs/ --max-chars 1500
```

Single files work too:

```sh
mchunk notes/meeting.md --max-chars 800
```

Each output line looks like:

```json
{"path":"docs/setup.md","heading":"Install","level":2,"start":42,"end":310,"text":"## Install\n\n..."}
```

## Edge cases

- Files without headings become one section.
- Empty files produce no output.
- `--max-chars` must be a positive integer.
- Only `.md` and `.markdown` files are collected from directories.
- Directory walks are sorted, so output order is stable.

## Tests

```sh
go test ./...
```

The tests cover heading detection, chunk limits, UTF-8 boundaries, and JSONL output.

## Notes

The chunker is intentionally simple. It does not understand setext headings, front matter, fenced code block context, or links that span chunks. If your files start with YAML front matter, the first chunk will include it as preamble text.
