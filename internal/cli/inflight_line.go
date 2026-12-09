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
	line := inflightLine(*rec, inflightKorean(dir), now)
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

// inflightSegment is the statusline segment: the count and the first item.
func inflightSegment(rec inflightRecord, ko bool, now time.Time) string {
	total := len(rec.Tasks) + len(rec.Crons)
	if total == 0 {
		return ""
	}
	head := fmt.Sprintf("⏳ %d in flight", total)
	if ko {
		head = fmt.Sprintf("⏳ %d 진행 중", total)
	}
	if len(rec.Tasks) > 0 {
		return head + " · " + inflightItem(rec.Tasks[0], now, ko, 30)
	}
	return head + " · " + inflightCronItem(len(rec.Crons), ko)
}
