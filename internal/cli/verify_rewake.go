package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/insajin/autopus-adk/pkg/content"
	"github.com/insajin/autopus-adk/pkg/privatedir"
)

// A turn that ends with a background run in flight, or on a promise to act
// when outside work finishes, expects something to wake the session. Claude
// Code's task notification usually does, but agents were seen idle for hours
// after their run had finished (2026-12-09). `auto verify rewake` runs as an
// asyncRewake Stop hook: it waits, and when the session has neither stopped
// again nor written to its transcript by the deadline, it exits 2 and Claude
// Code wakes the session with the message on stderr. A later stop of the
// same session takes the wake over through the marker file, so only the
// newest stop can wake it.

const (
	rewakeDefaultAfter = 20 * time.Minute
	rewakeMaxAfter     = 50 * time.Minute
	// rewakeActiveWindow is how recently the transcript must have changed for
	// the session to count as working; the wait then moves on in this step.
	rewakeActiveWindow = 2 * time.Minute
	rewakePollMax      = 30 * time.Second
	rewakeLabelCount   = 3
)

// rewakeHardStop ends every wait before Claude Code kills the hook.
var rewakeHardStop = time.Duration(content.RewakeHookTimeout)*time.Second - 2*time.Minute

// rewakeExit ends `auto verify rewake` or `auto verify teammate-idle` with
// exit status 2 after the message was written to stderr.
type rewakeExit struct{}

func (rewakeExit) Error() string    { return "hook asked to wake the session" }
func (rewakeExit) ExitCode() int    { return 2 }
func (rewakeExit) alreadyReported() {}

// rewakeClock is the time source of a wait; tests replace it.
type rewakeClock struct {
	now   func() time.Time
	sleep func(time.Duration)
}

var realRewakeClock = rewakeClock{now: time.Now, sleep: time.Sleep}

func newVerifyRewakeCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "rewake",
		Short: "asyncRewake Stop hook: wake a session that stopped on work nothing woke it for",
		Long: "Reads the Claude Code Stop payload on stdin. When the turn ended with background work in flight " +
			"(a shell, monitor, subagent or workflow) or on a promise to act when outside work finishes, and no scheduled wakeup is set, " +
			"it waits AUTOPUS_REWAKE_MINUTES (default 20, at most 50; AUTOPUS_REWAKE_AFTER takes a duration). A later stop " +
			"of the same session takes the wait over, and a prompt, task notification or reply in the transcript after the stop " +
			"ends it. At the deadline a session whose transcript changed in the last two " +
			"minutes is working and the wait moves on; otherwise it exits 2 and names what the session waited on, which Claude " +
			"Code turns into a wake. While agent-team teammates are in flight it also checks them from AUTOPUS_REWAKE_TEAM_MINUTES " +
			"(default 10) on, every two minutes, and wakes the idle session when one is stalled (a run it started ended and the " +
			"result never reached it), so it can message that teammate; once per stall. It wakes once per set of work until a stop with nothing in flight. It never waits where " +
			"Claude Code runs the hook in the foreground (`claude -p`: CLAUDE_CODE_SESSION_ATTENDED=0 or an SDK entrypoint). Every error exits 0. " +
			"AUTOPUS_REWAKE=off turns it off.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if runRewake(cmd.InOrStdin(), cmd.ErrOrStderr(), realRewakeClock) {
				return rewakeExit{}
			}
			return nil
		},
	}
}

// runRewake reports whether the session is to be woken; the message is
// already written to stderr when it is.
func runRewake(stdin io.Reader, stderr io.Writer, clock rewakeClock) bool {
	stopped := clock.now()
	var in stopHookInput
	if json.NewDecoder(stdin).Decode(&in) != nil || strings.EqualFold(os.Getenv("AUTOPUS_REWAKE"), "off") ||
		rewakeRunsInline() || !inflightSessionID.MatchString(in.SessionID) || !readableClaudeTranscript(in) {
		return false
	}
	labels, key := rewakeTargets(in)
	team := rewakeTeammates(in)
	if len(in.SessionCrons) > 0 || len(labels) == 0 && len(team) == 0 {
		// Nothing to wait on: an older wait of this session ends, and the
		// next set of work may wake it again.
		for _, name := range []string{".rewake", ".rewoke", ".rewoke-team"} {
			_ = privatedir.Remove(inflightDir, in.SessionID+name)
		}
		return false
	}
	if len(labels) == 0 {
		_ = privatedir.Remove(inflightDir, in.SessionID+".rewoke")
	}
	if len(team) == 0 {
		_ = privatedir.Remove(inflightDir, in.SessionID+".rewoke-team")
	}
	w := rewakeWait{after: rewakeAfter(), teamAfter: rewakeTeamAfter()}
	if woke, err := privatedir.ReadFile(inflightDir, in.SessionID+".rewoke"); len(labels) > 0 && (err != nil || string(woke) != key) {
		w.own = true
	}
	var watch *teamWatch
	if len(team) > 0 {
		watch = &teamWatch{session: in.SessionID, transcript: in.TranscriptPath, labels: team}
		w.team = watch.due
	}
	if !w.own && w.team == nil {
		_ = privatedir.Remove(inflightDir, in.SessionID+".rewake")
		return false
	}
	nonce := rewakeNonce()
	if nonce == "" || privatedir.WriteFile(inflightDir, in.SessionID+".rewake", []byte(nonce)) != nil {
		return false
	}
	start := clock.now()
	byTeam, ok := waitRewake(in.SessionID, nonce, transcriptMark(in.TranscriptPath, stopped), w, clock)
	if !ok {
		return false
	}
	_ = privatedir.Remove(inflightDir, in.SessionID+".rewake")
	ko := inflightKorean(in.Cwd)
	if byTeam {
		_ = privatedir.WriteFile(inflightDir, in.SessionID+".rewoke-team", []byte(watch.key))
		fmt.Fprintln(stderr, rewakeTeamMessage(watch.stalled, ko))
		return true
	}
	_ = privatedir.WriteFile(inflightDir, in.SessionID+".rewoke", []byte(key))
	fmt.Fprintln(stderr, rewakeMessage(labels, clock.now().Sub(start), ko))
	return true
}

// rewakeRunsInline reports a Claude Code that runs an asyncRewake hook in
// the foreground: a non-interactive session without streaming input (`claude
// -p`) does, and would sit through the whole wait. Its hooks see
// CLAUDE_CODE_SESSION_ATTENDED=0 or an SDK entrypoint; neither is set
// outside Claude Code, where the hook is run by hand.
func rewakeRunsInline() bool {
	switch os.Getenv("CLAUDE_CODE_ENTRYPOINT") {
	case "sdk-cli", "sdk-ts", "sdk-py", "mcp", "claude-code-github-action":
		return true
	}
	return os.Getenv("CLAUDE_CODE_SESSION_ATTENDED") == "0"
}

// rewakeTaskTypes are the background tasks whose end is the agent's to act
// on. Teammates report through their own messages and are watched only for
// a lost result (verify_rewake_team.go); Claude Code's own housekeeping tasks
// end without needing the agent.
var rewakeTaskTypes = []string{"shell", "monitor", "subagent", "workflow"}

// rewakeTargets returns the labels of what the turn left to wait on, and a
// key that names that set: the task ids, or the clause of the promise.
func rewakeTargets(in stopHookInput) (labels []string, key string) {
	var ids []string
	for _, task := range in.BackgroundTasks {
		if !slices.Contains(rewakeTaskTypes, task.Type) {
			continue
		}
		label := task.label()
		labels = append(labels, label)
		ids = append(ids, firstNonEmpty(cleanInflightLabel(task.ID, 128), label))
	}
	slices.Sort(ids)
	if len(labels) == 0 {
		if promise, clause := pendingPromiseClause(in.LastAssistantMessage); promise != "" {
			p := "\"" + cleanInflightLabel(clause, inflightLabelMax) + "\""
			return []string{p}, "promise\x00" + cleanInflightLabel(clause, 4096)
		}
		return nil, ""
	}
	return labels, "tasks\x00" + strings.Join(ids, "\x00")
}

func rewakeMessage(labels []string, waited time.Duration, ko bool) string {
	what, ago := shownLabels(labels), rewakeAgo(waited, ko)
	if ko {
		return fmt.Sprintf("auto verify rewake: 이 세션은 %s 전에 %s 을(를) 기다리며 턴을 끝냈고, 그 뒤로 아무것도 세션을 깨우지 않았습니다. "+
			"끝났는지 지금 확인하세요. 끝났다면 결과대로 이어서 진행하고, 아직 돌고 있다면 실제로 깨워 줄 waiter(Monitor until-loop, "+
			"`gh run watch`)를 남기거나 남은 일을 한 줄로 말하고 턴을 끝내세요. (AUTOPUS_REWAKE=off로 끕니다)", ago, what)
	}
	return fmt.Sprintf("auto verify rewake: this session ended its turn %s ago waiting on %s, and nothing has woken it since. "+
		"Check now whether it finished. If it did, act on the result; if it still runs, leave a real waiter (a Monitor "+
		"until-loop, `gh run watch`) or end the turn saying what remains. (AUTOPUS_REWAKE=off turns this off)", ago, what)
}

// rewakeAgo is the wait in whole minutes, or seconds under a minute.
func rewakeAgo(waited time.Duration, ko bool) string {
	switch {
	case waited >= time.Minute && ko:
		return fmt.Sprintf("%d분", int(waited.Minutes()))
	case waited >= time.Minute:
		return fmt.Sprintf("%d min", int(waited.Minutes()))
	case ko:
		return fmt.Sprintf("%d초", int(waited.Seconds()))
	}
	return fmt.Sprintf("%d s", int(waited.Seconds()))
}
