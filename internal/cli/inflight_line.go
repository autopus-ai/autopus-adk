package cli

import (
	"fmt"
	"os"
	"strings"
	"time"
)

// inflightShown is how many items the turn-end line names before "+N more".
const inflightShown = 3

// recordInflightUnlessOff records the session's background work unless
// AUTOPUS_INFLIGHT=off.
func recordInflightUnlessOff(in stopHookInput, now time.Time) *inflightRecord {
	if inflightOff() {
		return nil
	}
	return recordInflight(in, now)
}

// withInflight appends, when the stop is not blocked and something is still
// in flight, one line naming it to the hook's systemMessage, so the user
// sees it without asking. rec is this stop's record, nil when none was
// written.
func withInflight(in stopHookInput, rec *inflightRecord, out stopHookOutput, now time.Time) stopHookOutput {
	if inflightOff() || in.TurnID != "" {
		return out
	}
	if out.Decision == "block" || len(in.BackgroundTasks) == 0 && len(in.SessionCrons) == 0 {
		return out
	}
	if rec == nil {
		built := buildInflightRecord(in, nil, now)
		rec = &built
	}
	dir := in.Cwd
	if dir == "" {
		dir, _ = os.Getwd()
	}
	// Claude Code lists an idle teammate as running, so the line is built
	// from what is still working; stalled tasks get their own count.
	ko := inflightKorean(dir)
	live, stalled := splitInflight(*rec, inflightStates(*rec, in.TranscriptPath, in.SessionID, now))
	line := inflightLine(live, ko, now)
	if len(stalled) > 0 {
		note := fmt.Sprintf("⚠ %d stalled: %s", len(stalled), inflightItem(stalled[0], now, ko, 40))
		if ko {
			note = fmt.Sprintf("⚠ 멈춤 %d개: %s", len(stalled), inflightItem(stalled[0], now, ko, 40))
		}
		line = strings.TrimPrefix(line+"\n"+note, "\n")
	}
	if line == "" {
		return out
	}
	if out.SystemMessage == "" {
		out.SystemMessage = line
	} else {
		out.SystemMessage += "\n" + line
	}
	return out
}

// inflightKorean reports language.ai_responses set to Korean in the
// nearest autopus.yaml; anything else, or no config, is English.
func inflightKorean(dir string) bool {
	if dir == "" {
		return false
	}
	cfg := nearestConfig(dir)
	return cfg != nil && strings.HasPrefix(strings.ToLower(strings.TrimSpace(cfg.Language.AIResponses)), "ko")
}

// inflightElapsed is the time since first, "" under a minute.
func inflightElapsed(first, now time.Time, ko bool) string {
	d := now.Sub(first)
	switch {
	case first.IsZero() || d < time.Minute:
		return ""
	case d < time.Hour:
		if ko {
			return fmt.Sprintf("%d분", int(d.Minutes()))
		}
		return fmt.Sprintf("%dm", int(d.Minutes()))
	case ko:
		return fmt.Sprintf("%d시간", int(d.Hours()))
	default:
		return fmt.Sprintf("%dh", int(d.Hours()))
	}
}

// inflightItem is a task's label with its elapsed time.
func inflightItem(t inflightTask, now time.Time, ko bool, max int) string {
	label := cleanInflightLabel(firstNonEmpty(t.Label, t.Type), max)
	if e := inflightElapsed(t.FirstSeen, now, ko); e != "" {
		return label + " (" + e + ")"
	}
	return label
}

func inflightCronItem(n int, ko bool) string {
	if ko {
		return fmt.Sprintf("예약 깨우기 %d개", n)
	}
	if n == 1 {
		return "1 scheduled wakeup"
	}
	return fmt.Sprintf("%d scheduled wakeups", n)
}

// splitInflight keeps the crons and the tasks still in flight (working or
// unknown) in one record and returns the stalled tasks apart; done tasks are
// dropped.
func splitInflight(rec inflightRecord, states []inflightState) (inflightRecord, []inflightTask) {
	live := inflightRecord{RecordedAt: rec.RecordedAt, Crons: rec.Crons}
	var stalled []inflightTask
	for i, t := range rec.Tasks {
		switch states[i] {
		case stateRunning, stateUnknown:
			live.Tasks = append(live.Tasks, t)
		case stateStalled:
			stalled = append(stalled, t)
		}
	}
	return live, stalled
}

// inflightLine is the turn-end line: the count, then up to three items
// (the scheduled wakeups count as one item), then how many more.
func inflightLine(rec inflightRecord, ko bool, now time.Time) string {
	total := len(rec.Tasks) + len(rec.Crons)
	if total == 0 {
		return ""
	}
	var items []string
	shown := 0
	for _, t := range rec.Tasks {
		if len(items) == inflightShown {
			break
		}
		items = append(items, inflightItem(t, now, ko, 40))
		shown++
	}
	if len(rec.Crons) > 0 && len(items) < inflightShown {
		items = append(items, inflightCronItem(len(rec.Crons), ko))
		shown += len(rec.Crons)
	}
	rest := ""
	if more := total - shown; more > 0 {
		rest = fmt.Sprintf(" +%d more", more)
		if ko {
			rest = fmt.Sprintf(" 외 %d개", more)
		}
	}
	if ko {
		return fmt.Sprintf("⏳ 진행 중 %d개: %s%s", total, strings.Join(items, " · "), rest)
	}
	return fmt.Sprintf("⏳ %d in flight: %s%s", total, strings.Join(items, " · "), rest)
}

// inflightSpinner turns once per draw. Four frames, so the statusline's
// five-second refresh steps through every frame in order.
var inflightSpinner = []string{"◴", "◷", "◶", "◵"}

// inflightSegment is the statusline segment: the tasks still in flight, with
// a turning glyph when at least one is confirmed working, then the stalled
// ones. Tasks that are done (finished and picked up, or idle teammates) are
// left out. states holds one state per recorded task.
func inflightSegment(rec inflightRecord, states []inflightState, ko bool, now time.Time) string {
	liveRec, stalled := splitInflight(rec, states)
	running := liveRec.Tasks
	confirmed := false
	for _, st := range states {
		confirmed = confirmed || st == stateRunning
	}
	live := len(running) + len(rec.Crons)
	var parts []string
	if live > 0 {
		glyph := "⏳"
		if confirmed {
			glyph = inflightSpinner[int(now.Unix()%int64(len(inflightSpinner)))]
		}
		head := fmt.Sprintf("%s %d in flight", glyph, live)
		if ko {
			head = fmt.Sprintf("%s %d 진행 중", glyph, live)
		}
		if len(running) > 0 {
			parts = append(parts, head+" · "+inflightItem(running[0], now, ko, 30))
		} else {
			parts = append(parts, head+" · "+inflightCronItem(len(rec.Crons), ko))
		}
	}
	if len(stalled) > 0 {
		head := fmt.Sprintf("⚠ %d stalled", len(stalled))
		if ko {
			head = fmt.Sprintf("⚠ %d 멈춤", len(stalled))
		}
		if live == 0 {
			head += " · " + inflightItem(stalled[0], now, ko, 30)
		}
		parts = append(parts, head)
	}
	return strings.Join(parts, " · ")
}
