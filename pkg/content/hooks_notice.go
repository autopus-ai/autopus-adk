package content

import "github.com/insajin/autopus-adk/pkg/adapter"

// ruleNoticeCommand is the prompt hook that says which harness rule version
// a session loaded and, once, that the files changed since. Claude Code has
// the same notice through `auto rules sticky`.
const ruleNoticeCommand = "auto rules notice --platform "

// generateRuleNoticeHook registers the notice on each platform's own
// prompt event, each observed firing in the installed CLI: Codex
// UserPromptSubmit (additionalContext), Antigravity PreInvocation
// (injectSteps; it fires before every model call, and the command answers
// only the first), and Gemini CLI BeforeAgent (additionalContext). omp and
// OpenCode run the command from their generated extension and plugin.
func generateRuleNoticeHook(platform string) []adapter.HookConfig {
	var event, dialect string
	switch platform {
	case "codex":
		event, dialect = "UserPromptSubmit", "codex"
	case "antigravity-cli":
		event, dialect = "PreInvocation", "agy"
	case "gemini", "gemini-cli":
		event, dialect = "BeforeAgent", "gemini"
	default:
		return nil
	}
	return []adapter.HookConfig{{Event: event, Type: "command", Command: ruleNoticeCommand + dialect,
		Timeout: translateHookTimeout(10, platform)}}
}
