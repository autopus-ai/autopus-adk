package fieldmetrics

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestSummarizeUX_CountsEachKindOncePerKey(t *testing.T) {
	at := time.Date(2026, 12, 6, 0, 0, 0, 0, time.UTC)
	events := []Event{
		{At: at, Kind: UXPrototype, Key: "p:checkout"},
		{At: at, Kind: UXPrototype, Key: "p:checkout"}, // served again
		{At: at, Kind: UXRevision, Key: "r:1"},
		{At: at, Kind: UXRevision, Key: "r:2"},
		{At: at, Kind: UXApproved, Key: "a:1"},
		{At: at, Kind: UXWaived, Key: "w:1"},
		{At: at, Kind: UXBlock, Key: "b:s1:app/x/page.tsx"},
		{At: at, Kind: UXBlock, Key: "b:s1:app/x/page.tsx"}, // the same block seen at the next stop
		{At: at.Add(-48 * time.Hour), Kind: UXBlock, Key: "b:old"},
		{At: at, Kind: DebtBlock, Subject: "unrelated"},
	}
	got := SummarizeUX(events, at.Add(-time.Hour))
	assert.Equal(t, UXSummary{Prototypes: 1, Revisions: 2, Approvals: 1, Waivers: 1, Blocks: 1}, got)
	assert.Equal(t, 2, SummarizeUX(events, time.Time{}).Blocks, "without since, the older block counts too")
	assert.Equal(t, got, Summarize(events, at.Add(-time.Hour), 0, 0).UX)
}
