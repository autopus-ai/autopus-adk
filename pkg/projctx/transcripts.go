package projctx

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"

	"github.com/insajin/autopus-adk/pkg/harnessfb"
)

// DefaultTranscripts bounds how many session transcripts a manual harvest
// reads, newest first.
const DefaultTranscripts = 30

var nonAlnum = regexp.MustCompile(`[^A-Za-z0-9]`)

// claudeProjectDir is the directory Claude Code keeps a working
// directory's sessions in: the path with every other character a dash.
func claudeProjectDir(configDir, dir string) string {
	return filepath.Join(configDir, "projects", nonAlnum.ReplaceAllString(dir, "-"))
}

// ClaudeConfigDir is CLAUDE_CONFIG_DIR, else ~/.claude.
func ClaudeConfigDir() string {
	if d := os.Getenv("CLAUDE_CONFIG_DIR"); d != "" {
		return d
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".claude")
}

// Transcripts are the Claude Code session transcripts of the repository:
// sessions started in any of its work trees, or in the directory that
// holds it (a workspace of several repositories), newest first, at most
// limit.
func (s Store) Transcripts(configDir string, limit int) []string {
	if limit <= 0 {
		limit = DefaultTranscripts
	}
	dirs := harnessfb.Worktrees(s.Root)
	dirs = append(dirs, s.Root, filepath.Dir(s.Root))
	type file struct {
		path string
		mod  int64
	}
	var files []file
	seen := map[string]bool{}
	for _, d := range dirs {
		pd := claudeProjectDir(configDir, d)
		if seen[pd] {
			continue
		}
		seen[pd] = true
		entries, err := os.ReadDir(pd)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if !e.Type().IsRegular() || filepath.Ext(e.Name()) != ".jsonl" {
				continue
			}
			if info, err := e.Info(); err == nil {
				files = append(files, file{filepath.Join(pd, e.Name()), info.ModTime().UnixNano()})
			}
		}
	}
	sort.Slice(files, func(i, j int) bool { return files[i].mod > files[j].mod })
	var out []string
	for _, f := range files[:min(len(files), limit)] {
		out = append(out, f.path)
	}
	return out
}
