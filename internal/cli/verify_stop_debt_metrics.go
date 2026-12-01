package cli

import (
	"strings"
	"time"

	"github.com/insajin/autopus-adk/pkg/debt"
	"github.com/insajin/autopus-adk/pkg/fieldmetrics"
	"github.com/insajin/autopus-adk/pkg/harnessfb"
)

// declarable are the debt kinds a declaration lifts: a new role
// implementation, a new table, a declaration that does not hold.
func declarable(k debt.Kind) bool {
	return k == debt.KindCapability || k == debt.KindTable || k == debt.KindDeclaration
}

// countDebtBlocks counts the capability-debt blocks of this stop and the
// earlier ones a declaration lifted. An item blocked in this session counts
// once; when it is gone at a later stop and its file now carries an
// `autopus:capability` declaration, the block was lifted by declaring it, a
// false positive by the definition the user chose. Counting never changes
// the gate's verdict.
func countDebtBlocks(root, session string, mine []debt.Item) {
	git, err := harnessfb.GitDir(root)
	if err != nil {
		return
	}
	now := map[string]string{}
	for _, it := range mine {
		if declarable(it.Kind) {
			now[debtID(it)] = it.File
		}
	}
	open := map[string]string{}
	for _, line := range strings.Split(readStopState(session, "debt-open"), "\n") {
		if id, file, ok := strings.Cut(line, "\t"); ok {
			open[id] = file
		}
	}
	var events []fieldmetrics.Event
	at := time.Now()
	for id, file := range open {
		if _, still := now[id]; still {
			continue
		}
		delete(open, id)
		if debt.HasDeclaration(root, file) {
			events = append(events, fieldmetrics.Event{At: at, Kind: fieldmetrics.DebtBlockLifted, Subject: id})
		}
	}
	for id, file := range now {
		if _, seen := open[id]; !seen {
			open[id] = file
			events = append(events, fieldmetrics.Event{At: at, Kind: fieldmetrics.DebtBlock, Subject: id})
		}
	}
	lines := make([]string, 0, len(open))
	for id, file := range open {
		lines = append(lines, id+"\t"+file)
	}
	writeStopState(session, "debt-open", strings.Join(lines, "\n"))
	_ = fieldmetrics.Record(git, events...)
}
