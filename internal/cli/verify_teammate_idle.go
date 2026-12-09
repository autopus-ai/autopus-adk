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
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/insajin/autopus-adk/pkg/privatedir"
)

// An agent-team teammate runs SubagentStop, not Stop, when its turn ends, so
// the waiter gate never sees it: a teammate that says "waiting for the
// build" with nothing left to wake it goes idle until the lead pings it.
// `auto verify teammate-idle` runs on Claude Code's TeammateIdle event,
// where exit 2 shows stderr to the teammate and keeps it working.

const (
	teammateStateSuffix   = ".teammate"
	teammateIdleMaxBlocks = 3
	teammateIdleWindow    = time.Hour
)

// teammateAgentID is the agent id shape a teammate transcript is looked up
// by; the id becomes part of a file name.
var teammateAgentID = regexp.MustCompile(`^[A-Za-z0-9_@-][A-Za-z0-9_@.-]{0,199}$`)

type teammateIdleInput struct {
	SessionID      string `json:"session_id"`
	TranscriptPath string `json:"transcript_path"`
	Cwd            string `json:"cwd"`
	AgentID        string `json:"agent_id"`
	TeammateName   string `json:"teammate_name"`
	TeamName       string `json:"team_name"`
}

// teammateIdleState is the loop guard of one teammate: the hash of the last
// message it was blocked on and when it was blocked.
type teammateIdleState struct {
	Hash   string      `json:"hash"`
	Blocks []time.Time `json:"blocks"`
}

func newVerifyTeammateIdleCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "teammate-idle",
		Short: "TeammateIdle hook: keep a teammate working that goes idle on a promise nothing will wake it for",
		Long: "Reads the Claude Code TeammateIdle payload on stdin and the teammate's transcript. When its last message " +
			"promises to act once outside work finishes and its turn left no background task, monitor, watch or scheduled " +
			"wakeup, it exits 2 with the reason on stderr, which keeps the teammate working. It blocks at most once per " +
			"distinct last message and three times per teammate per hour. Every error exits 0. AUTOPUS_WAITER_STOP=off turns it off.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if runTeammateIdle(cmd.InOrStdin(), cmd.ErrOrStderr(), time.Now()) {
				return rewakeExit{}
			}
			return nil
		},
	}
}

// runTeammateIdle reports whether the teammate is kept working; the reason
// is already written to stderr when it is.
func runTeammateIdle(stdin io.Reader, stderr io.Writer, now time.Time) bool {
	var in teammateIdleInput
	if json.NewDecoder(stdin).Decode(&in) != nil || strings.EqualFold(os.Getenv("AUTOPUS_WAITER_STOP"), "off") ||
		!inflightSessionID.MatchString(in.SessionID) {
		return false
	}
	lines, sidechain := teammateTranscript(in)
	if lines == nil {
		return false
	}
	replies := turnRepliesIn(lines, sidechain)
	if len(replies) == 0 {
		return false
	}
	last := replies[len(replies)-1]
	promise := pendingPromise(last)
	if promise == "" || turnHasWaiter(turnToolUsesIn(lines, sidechain)) {
		return false
	}
	if !teammateIdleAllowed(in, last, now) {
		return false
	}
	fmt.Fprintln(stderr, teammatePromiseReason(promise))
	return true
}

// teammateTranscript returns the lines of the teammate's own transcript. An
// in-process teammate writes <session>/subagents/agent-<agent_id>.jsonl next
// to the session transcript, all of it sidechain entries; a teammate in its
// own process has the payload's transcript_path to itself.
func teammateTranscript(in teammateIdleInput) (lines [][]byte, sidechain bool) {
	if in.TranscriptPath == "" {
		return nil, false
	}
	if in.AgentID == "" {
		return transcriptTail(in.TranscriptPath, turnTranscriptTail), false
	}
	// With an agent id, transcript_path is the lead's: reading it would
	// judge the lead's promise, so no teammate file means no judgment.
	if !teammateAgentID.MatchString(in.AgentID) || strings.Contains(in.AgentID, "..") {
		return nil, false
	}
	path := filepath.Join(strings.TrimSuffix(in.TranscriptPath, ".jsonl"), "subagents", "agent-"+in.AgentID+".jsonl")
	if info, err := os.Stat(path); err != nil || !info.Mode().IsRegular() {
		return nil, false
	}
	return transcriptTail(path, turnTranscriptTail), true
}

// teammateIdleAllowed applies the loop guard and records the block it
// allows. Each teammate has its own state file, so teammates going idle at
// once do not overwrite each other's guard. A state it cannot write allows
// nothing, so a broken state directory never turns into a block on every idle.
func teammateIdleAllowed(in teammateIdleInput, last string, now time.Time) bool {
	who := sha256.Sum256([]byte(firstNonEmpty(in.AgentID, in.TeamName+"/"+in.TeammateName)))
	name := in.SessionID + "." + hex.EncodeToString(who[:8]) + teammateStateSuffix
	var state teammateIdleState
	if data, err := privatedir.ReadFile(inflightDir, name); err == nil {
		_ = json.Unmarshal(data, &state)
	}
	sum := sha256.Sum256([]byte(last))
	hash := hex.EncodeToString(sum[:])
	if state.Hash == hash {
		return false
	}
	var recent []time.Time
	for _, at := range state.Blocks {
		if now.Sub(at) < teammateIdleWindow && !at.After(now) {
			recent = append(recent, at)
		}
	}
	if len(recent) >= teammateIdleMaxBlocks {
		return false
	}
	data, err := json.Marshal(teammateIdleState{Hash: hash, Blocks: append(recent, now)})
	return err == nil && privatedir.WriteFile(inflightDir, name, data) == nil
}

func teammatePromiseReason(promise string) string {
	return "auto verify teammate-idle: your last message promises to act later (\"" + promise + "\"), but this turn left " +
		"nothing to wake you when that comes due: no background task, monitor, watch or scheduled wakeup. Going idle now " +
		"leaves you asleep until the lead pings you. Check now whether the work finished and act on the result. If it still " +
		"runs, leave a waiter that wakes you: the Monitor tool with an until-loop on the real condition and a deadline, or " +
		"a background shell run you wait on. If you will not follow up, tell the lead so in one line with SendMessage. " +
		"Set AUTOPUS_WAITER_STOP=off to disable this check."
}
