package uxfirst

import (
	"strings"
	"time"

	"github.com/insajin/autopus-adk/pkg/fieldmetrics"
	"github.com/insajin/autopus-adk/pkg/harnessfb"
)

// Event kinds, re-exported so callers do not import fieldmetrics for them.
const (
	KindPrototype = fieldmetrics.UXPrototype
	KindRevision  = fieldmetrics.UXRevision
	KindApproved  = fieldmetrics.UXApproved
	KindWaived    = fieldmetrics.UXWaived
	KindBlock     = fieldmetrics.UXBlock
)

func event(kind, subject, key string, now time.Time) fieldmetrics.Event {
	return fieldmetrics.Event{At: now, Kind: kind, Subject: subject, Key: kind + ":" + key}
}

// record appends metric events; counting never fails the work it counts.
func record(root string, events ...fieldmetrics.Event) {
	if git, err := harnessfb.GitDir(root); err == nil {
		_ = fieldmetrics.Record(git, events...)
	}
}

// RecordEvents appends metric events for a caller outside the package (the Stop
// gate's blocks and exemption comments).
func RecordEvents(root string, events ...fieldmetrics.Event) { record(root, events...) }

// Event builds a metric event keyed so the same observation counts once.
func Event(kind, subject, key string, now time.Time) fieldmetrics.Event {
	return event(kind, subject, key, now)
}

// roundRel is where a feedback round waits, in the git directory: machine
// state of one clone, never committed.
func roundRel(id string) string { return "autopus/ux-rounds/" + id }

// MarkNotesRead starts a feedback round: the agent read open notes against
// the prototype as it is now. The next prototype change is one revision.
func MarkNotesRead(root, id string) {
	git, err := harnessfb.GitDir(root)
	if err != nil {
		return
	}
	_ = harnessfb.WriteFile(git, roundRel(id), []byte(digest(ReadProto(root, id).Files)+"\n"))
}

// ObserveRevision closes a pending round when the prototype changed since
// its notes were read, counting one revision; it reports whether it did.
func ObserveRevision(root, id string, now time.Time) bool {
	git, err := harnessfb.GitDir(root)
	if err != nil {
		return false
	}
	data, err := harnessfb.ReadFile(git, roundRel(id))
	if err != nil {
		return false
	}
	was := strings.TrimSpace(string(data))
	cur := digest(ReadProto(root, id).Files)
	if cur == was {
		return false
	}
	_ = harnessfb.RemoveFile(git, roundRel(id))
	record(root, event(KindRevision, id, id+":"+was+">"+cur, now))
	return true
}
