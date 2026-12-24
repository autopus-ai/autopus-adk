package fieldmetrics

import "time"

// UX-first events (`auto ux` and its Stop gate). Each carries a Key, and an
// observation recorded again under the same key counts once.
const (
	UXResearched = "ux-researched" // every screen of a record reached its product references
	UXWaived     = "ux-waived"     // `auto ux waive` or an autopus:ux-exempt comment
	UXBlock      = "ux-block"      // the Stop gate found a screen without references
)

// UXSummary counts the UX-first events.
type UXSummary struct {
	Researched int `json:"researched"`
	Waivers    int `json:"waivers"`
	Blocks     int `json:"blocks"`
}

// SummarizeUX counts UX events at or after since, once per key.
func SummarizeUX(events []Event, since time.Time) UXSummary {
	var s UXSummary
	seen := map[string]bool{}
	for _, e := range events {
		if !since.IsZero() && e.At.Before(since) {
			continue
		}
		key := e.Kind + "\x00" + e.Key
		if e.Key != "" && seen[key] {
			continue
		}
		seen[key] = true
		switch e.Kind {
		case UXResearched:
			s.Researched++
		case UXWaived:
			s.Waivers++
		case UXBlock:
			s.Blocks++
		}
	}
	return s
}
