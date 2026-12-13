package cli

import (
	"fmt"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/insajin/autopus-adk/pkg/privatedir"
)

// A teammate that went idle waiting on its own background run sleeps for good
// when Claude Code never hands it the completion notification (#482: a gate
// teammate and its lead sat idle for five hours while the notification stayed
// queued in the lead's transcript). No hook fires for the teammate then, and
// a message from the lead is what wakes it. So while teammates are in flight
// the lead's rewake also watches them, with the judgment the statusline uses
// (teammateState): when one is stalled, its run ended and the result never
// reached it, and the lead is idle, the lead is woken to message it. Teammates
// that are working, waiting on a run still going, or idle with nothing
// pending never wake the lead.

const (
	// rewakeTeamDefaultAfter is when the team is first checked.
	rewakeTeamDefaultAfter = 10 * time.Minute
	// rewakeTeamPoll is how often the team is checked after that.
	rewakeTeamPoll = 2 * time.Minute
)

// rewakeTeammates returns the labels of the teammates in flight.
func rewakeTeammates(in stopHookInput) []string {
	var labels []string
	for _, task := range in.BackgroundTasks {
		if task.Type == "teammate" {
			labels = append(labels, task.label())
		}
	}
	return labels
}

// teamWatch finds the stalled teammates of one session; the key names them
// and their last write, so a teammate is woken for again only after it
// worked and stalled anew.
type teamWatch struct {
	session, transcript string
	labels              []string
	stalled             []string
	key                 string
}

// due reports whether a stalled teammate the lead was not yet woken for
// exists now.
func (w *teamWatch) due(now time.Time) bool {
	probe := newInflightProbe(w.transcript, w.session, now)
	probe.teammates = w.labels
	var stalled, parts []string
	for _, label := range w.labels {
		if probe.teammateState(label) != stateStalled {
			continue
		}
		// Stalled also covers a teammate stopped by an API error (a usage
		// limit) or whose tool result the model never answered; only a lost
		// run result is the lead's to deliver.
		path, ok := probe.teammateTranscript(label)
		if !ok {
			continue
		}
		if view := probe.teammateView(path); view == nil || view.apiError || !view.turnEnded() {
			continue
		}
		stalled = append(stalled, label)
		stamp := ""
		if info, err := os.Stat(path); err == nil {
			stamp = strconv.FormatInt(info.ModTime().UnixNano(), 10)
		}
		parts = append(parts, label+"\x00"+stamp)
	}
	if len(stalled) == 0 {
		return false
	}
	slices.Sort(parts)
	key := "team\x00" + strings.Join(parts, "\x00")
	if woke, err := privatedir.ReadFile(inflightDir, w.session+".rewoke-team"); err == nil && string(woke) == key {
		return false
	}
	w.stalled, w.key = stalled, key
	return true
}

// rewakeTeamAfter reads when the team is first checked from
// AUTOPUS_REWAKE_TEAM_MINUTES (default 10, at most the rewake maximum).
func rewakeTeamAfter() time.Duration {
	m, err := strconv.ParseFloat(os.Getenv("AUTOPUS_REWAKE_TEAM_MINUTES"), 64)
	if err != nil || m <= 0 || math.IsNaN(m) {
		return rewakeTeamDefaultAfter
	}
	return time.Duration(math.Min(m, rewakeMaxAfter.Minutes()) * float64(time.Minute))
}

func shownLabels(labels []string) string {
	shown := labels[:min(len(labels), rewakeLabelCount)]
	what := strings.Join(shown, ", ")
	if extra := len(labels) - len(shown); extra > 0 {
		what += fmt.Sprintf(" (+%d)", extra)
	}
	return what
}

func rewakeTeamMessage(stalled []string, ko bool) string {
	what := shownLabels(stalled)
	if ko {
		return fmt.Sprintf("auto verify rewake: 팀원(%s)이 시작한 백그라운드 실행은 끝났는데 그 결과가 팀원에게 전달되지 않았고, "+
			"팀원은 idle 상태로 기다리고 있습니다. 그 팀원에게 SendMessage로 실행이 끝났으니 출력을 읽고 이어서 진행하라고 알리세요. "+
			"(AUTOPUS_REWAKE=off로 끕니다)", what)
	}
	return fmt.Sprintf("auto verify rewake: a background run started by teammate %s has ended, but its result never reached "+
		"the teammate, which sits idle waiting for it. Tell that teammate with SendMessage that the run finished and that it "+
		"should read the output and carry on. (AUTOPUS_REWAKE=off turns this off)", what)
}
