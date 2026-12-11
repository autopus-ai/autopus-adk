package cli

import (
	"regexp"
	"time"
)

// The in-flight record is a snapshot of the last stop, so on its own it keeps
// showing work that has since finished, died, or ended a turn waiting on a
// notification that never came. Each statusline draw therefore looks at what
// Claude Code leaves on disk for each recorded task: a background task's
// output file gets "[exited with code N]" or "[killed]" appended when it
// ends, a subagent's output file links to its transcript, a teammate writes
// its own transcript, and a delivered task notification shows up in the
// transcript of whoever waits on it as a user message or a queued_command
// attachment naming its <task-id>. These files are not a documented
// interface; when one cannot be found or read the task keeps its old, static
// in-flight display.

type inflightState int

const (
	stateUnknown inflightState = iota // nothing found: shown as in flight, without animation
	stateRunning                      // confirmed working, or its result is on its way
	stateStalled                      // ended, and its result was never delivered
	stateDone                         // ended and delivered, or a teammate idle with nothing pending
)

const (
	// inflightNoticeGrace is how long an ended task's notification may be
	// on its way before the task counts as stalled.
	inflightNoticeGrace = 2 * time.Minute
	// inflightModelQuiet is how long a transcript may end in a tool result,
	// with no model reply, before the agent counts as stalled.
	inflightModelQuiet = 10 * time.Minute
	// inflightProbeMax bounds the tasks checked per draw.
	inflightProbeMax = 48
)

var (
	inflightEnded  = regexp.MustCompile(`\n\[(?:exited with code -?[0-9]+|killed)\]\n?$`)
	inflightTaskID = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)
	// inflightLaunched reads the task a tool result announces at its start:
	// a background Bash call, a Monitor, or a Bash call moved to the
	// background at its timeout. A result that only quotes such a line (a
	// file read, a grep) does not start with it.
	inflightLaunched = regexp.MustCompile(`^(?:Command running in background with ID: |Monitor started \(task |` +
		`Command did not complete within [^.(]{1,40} and was moved to the background \(ID: )([A-Za-z0-9_-]{1,64})`)
)

func (p *inflightProbe) state(t inflightTask) inflightState {
	if !inflightTaskID.MatchString(t.ID) {
		return stateUnknown
	}
	switch t.Type {
	case "shell", "monitor":
		ended, at, ok := p.taskEnded(t.ID)
		if !ok {
			return stateUnknown
		}
		if !ended {
			return stateRunning
		}
		return p.delivered(p.waiterFor(t.ID, at), t.ID, at)
	case "subagent":
		return p.subagentState(t.ID)
	case "teammate":
		return p.teammateState(t.Label)
	}
	return stateUnknown
}

// delivered judges a task that ended at the given time against the
// transcript of the agent waiting on it (the one that started it): done once
// its notification reached that agent or that agent stopped it itself; still on its way while the agent is inside a tool call or
// waiting for the model, or for a short grace; stalled after that.
//
// Without the waiter's transcript only time is left: a delivered notification
// starts a turn whose Stop rewrites the record, so a task still recorded past
// the grace was most likely never delivered.
func (p *inflightProbe) delivered(waiter *transcriptView, id string, at time.Time) inflightState {
	if waiter != nil && (waiter.deliveredTo(id) || waiter.stopped[id]) || p.deliveredAnywhereSince(id, at) {
		return stateDone
	}
	if waiter != nil && waiter.busy(p.now) || p.now.Sub(at) < inflightNoticeGrace {
		return stateRunning
	}
	return stateStalled
}

func (p *inflightProbe) subagentState(id string) inflightState {
	path := p.taskOutput(id)
	if path == "" {
		return stateUnknown
	}
	view := loadTranscriptView(path, inflightTailBytes)
	if view == nil {
		return stateUnknown
	}
	if view.finished || readMetaFinished(path) {
		return p.delivered(p.waiterFor(id, view.modTime), id, view.modTime)
	}
	return view.liveState(p.now)
}

// teammateState judges a teammate by its own work: working while its turn
// runs; after its turn ended, working while a task it started still runs or
// a result is on its way to it, stalled when a task it started ended and the
// result never reached it, and idle (done) otherwise.
func (p *inflightProbe) teammateState(label string) inflightState {
	path, ok := p.teammateTranscript(label)
	if !ok {
		return stateUnknown
	}
	view := p.teammateView(path)
	if view == nil {
		return stateUnknown
	}
	if view.apiError || !view.turnEnded() {
		return view.liveState(p.now)
	}
	onTheWay, lost := false, false
	for _, id := range view.launched {
		if view.deliveredTo(id) || view.stopped[id] {
			continue
		}
		ended, at, found := p.taskEnded(id)
		switch {
		case !found:
		case !ended:
			return stateRunning
		case p.now.Sub(at) < inflightNoticeGrace:
			onTheWay = true
		default:
			lost = true
		}
	}
	switch {
	case onTheWay:
		return stateRunning
	case lost:
		return stateStalled
	}
	return stateDone
}

// deliveredAnywhereSince looks past the session tail already read, in the
// part of the session transcript written after the task ended, for its
// delivery or its removal from the queue to the teammate it was for.
func (p *inflightProbe) deliveredAnywhereSince(id string, at time.Time) bool {
	return p.transcript != "" && deliveredSince(p.transcript, id, at.Add(-5*time.Second))
}
