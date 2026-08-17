package main

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	maxChars, paths, err := parseArgs(args)
	if err != nil {
		return err
	}
	files, err := collectFiles(paths)
	if err != nil {
		return err
	}
	enc := json.NewEncoder(out)
	for _, path := range files {
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		chunks, err := ChunkMarkdown(string(data), maxChars)
		if err != nil {
			return err
		}
		for i := range chunks {
			chunks[i].Path = filepath.ToSlash(path)
			if err := enc.Encode(chunks[i]); err != nil {
				return err
			}
		}
	}
	return nil
}

func parseArgs(args []string) (int, []string, error) {
	maxChars := 1500
	var paths []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--max-chars" || arg == "-max-chars":
			if i+1 >= len(args) {
				return 0, nil, fmt.Errorf("--max-chars needs a value")
			}
			i++
			n, err := strconv.Atoi(args[i])
			if err != nil || n < 1 {
				return 0, nil, fmt.Errorf("--max-chars must be a positive integer")
			}
			maxChars = n
		case strings.HasPrefix(arg, "--max-chars="):
			raw := strings.TrimPrefix(arg, "--max-chars=")
			n, err := strconv.Atoi(raw)
			if err != nil || n < 1 {
				return 0, nil, fmt.Errorf("--max-chars must be a positive integer")
			}
			maxChars = n
		case arg == "-h" || arg == "--help":
			return 0, nil, fmt.Errorf("usage: mchunk <path> [path...] --max-chars 1500")
		case strings.HasPrefix(arg, "-"):
			return 0, nil, fmt.Errorf("unknown flag: %s", arg)
		default:
			paths = append(paths, arg)
		}
	}
	if len(paths) == 0 {
		return 0, nil, fmt.Errorf("usage: mchunk <path> [path...] --max-chars 1500")
	}
	return maxChars, paths, nil
}

func collectFiles(paths []string) ([]string, error) {
	var files []string
	for _, root := range paths {
		info, err := os.Stat(root)
		if err != nil {
			return nil, err
		}
		if !info.IsDir() {
			if isMarkdown(root) {
				files = append(files, root)
			}
			continue
		}
		err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				return nil
			}
			if isMarkdown(path) {
				files = append(files, path)
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	sort.Strings(files)
	return files, nil
}

func isMarkdown(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".md", ".markdown":
		return true
	default:
		return false
	}
}
