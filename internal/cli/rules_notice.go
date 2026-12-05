package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/insajin/autopus-adk/pkg/privatedir"
)

// ruleNoticePlatforms are the platforms whose prompt hook runs
// `auto rules notice`, each with the surface its sessions load at start.
// Claude Code is not here: its UserPromptSubmit hook is `auto rules sticky`,
// which says the same and also re-attaches rule bodies.
var ruleNoticePlatforms = map[string]ruleSurfaceSpec{
	"codex": {platform: "codex", files: []string{"AGENTS.md", ".codex/config.toml"},
		dirs: []string{".codex/agents/"}, loads: "AGENTS.md, the Codex config and the agent definitions"},
	"agy": antigravityRuleSurface,
	// Gemini CLI reads the compatibility files the Antigravity adapter writes.
	"gemini": antigravityRuleSurface,
	"omp": {platform: "omp", dirs: []string{".omp/rules/", ".omp/agents/"},
		loads: "the rules and the agent definitions"},
	"opencode": {platform: "opencode", files: []string{"AGENTS.md"},
		dirs: []string{".opencode/rules/", ".opencode/agents/"}, loads: "AGENTS.md, the rules and the agent definitions"},
}

var antigravityRuleSurface = ruleSurfaceSpec{platform: "antigravity-cli", files: []string{"GEMINI.md"},
	dirs:  []string{".gemini/rules/", ".gemini/agents/", ".agents/plugins/autopus/rules/", ".agents/plugins/autopus/agents/"},
	loads: "GEMINI.md, the rules and the agent definitions"}

// ruleNoticePayload is the union of the prompt hook payloads read: Codex
// and Gemini CLI send session_id and cwd, Antigravity sends conversationId,
// cwd and invocationNum, and the omp and OpenCode plugins build
// {session_id, cwd} themselves.
type ruleNoticePayload struct {
	SessionID      string `json:"session_id"`
	ConversationID string `json:"conversationId"`
	Cwd            string `json:"cwd"`
	InvocationNum  *int   `json:"invocationNum"`
}

func newRulesNoticeCmd() *cobra.Command {
	var platform string
	cmd := &cobra.Command{
		Use:   "notice --platform <codex|agy|gemini|omp|opencode>",
		Short: "Say which harness rule version a session loaded, and when the files changed since (prompt hook)",
		Long: "Reads a prompt hook payload from stdin. At a session's first prompt it notes which auto version generated " +
			"the instructions the session loaded; when those files have changed since, it says so once and suggests a new " +
			"session. Output is the platform's context-injection JSON, nothing when there is nothing to say. Never blocks: " +
			"exit 0 on every path. Claude Code uses `auto rules sticky` instead.",
		Args:          cobra.NoArgs,
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			fireRuleNotice(platform, cmd.InOrStdin(), cmd.OutOrStdout())
			return nil
		},
	}
	cmd.Flags().StringVar(&platform, "platform", "", "Platform whose payload and output format to use")
	return cmd
}

// fireRuleNotice writes the platform's notice for one prompt. Any failure
// says nothing: a prompt hook must never stand between the user and the
// model.
func fireRuleNotice(platform string, stdin io.Reader, stdout io.Writer) {
	defer func() { _ = recover() }()
	spec, ok := ruleNoticePlatforms[platform]
	if !ok || os.Getenv("AUTOPUS_RULE_NOTICE") == "off" {
		return
	}
	data, _ := io.ReadAll(io.LimitReader(stdin, stickyPayloadBytes))
	var p ruleNoticePayload
	_ = json.Unmarshal(data, &p)
	if p.InvocationNum != nil && *p.InvocationNum > 0 {
		// Antigravity runs the hook before every model call of a turn.
		return
	}
	session := p.SessionID
	if session == "" {
		session = p.ConversationID
	}
	cwd := p.Cwd
	if info, err := os.Stat(cwd); cwd == "" || !filepath.IsAbs(cwd) || err != nil || !info.IsDir() {
		// Antigravity runs hooks from .agents/, so the payload's cwd wins;
		// the process directory is the fallback.
		if cwd, _ = os.Getwd(); cwd == "" {
			return
		}
	}
	text := ruleSessionNotice(spec, session, cwd)
	if text == "" {
		return
	}
	var out any
	switch platform {
	case "codex":
		out = map[string]any{"hookSpecificOutput": map[string]string{"hookEventName": "UserPromptSubmit", "additionalContext": text}}
	case "gemini":
		out = map[string]any{"hookSpecificOutput": map[string]string{"hookEventName": "BeforeAgent", "additionalContext": text}}
	case "agy":
		out = map[string]any{"injectSteps": []any{map[string]any{"systemMessage": map[string]string{"systemMessage": text}}}}
	default:
		out = map[string]string{"additionalContext": text}
	}
	encoded, err := json.Marshal(out)
	if err == nil {
		_, _ = stdout.Write(append(encoded, '\n'))
	}
}

// ruleSessionNotice records the surface a session loaded at its first
// prompt and says so, then says once when the files changed since. It is
// the start and stale half of ruleVersionNotes for platforms without
// re-attached rule bodies; records are kept per platform.
func ruleSessionNotice(spec ruleSurfaceSpec, session, cwd string) string {
	loaded, ok := loadedSurfaceFor(cwd, spec)
	if session == "" || !ok {
		return ""
	}
	name := spec.platform + "-" + unsafeRuleSession.ReplaceAllString(session, "_") + ".json"
	var rec ruleSessionRecord
	data, err := privatedir.ReadFile(ruleSessionDir, name)
	if err != nil || json.Unmarshal(data, &rec) != nil || rec.Start.Root == "" {
		rec = ruleSessionRecord{Start: loaded}
		if !saveRuleSession(name, rec) {
			return ""
		}
		return fmt.Sprintf("Harness rules in force for this session: %s loaded at its start were generated by auto %s (%s).",
			spec.loads, loaded.Version, loaded.Root)
	}
	start := rec.Start
	now, ok := surfaceAtFor(start.Root, spec)
	if !ok || now.Digest == start.Digest || !rec.note("stale:"+now.Digest) || !saveRuleSession(name, rec) {
		return ""
	}
	return fmt.Sprintf("Harness notice: this session's instructions are out of date. It loaded %s from auto %s at its "+
		"start; the files in %s have changed since and are now auto %s. Tell the user, and suggest starting a new "+
		"session to load them.", spec.loads, start.Version, start.Root, now.Version)
}
