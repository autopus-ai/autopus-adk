package uxfirst

import (
	"time"

	"github.com/insajin/autopus-adk/pkg/fieldmetrics"
	"github.com/insajin/autopus-adk/pkg/harnessfb"
)

// Event kinds, re-exported so callers do not import fieldmetrics for them.
const (
	KindResearched = fieldmetrics.UXResearched
	KindWaived     = fieldmetrics.UXWaived
	KindBlock      = fieldmetrics.UXBlock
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
