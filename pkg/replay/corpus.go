// Package replay runs a change's decisions over real inputs: the same
// driver over the same inputs at a base commit and in the work tree, so a
// classifier or parser is checked against what users and sessions really
// produce, not only against the examples its author thought of.
package replay

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const (
	maxInputBytes = 20 << 10 // a longer command is a pasted file, not an input shape
	maxInputs     = 200000
)

// BashCommands are the distinct Bash commands Claude Code sessions on this
// machine ran, from the transcripts under the Claude config directory
// (CLAUDE_CONFIG_DIR, else home/.claude), newest session first; keep, when
// set, admits a command by the directory it ran in (this project only).
// truncated is set when the cap stopped the reading before the oldest.
func BashCommands(home string, keep func(cwd string) bool) (cmds []string, truncated bool, err error) {
	base := os.Getenv("CLAUDE_CONFIG_DIR")
	if base == "" {
		base = filepath.Join(home, ".claude")
	}
	root, err := filepath.EvalSymlinks(filepath.Join(base, "projects")) // a linked projects dir
	if err != nil {
		if os.IsNotExist(err) {
			return nil, false, nil
		}
		return nil, false, err
	}
	type file struct {
		path string
		mod  int64
	}
	var files []file
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(p, ".jsonl") {
			if info, ierr := d.Info(); ierr == nil {
				files = append(files, file{p, info.ModTime().UnixNano()})
			}
		}
		return nil
	})
	sort.Slice(files, func(a, b int) bool {
		if files[a].mod != files[b].mod {
			return files[a].mod > files[b].mod
		}
		return files[a].path < files[b].path
	})
	seen := map[string]bool{}
	for i, f := range files {
		if len(cmds) >= maxInputs {
			return cmds, i < len(files), nil
		}
		cmds = readBash(f.path, seen, cmds, keep)
	}
	return cmds, false, nil
}

func readBash(p string, seen map[string]bool, out []string, keep func(string) bool) []string {
	f, err := os.Open(p)
	if err != nil {
		return out
	}
	defer f.Close()
	r := bufio.NewReaderSize(f, 1<<20)
	for len(out) < maxInputs {
		line, err := r.ReadBytes('\n')
		if len(line) > 0 && bytes.Contains(line, []byte(`"Bash"`)) {
			cmds, cwd := bashCommands(line)
			if keep != nil && !keep(cwd) {
				cmds = nil
			}
			for _, c := range cmds {
				if !seen[c] && len(c) <= maxInputBytes && len(out) < maxInputs {
					seen[c] = true
					out = append(out, c)
				}
			}
		}
		if err != nil {
			break
		}
	}
	return out
}

// bashCommands are the commands of a transcript record's Bash tool calls,
// and the directory the session was in.
func bashCommands(line []byte) ([]string, string) {
	var rec struct {
		Cwd     string `json:"cwd"`
		Message struct {
			Content json.RawMessage `json:"content"`
		} `json:"message"`
	}
	if json.Unmarshal(line, &rec) != nil {
		return nil, ""
	}
	var blocks []struct {
		Type  string `json:"type"`
		Name  string `json:"name"`
		Input struct {
			Command string `json:"command"`
		} `json:"input"`
	}
	if json.Unmarshal(rec.Message.Content, &blocks) != nil {
		return nil, rec.Cwd
	}
	var out []string
	for _, b := range blocks {
		if b.Type == "tool_use" && b.Name == "Bash" && b.Input.Command != "" {
			out = append(out, b.Input.Command)
		}
	}
	return out, rec.Cwd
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
