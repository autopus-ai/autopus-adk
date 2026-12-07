package sessionlog

import (
	"os"
	"path/filepath"
)

// DefaultRoots returns where each agent keeps its transcripts for the
// current user: Claude Code under $CLAUDE_CONFIG_DIR (default ~/.claude)
// /projects, Codex under $CODEX_HOME (default ~/.codex)/sessions and
// ~/.codex/sessions, omp under
// ~/.omp/agent/sessions.
func DefaultRoots() []TranscriptDir {
	home, _ := os.UserHomeDir()
	claude := os.Getenv("CLAUDE_CONFIG_DIR")
	if claude == "" {
		claude = filepath.Join(home, ".claude")
	}
	codex := os.Getenv("CODEX_HOME")
	if codex == "" {
		codex = filepath.Join(home, ".codex")
	}
	dirs := []TranscriptDir{
		{Source: Claude, Dir: filepath.Join(claude, "projects")},
		{Source: Codex, Dir: filepath.Join(codex, "sessions")},
	}
	// A launcher may point CODEX_HOME at a per-account directory while
	// earlier sessions stay in ~/.codex; both are read (a directory reached
	// twice is walked once).
	if def := filepath.Join(home, ".codex"); codex != def {
		dirs = append(dirs, TranscriptDir{Source: Codex, Dir: filepath.Join(def, "sessions")})
	}
	return append(dirs, TranscriptDir{Source: OMP, Dir: filepath.Join(home, ".omp", "agent", "sessions")})
}

// DefaultDir is where the index lives: the user's cache directory, since
// everything in it can be rebuilt from the transcripts.
func DefaultDir() (string, error) {
	cache, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(cache, "autopus", "sessions"), nil
}
