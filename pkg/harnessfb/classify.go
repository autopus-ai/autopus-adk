package harnessfb

import (
	"path"
	"regexp"
	"strings"
)

// toolInput is the part of a tool call's input classify reads.
type toolInput struct {
	Command      string `json:"command"`
	SubagentType string `json:"subagent_type"`
	Description  string `json:"description"`
	To           string `json:"to"`
	Name         string `json:"name"`
	FilePath     string `json:"file_path"`
	NotebookPath string `json:"notebook_path"`
	Content      string `json:"content"`
}

// testCommand matches a shell command that runs a test suite.
var testCommand = regexp.MustCompile(`(^|[\s;&|(])(go test|gotestsum|pytest|python3? -m (pytest|unittest)|` +
	`(npm|pnpm|yarn|bun)( run)? test|npx (vitest|jest)|vitest|jest|cargo (test|nextest)|mvn( -\S+)* (test|verify)|` +
	`gradlew? (test|check)|make (test|check)|auto (qa (run|exec)|test))\b`)

// reviewAgent matches a sub-agent type that reviews, reviewTask a
// description that asks for a review in its first words, and fixTask one
// that starts by asking to fix what a review found.
var (
	reviewAgent = regexp.MustCompile(`(?i)review|audit`)
	reviewTask  = regexp.MustCompile(`(?i)^\W*(\S+\s+){0,2}(re-?)?review\b|^\W*(\S+\s+){0,2}\S*리뷰`)
	fixTask     = regexp.MustCompile(`(?i)^\W*(fix|apply|address|implement|resolve|repair|handle|rework|correct|patch|update)\b|수정|반영|고치|고쳐`)
)

// readOnlyAgents are sub-agent types that read and report without editing
// the product: neither a review of it nor a change to it.
var readOnlyAgents = map[string]bool{"explore": true, "plan": true, "qa-explorer": true, "ux-validator": true,
	"claude-code-guide": true, "web-fetch": true, "statusline-setup": true}

// genericAgents are sub-agent types whose job only the description names.
// A fork is not one of them: it is the agent's own context copied, so its
// review is not independent.
var genericAgents = map[string]bool{"": true, "general-purpose": true, "claude": true}

// classify names what a tool call spends time on: "test" for a shell
// command that runs tests, "review" for a reviewer sub-agent (or a message
// that resumes one), "review-msg" for a message to a reviewer teammate (its
// review arrives later as a teammate message), "readonly" for a sub-agent
// that only reads, "agent" for another sub-agent (it may edit files), "bash"
// for any other shell command (its result may be a timeout).
func classify(tool string, in toolInput, reviewers, teammates map[string]bool) string {
	switch tool {
	case "Bash":
		if testCommand.MatchString(in.Command) {
			return "test"
		}
		return "bash"
	case "Agent", "Task":
		t := strings.ToLower(in.SubagentType)
		fix := fixTask.MatchString(in.Description)
		switch {
		case reviewAgent.MatchString(t) && !fix:
			return "review"
		case readOnlyAgents[t]:
			return "readonly"
		case genericAgents[t] && !fix && reviewTask.MatchString(in.Description):
			return "review"
		}
		return "agent"
	case "SendMessage":
		switch {
		case reviewers[in.To] && teammates[in.To]:
			return "review-msg"
		case reviewers[in.To]:
			return "review"
		}
	}
	return ""
}

// editCommand matches a shell command that edits files in place; writes
// through a redirect or tee are judged by their target (writesTree).
var editCommand = regexp.MustCompile(`\bsed -i|\bperl -\w*i|apply_patch|\bgit (apply|am|restore|checkout --)|python3? - <<`)

// writeTarget is a file a command writes through >, >> or tee.
// The operator follows a separator or the start of a line and its target
// is on the same line, so a heredoc's last line (EOF) or a comparison in an
// awk or jq program (>=, > 0) is not one.
var writeTarget = regexp.MustCompile(`(?m)(?:^|[\s;&|(])(?:\d?>>?|tee(?:[ \t]+-a)?)[ \t]*([^\s|;&<>()]+)`)

// writesTree reports a redirect or tee into a file under cwd (or a
// relative path): a log under /tmp, $TMPDIR or /dev/null is not an edit.
func writesTree(command, cwd string) bool {
	for _, m := range writeTarget.FindAllStringSubmatchIndex(command, -1) {
		if quoted(command[:m[0]]) {
			continue // inside an awk, jq or shell string: a comparison
		}
		t := strings.Trim(command[m[2]:m[3]], `'"`)
		switch {
		case t == "" || strings.HasPrefix(t, "&") || strings.HasPrefix(t, "$") || strings.HasPrefix(t, "~") ||
			strings.HasPrefix(t, "=") || numeric(t):
		case strings.HasPrefix(t, "/"):
			if cwd != "" && strings.HasPrefix(t, strings.TrimSuffix(cwd, "/")+"/") {
				return true
			}
		default: // a relative path is in the tree, Makefile or LICENSE too
			return true
		}
	}
	return false
}

// isEdit reports a tool call that changes files in the work tree: an edit
// of a file outside cwd (a scratch note, a temp script) is not one.
func isEdit(tool string, in toolInput, cwd string) bool {
	switch tool {
	case "Edit", "Write", "MultiEdit", "NotebookEdit":
		p := in.FilePath
		if p == "" {
			p = in.NotebookPath
		}
		return !strings.HasPrefix(p, "/") || cwd == "" || strings.HasPrefix(p, strings.TrimSuffix(cwd, "/")+"/")
	case "Bash":
		return editCommand.MatchString(in.Command) || writesTree(in.Command, cwd)
	}
	return false
}

// notPrompt are the user-role texts the harness writes, not the user.
var notPrompt = []string{"Stop hook feedback", "<task-notification", "[SYSTEM", "<system-reminder",
	"Caveat:", "<command-", "<local-command", "[Request interrupted", "<agent-message", "This session is being continued",
	"Another Claude session sent a message", "[Cross-session delivery notice]", "Base directory for this skill", "<teammate-message"}

// isPrompt reports a user-role text the user typed.
func isPrompt(text string) bool {
	t := strings.TrimSpace(text)
	if t == "" {
		return false
	}
	for _, p := range notPrompt {
		if strings.HasPrefix(t, p) {
			return false
		}
	}
	return true
}

var notificationID = regexp.MustCompile(`<tool-use-id>([^<\s]+)</tool-use-id>`)

// notification returns the tool call a background-task notification ends.
// completed reports a task notification whose agent finished: one that
// failed, was killed or stopped did not.
func completed(text string) bool {
	m := notificationStatus.FindStringSubmatch(text)
	return m == nil || m[1] == "completed"
}

var notificationStatus = regexp.MustCompile(`<status>\s*([a-z_]+)\s*</status>`)

func notification(text string) (string, bool) {
	if !strings.Contains(text, "<task-notification>") {
		return "", false
	}
	m := notificationID.FindStringSubmatch(text)
	if m == nil {
		return "", false
	}
	return m[1], true
}

// blockKind names what a Stop hook block was about, from the hook's
// command and, for the verification gate, how its reason starts.
func blockKind(command, reason string) string {
	fields := strings.Fields(command)
	if len(fields) == 0 {
		return "other"
	}
	// "auto verify stop --budget 15m0s" is still the verification gate.
	verb := ""
	if len(fields) >= 3 && path.Base(fields[0]) == "auto" && fields[1] == "verify" {
		verb = fields[2]
	}
	switch verb {
	case "language":
		return "language"
	case "stop":
		switch {
		case strings.HasPrefix(reason, "Verification failed"):
			return "verify"
		case strings.HasPrefix(reason, "Possible credential"):
			return "secret"
		case strings.HasPrefix(reason, "Test-first"):
			return "test-first"
		case strings.Contains(reason, "verification round"):
			return "followup"
		case strings.Contains(reason, "versions"):
			return "version"
		}
		return "verify-other"
	}
	return "hook:" + path.Base(fields[0])
}

// quoted reports whether the end of prefix is inside a quoted string, or
// inside $(( )) arithmetic.
func quoted(prefix string) bool {
	var open byte
	for i := 0; i < len(prefix); i++ {
		c := prefix[i]
		switch {
		case open == '"' && c == '\\':
			i++
		case open != 0 && c == open:
			open = 0
		case open == 0 && (c == '"' || c == '\''):
			open = c
		}
	}
	return open != 0 || strings.LastIndex(prefix, "$((") > strings.LastIndex(prefix, "))")
}

// numeric is a comparison's operand (> 0, > 1.5), not a file name such as
// 000963_policies.up.sql.
func numeric(t string) bool { return strings.Trim(t, "0123456789.") == "" }
