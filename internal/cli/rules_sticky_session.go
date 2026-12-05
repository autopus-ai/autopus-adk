package cli

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/insajin/autopus-adk/pkg/detect"
	"github.com/insajin/autopus-adk/pkg/privatedir"
)

// A session loads CLAUDE.md, the rules and the agent definitions once, when
// it starts, from the nearest project with a Claude Code surface above its
// working directory; the prompt hook injects rules from the project of the
// working directory at each turn. Either can fall behind the files: the
// project is regenerated mid-session, or the working directory is an old
// checkout. The per-session record below holds the surface seen at the
// session's first prompt, so a later prompt can say which rules are in force
// and when they differ. It never blocks: the hook only notes.

// ruleSessionDir holds one small record per session, per user.
var ruleSessionDir = privatedir.Path("rule-sessions")

// ruleSurface is what a session loads from a project: the generator
// version, and a digest of the rule, agent and CLAUDE.md checksums the
// manifest records, which changes only when their content does.
type ruleSurface struct {
	Root    string `json:"root"`
	Version string `json:"version"`
	Digest  string `json:"digest"`
}

type ruleSessionRecord struct {
	Start   ruleSurface `json:"start"`
	Noticed []string    `json:"noticed,omitempty"`
}

var unsafeRuleSession = regexp.MustCompile(`[^A-Za-z0-9_-]`)

// sessionIDOf reads only session_id from a prompt hook payload.
func sessionIDOf(payload []byte) string {
	var p struct {
		SessionID string `json:"session_id"`
	}
	if json.Unmarshal(payload, &p) != nil {
		return ""
	}
	return p.SessionID
}

// ruleSurfaceSpec names what a platform's session loads at its start: the
// platform's manifest under .autopus, and the files in it that are
// instructions (root documents, rules, agent definitions), not skills that
// are read on demand.
type ruleSurfaceSpec struct {
	platform string   // manifest name: .autopus/<platform>-manifest.json
	files    []string // exact paths
	dirs     []string // path prefixes, with a trailing slash
	loads    string   // how the notice names them
}

// claudeRuleSurface is Claude Code's: CLAUDE.md, the rules and the agents.
var claudeRuleSurface = ruleSurfaceSpec{platform: "claude-code", files: []string{"CLAUDE.md"},
	dirs: []string{".claude/rules/", ".claude/agents/"}, loads: "CLAUDE.md, the rules and the agent definitions"}

// surfaceAt reads root's Claude Code surface; false when root has none.
func surfaceAt(root string) (ruleSurface, bool) { return surfaceAtFor(root, claudeRuleSurface) }

// surfaceAtFor reads root's surface for spec; false when root has none.
func surfaceAtFor(root string, spec ruleSurfaceSpec) (ruleSurface, bool) {
	m, ok := readRuleManifest(root, spec.platform)
	if !ok {
		return ruleSurface{}, false
	}
	var loaded []string
	for p, file := range m.Files {
		p = filepath.ToSlash(p)
		if spec.loadsPath(p) {
			loaded = append(loaded, p+"\x00"+file.Checksum)
		}
	}
	sort.Strings(loaded)
	sum := sha256.Sum256([]byte(strings.Join(loaded, "\n")))
	version := strings.TrimPrefix(m.Generator, "v")
	if version == "" && spec.platform != claudeRuleSurface.platform {
		// omp's manifest records no generator (its "version" is the
		// manifest format); the same `auto update` wrote the other
		// platforms' manifests beside it.
		for _, other := range []string{detect.PlatformClaudeCode, detect.PlatformCodex, detect.PlatformOpenCode, detect.PlatformAntigravityCLI} {
			if o, ok := readRuleManifest(root, other); ok && o.Generator != "" {
				version = strings.TrimPrefix(o.Generator, "v")
				break
			}
		}
	}
	if version == "" {
		version = "unknown"
	}
	return ruleSurface{Root: root, Version: version, Digest: hex.EncodeToString(sum[:])}, true
}

// ruleManifest is the part of a platform manifest the notice reads.
type ruleManifest struct {
	Generator string `json:"generator"`
	Files     map[string]struct {
		Checksum string `json:"checksum"`
	} `json:"files"`
}

// readRuleManifest reads root's manifest for platform: a regular file
// within maxStickyManifestBytes, never through a symlink.
func readRuleManifest(root, platform string) (ruleManifest, bool) {
	var m ruleManifest
	path := filepath.Join(root, ".autopus", platform+"-manifest.json")
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > maxStickyManifestBytes {
		return m, false
	}
	f, err := os.Open(path)
	if err != nil {
		return m, false
	}
	defer func() { _ = f.Close() }()
	data, err := io.ReadAll(io.LimitReader(f, maxStickyManifestBytes))
	if err != nil || json.Unmarshal(data, &m) != nil {
		return m, false
	}
	return m, true
}

func (spec ruleSurfaceSpec) loadsPath(p string) bool {
	if slices.Contains(spec.files, p) {
		return true
	}
	for _, d := range spec.dirs {
		if strings.HasPrefix(p, d) {
			return true
		}
	}
	return false
}

// loadedSurface is the surface a session started in dir loads: the nearest
// ancestor (dir included) that has one. A worktree with only autopus.yaml
// loads its parent's.
func loadedSurface(dir string) (ruleSurface, bool) { return loadedSurfaceFor(dir, claudeRuleSurface) }

func loadedSurfaceFor(dir string, spec ruleSurfaceSpec) (ruleSurface, bool) {
	home, _ := os.UserHomeDir()
	for d := filepath.Clean(dir); ; d = filepath.Dir(d) {
		if s, ok := surfaceAtFor(d, spec); ok && d != home {
			return s, true
		}
		if filepath.Dir(d) == d {
			return ruleSurface{}, false
		}
	}
}

// ruleVersionNotes reads the session's record and returns what the hook
// adds: the stamp that follows injected rule bodies (stickyRoot's version),
// the notices known before any injection (the version in force at the first
// prompt; once, that the session's rules are older than the files), and a
// late check that warns, once per source, when bodies were injected from a
// surface other than the one the session loaded.
func ruleVersionNotes(session, cwd, stickyRoot string) (stamp, notice string, late func(bool) string) {
	injectedFrom, hasSticky := surfaceAt(stickyRoot)
	if hasSticky {
		stamp = fmt.Sprintf("(These rules were generated by auto %s, from %s.)", injectedFrom.Version, stickyRoot)
	}
	loaded, ok := loadedSurface(cwd)
	if session == "" || !ok {
		return stamp, "", nil
	}
	name := unsafeRuleSession.ReplaceAllString(session, "_") + ".json"
	var rec ruleSessionRecord
	data, err := privatedir.ReadFile(ruleSessionDir, name)
	if err != nil || json.Unmarshal(data, &rec) != nil || rec.Start.Root == "" {
		rec = ruleSessionRecord{Start: loaded}
		if saveRuleSession(name, rec) {
			notice = fmt.Sprintf("Harness rules in force for this session: CLAUDE.md, the rules and the agent definitions loaded at its "+
				"start were generated by auto %s (%s).", loaded.Version, loaded.Root)
		}
		return stamp, notice, nil
	}
	start := rec.Start
	var notes []string
	if now, ok := surfaceAt(start.Root); ok && now.Digest != start.Digest && rec.note("stale:"+now.Digest) {
		notes = append(notes, fmt.Sprintf("Harness notice: this session's rules and agent definitions are out of date. It loaded them "+
			"from auto %s at its start; the files in %s have changed since and are now auto %s. Tell the user, and suggest "+
			"starting a new session to load them.", start.Version, start.Root, now.Version))
	}
	late = func(injected bool) string {
		// Another project's rules differ in content by design; only another
		// generator version is a mix of policies.
		if !injected || !hasSticky || injectedFrom.Root == start.Root || injectedFrom.Version == start.Version ||
			!rec.note("mixed:"+injectedFrom.Root+"@"+injectedFrom.Version) {
			return ""
		}
		saveRuleSession(name, rec)
		return fmt.Sprintf("Harness warning: rules of different versions are mixed in this session: auto %s from %s (loaded at "+
			"the session's start) and auto %s from %s (injected now, from the working directory). Tell the user which applies "+
			"before relying on either.", start.Version, start.Root, injectedFrom.Version, injectedFrom.Root)
	}
	if len(notes) > 0 && !saveRuleSession(name, rec) {
		return stamp, "", late // shown again next time rather than lost
	}
	return stamp, strings.Join(notes, "\n\n"), late
}

// note marks key as shown and reports whether it was new.
func (r *ruleSessionRecord) note(key string) bool {
	if slices.Contains(r.Noticed, key) {
		return false
	}
	r.Noticed = append(r.Noticed, key)
	return true
}

func saveRuleSession(name string, rec ruleSessionRecord) bool {
	data, err := json.Marshal(rec)
	return err == nil && privatedir.WriteFile(ruleSessionDir, name, data) == nil
}
