package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strings"
)

// The waiter gate stops a turn from ending on a promise nothing will keep.
// A turn that pushes a branch, opens a pull request or starts a CI run has
// work in flight outside the session; when it ends with no background task,
// monitor or watch left, nothing wakes the session when that work finishes,
// and the user is left to ask whether anything is still happening. An audit
// of five long sessions (2026-10 to 2026-12) found 140 such progress pings;
// turn ends this gate would have blocked were followed by a ping or a
// "carry on" nudge 45% of the time, against 29% for all other turn ends.
// The gate only presents the evidence: the agent decides whether to start a
// waiter or to say plainly that it is stopping.

// outwardCommand matches a shell command that starts work which finishes
// outside the session. A plain merge finishes in the call and is not one;
// a merge queued with --auto is.
var outwardCommand = regexp.MustCompile(
	`\bgit(?:\s+-[cC]\s+\S+)*\s+push\b` +
		`|\bgh\s+pr\s+(?:create|ready)\b` +
		`|\bgh\s+pr\s+merge\b[^\n;&|]*--auto\b` +
		`|\bgh\s+workflow\s+run\b` +
		`|\bgh\s+run\s+rerun\b`)

// noWorkPush matches the arguments of a push that starts nothing outside
// the session: deleting a remote ref (--delete, -d, :ref) finishes in the
// call, and a dry run changes nothing.
var noWorkPush = regexp.MustCompile(`(^|\s)(--delete|-d|--dry-run|-n|:\S+)(\s|$)`)

// outwardIn returns the last command in a shell line that starts outside
// work, skipping pushes that only delete refs or dry-run.
func outwardIn(command string) string {
	found := ""
	for _, at := range outwardCommand.FindAllStringIndex(command, -1) {
		m := command[at[0]:at[1]]
		if strings.HasPrefix(m, "git") {
			rest := command[at[1]:]
			if end := strings.IndexAny(rest, "\n;&|"); end >= 0 {
				rest = rest[:end]
			}
			if noWorkPush.MatchString(rest) {
				continue
			}
		}
		found = m
	}
	return found
}

// waitCommand matches a shell command that waits for such work in the turn.
var waitCommand = regexp.MustCompile(`\bgh\s+run\s+watch\b|\bgh\s+pr\s+checks\b[^\n;&|]*--watch\b`)

// waiterTools are tools whose use leaves something that wakes the session.
var waiterTools = map[string]bool{"Monitor": true, "ScheduleWakeup": true}

type turnToolUse struct {
	Type  string `json:"type"`
	Name  string `json:"name"`
	Input struct {
		Command         string `json:"command"`
		RunInBackground bool   `json:"run_in_background"`
	} `json:"input"`
}

// isWaiter reports whether a tool call leaves something that wakes the
// session: a monitor, a scheduled wakeup, a background shell or a watch.
func isWaiter(use turnToolUse) bool {
	return waiterTools[use.Name] || use.Name == "Bash" && (use.Input.RunInBackground || waitCommand.MatchString(use.Input.Command))
}

// pendingOutward returns the last command in the turn that started outside
// work with no wait after it, or "" when there is none.
func pendingOutward(uses []turnToolUse) string {
	pending := ""
	for _, use := range uses {
		switch {
		case isWaiter(use):
			pending = ""
		case use.Name == "Bash":
			if m := outwardIn(use.Input.Command); m != "" {
				pending = m
			}
		}
	}
	return pending
}

// turnHasWaiter reports whether any call in the turn left a waiter.
func turnHasWaiter(uses []turnToolUse) bool {
	for _, use := range uses {
		if isWaiter(use) {
			return true
		}
	}
	return false
}

// turnToolUses returns the tool calls the main session made in the current
// turn, oldest first. A missing or unreadable transcript yields nil.
func turnToolUses(path string) []turnToolUse {
	return turnToolUsesIn(transcriptTail(path, turnTranscriptTail), false)
}

// turnToolUsesIn is turnToolUses over transcript lines. sidechain keeps
// sidechain entries, which is all an agent's own transcript holds.
func turnToolUsesIn(lines [][]byte, sidechain bool) []turnToolUse {
	var uses []turnToolUse
	for i := len(lines) - 1; i >= 0; i-- {
		var entry transcriptEntry
		if json.Unmarshal(lines[i], &entry) != nil || entry.IsSidechain && !sidechain {
			continue
		}
		if _, prompt := entryTexts(entry); prompt {
			break
		}
		if entry.Type != "assistant" {
			continue
		}
		var parts []turnToolUse
		if json.Unmarshal(entry.Message.Content, &parts) != nil {
			continue
		}
		var calls []turnToolUse
		for _, part := range parts {
			if part.Type == "tool_use" {
				calls = append(calls, part)
			}
		}
		uses = append(calls, uses...)
	}
	return uses
}

// waiterGate blocks the stop once when the turn left outside work running
// with nothing to wake the session, or ended on a promise nothing will keep
// (see verify_stop_promise.go). A stop that answers an earlier block, a
// session with a background task still running or a scheduled wakeup
// (session_crons), or a transcript it cannot read passes. Codex uses its own synchronous check.
func waiterGate(in stopHookInput) *stopHookOutput {
	if strings.EqualFold(os.Getenv("AUTOPUS_WAITER_STOP"), "off") ||
		in.StopHookActive || len(in.BackgroundTasks) > 0 || len(in.SessionCrons) > 0 {
		return nil
	}
	if in.TurnID != "" && in.SessionID != "" && (in.HookEventName == "Stop" || in.HookEventName == "SubagentStop") {
		return codexWaiter(in)
	}
	uses := turnToolUses(in.TranscriptPath)
	cmd := pendingOutward(uses)
	if cmd == "" {
		promise := pendingPromise(in.LastAssistantMessage)
		if promise == "" || !readableClaudeTranscript(in) || turnHasWaiter(uses) {
			return nil
		}
		return &stopHookOutput{Decision: "block", Reason: promiseReason(promise)}
	}
	return &stopHookOutput{Decision: "block", Reason: fmt.Sprintf(
		"This turn started work that finishes outside the session (`%s`), and nothing is left to wake you when it does: "+
			"no background task, monitor or watch follows it. If you will act on its result (CI, a review, a merge queue, a deploy), "+
			"start a waiter now that exits when the result is in, run in the background so the turn can end: "+
			"`gh run watch <run-id> --exit-status`, `gh pr checks <number> --watch`, or the Monitor tool with an until-loop and a deadline. "+
			"Then end the turn and act when it reports. If you will not follow up, say so in one line and name what the user should check next. "+
			"Do not promise to report a result that nothing will wake you for. Set AUTOPUS_WAITER_STOP=off to disable this check.", cmd)}
}
