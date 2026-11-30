// Package replay runs a change's decisions over real inputs: the same
// driver over the same inputs at a base commit and in the work tree, so a
// classifier or parser is checked against what users and sessions really
// produce, not only against the examples its author thought of.
package replay

import (
	"bufio"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

const (
	maxInputBytes = 20 << 10 // a longer command is a pasted file, not an input shape
	maxInputs     = 200000
)

// BashCommands are the distinct Bash commands Claude Code sessions on this
// machine ran, from the transcripts under home/.claude/projects, in the
// order first seen.
func BashCommands(home string) ([]string, error) {
	root := filepath.Join(home, ".claude", "projects")
	seen := map[string]bool{}
	var out []string
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".jsonl") || len(out) >= maxInputs {
			return nil
		}
		f, err := os.Open(p)
		if err != nil {
			return nil
		}
		defer f.Close()
		r := bufio.NewReaderSize(f, 1<<20)
		for {
			line, err := r.ReadBytes('\n')
			if len(line) > 0 && strings.Contains(string(line), `"Bash"`) {
				for _, c := range bashCommands(line) {
					if !seen[c] && len(c) <= maxInputBytes {
						seen[c] = true
						out = append(out, c)
					}
				}
			}
			if err != nil {
				return nil
			}
		}
	})
	if os.IsNotExist(err) {
		return nil, nil
	}
	return out, err
}

// bashCommands are the commands of a transcript record's Bash tool calls.
func bashCommands(line []byte) []string {
	var rec struct {
		Message struct {
			Content json.RawMessage `json:"content"`
		} `json:"message"`
	}
	if json.Unmarshal(line, &rec) != nil {
		return nil
	}
	var blocks []struct {
		Type  string `json:"type"`
		Name  string `json:"name"`
		Input struct {
			Command string `json:"command"`
		} `json:"input"`
	}
	if json.Unmarshal(rec.Message.Content, &blocks) != nil {
		return nil
	}
	var out []string
	for _, b := range blocks {
		if b.Type == "tool_use" && b.Name == "Bash" && b.Input.Command != "" {
			out = append(out, b.Input.Command)
		}
	}
	return out
}

// Lines are a file's lines, one input each (duplicates kept, as the file
// has them).
func Lines(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	text := strings.TrimSuffix(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	if text == "" {
		return nil, nil
	}
	return strings.Split(text, "\n"), nil
}
