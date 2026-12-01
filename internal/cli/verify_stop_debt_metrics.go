package cli

import (
	"slices"
	"strings"
	"time"

	"github.com/insajin/autopus-adk/pkg/debt"
	"github.com/insajin/autopus-adk/pkg/fieldmetrics"
	"github.com/insajin/autopus-adk/pkg/harnessfb"
)

// declarable are the debt kinds a declaration lifts: a new role
// implementation and a new table. A declaration that does not hold is the
// agent's own attempt at lifting one, not another block.
func declarable(k debt.Kind) bool { return k == debt.KindCapability || k == debt.KindTable }

// countDebtBlocks counts the capability-debt blocks of this stop and the
// earlier ones a declaration lifted. An item blocked in this session counts
// once; when it is gone at a later stop and the scan reports a valid
// declaration now accounting for the same item (declared holds the keys),
// the block was lifted by declaring it, a false positive by the definition
// the user chose. Gone otherwise (the code removed or changed) is not.
// Counting never changes the gate's verdict.
func countDebtBlocks(root, session string, mine []debt.Item, declared []string) {
	git, err := harnessfb.GitDir(root)
	if err != nil {
		return
	}
	now := map[string]string{}
	for _, it := range mine {
		if declarable(it.Kind) {
			now[debtID(it)] = it.Key
		}
	}
	open := map[string]string{}
	for _, line := range strings.Split(readStopState(session, "debt-open"), "\n") {
		if id, key, ok := strings.Cut(line, "\t"); ok {
			open[id] = key
		}
	}
	var events []fieldmetrics.Event
	at := time.Now()
	for id, key := range open {
		if _, still := now[id]; still {
			continue
		}
		delete(open, id)
		if slices.Contains(declared, key) {
			events = append(events, fieldmetrics.Event{At: at, Kind: fieldmetrics.DebtBlockLifted, Subject: id})
		}
	}
	for id, key := range now {
		if _, seen := open[id]; !seen {
			open[id] = key
			events = append(events, fieldmetrics.Event{At: at, Kind: fieldmetrics.DebtBlock, Subject: id})
		}
	}
	lines := make([]string, 0, len(open))
	for id, key := range open {
		lines = append(lines, id+"\t"+key)
	}
	writeStopState(session, "debt-open", strings.Join(lines, "\n"))
	_ = fieldmetrics.Record(git, events...)
}
