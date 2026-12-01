package fieldmetrics

import (
	"encoding/json"
	"slices"
	"sort"
	"time"

	"github.com/insajin/autopus-adk/pkg/debt"
	"github.com/insajin/autopus-adk/pkg/harnessfb"
)

// The capability-debt suggestions are the roles `auto debt concepts
// --draft` proposes (draft: true, in the registry or its draft file). A
// person approves one by confirming it (an owner, no draft mark) and
// rejects one by deleting it. Seeing either needs the drafts of the last
// look, kept beside the log.
var draftsRel = gitPath("concept-drafts.json")

// ObserveConcepts compares root's registry with the drafts seen last time,
// records the drafts since confirmed or deleted, and returns how many
// drafts wait now. A registry that does not parse is left for the next
// look: nothing is decided from it.
func ObserveConcepts(root, gitDir string, now time.Time) (pending int, err error) {
	drafts, confirmed, err := conceptStates(root)
	if err != nil {
		return 0, err
	}
	var before []string
	if data, err := harnessfb.ReadFile(gitDir, draftsRel); err == nil {
		_ = json.Unmarshal(data, &before)
	}
	var events []Event
	for _, role := range before {
		switch {
		case slices.Contains(confirmed, role):
			events = append(events, Event{At: now, Kind: DebtApproved, Subject: role})
		case !slices.Contains(drafts, role):
			events = append(events, Event{At: now, Kind: DebtRejected, Subject: role})
		}
	}
	if err := Record(gitDir, events...); err != nil {
		return len(drafts), err
	}
	data, err := json.Marshal(drafts)
	if err != nil {
		return len(drafts), err
	}
	return len(drafts), harnessfb.WriteFile(gitDir, draftsRel, data)
}

// conceptStates are the draft roles of the registry and its draft file,
// and the registry's confirmed roles.
func conceptStates(root string) (drafts, confirmed []string, err error) {
	reg, err := debt.LoadConcepts(root)
	if err != nil {
		return nil, nil, err
	}
	for _, r := range reg.Roles {
		if r.Draft {
			drafts = append(drafts, r.Name)
		} else if r.Owner != "" {
			confirmed = append(confirmed, r.Name)
		}
	}
	if data, rerr := harnessfb.ReadFile(root, debt.DraftPath); rerr == nil {
		draft, perr := debt.ParseConcepts(data)
		if perr != nil {
			return nil, nil, perr
		}
		for _, r := range draft.Roles {
			if r.Draft && !slices.Contains(drafts, r.Name) && !slices.Contains(confirmed, r.Name) {
				drafts = append(drafts, r.Name)
			}
		}
	}
	sort.Strings(drafts)
	return drafts, confirmed, nil
}
