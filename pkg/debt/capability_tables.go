package debt

import (
	"regexp"
	"sort"
	"strings"
)

var (
	// decisionCol is a column or field that records who decided a request
	// or when: what makes a table of states a queue awaiting a decision.
	decisionCol = regexp.MustCompile(`^(approved|rejected|decided|reviewed|resolved|denied|declined|responded)_?(by|at)$|^(approver|reviewer|decider)|^decision(_?(by|at|reason))?$`)
	stateCol    = regexp.MustCompile(`^(status|state|decision)$|_(status|state)$`)
	// scheduleExpr is a column saying how a stored job repeats, and
	// intervalCol one saying how often; nextRunCol and lastRunCol say when
	// it runs. Timing makes a job schedule only together with how often it
	// repeats, what to run (jobRefCol) or a worker's claim on the due row:
	// an entity that is merely checked again later (a goal with a next
	// check) is not a scheduler.
	scheduleExpr = regexp.MustCompile(`cron|rrule|^recurrence|^schedule(_(expr|expression|spec|rule))?$`)
	intervalCol  = regexp.MustCompile(`^(every|interval|period|frequency)(_\w+)?$`)
	nextRunCol   = regexp.MustCompile(`^next_(run|execution|fire|trigger|due)`)
	lastRunCol   = regexp.MustCompile(`^last_(run|fired|triggered|executed)_at$`)
	jobRefCol    = regexp.MustCompile(`^(job|task|action|handler|command|workload|workflow)(_(id|name|type|kind|key))?$|_(job|task|workflow|handler)_(id|name|type|key)$|^(lease|claimed|locked)_(until|by|at)$`)
)

// recordWords end the name of a table that records what happened: a
// history or log of decisions, or the evidence one was made (a proof,
// receipt or attestation that an approval took place). Such a table holds
// no request waiting for a decision.
var recordWords = map[string]bool{"history": true, "log": true, "audit": true, "event": true, "telemetry": true,
	"proof": true, "receipt": true, "attestation": true}

// definitionWords name a table of definitions (a template, a preset):
// it describes a schedule, it does not run one.
var definitionWords = map[string]bool{"template": true, "preset": true, "catalog": true, "example": true}

// containerWords and variantWords are name tokens that say how rows are
// kept, not what they are: a skill registry holds skills; a default or
// archive table is a copy of its base.
var (
	containerWords = map[string]bool{"registry": true, "definition": true, "catalog": true, "store": true, "list": true, "master": true}
	variantWords   = map[string]bool{"default": true, "archive": true, "old": true, "backup": true, "legacy": true}
	genericCols    = map[string]bool{"id": true, "created_at": true, "updated_at": true, "deleted_at": true, "workspace_id": true,
		"tenant_id": true, "org_id": true, "organization_id": true, "account_id": true}
)

func singular(t string) string {
	switch {
	case strings.HasSuffix(t, "ies") && len(t) > 4:
		return t[:len(t)-3] + "y"
	case strings.HasSuffix(t, "ses") || strings.HasSuffix(t, "xes"):
		return t[:len(t)-2]
	case strings.HasSuffix(t, "s") && !strings.HasSuffix(t, "ss") && len(t) > 3:
		return t[:len(t)-1]
	}
	return t
}

func hasDigit(s string) bool { return strings.ContainsAny(s, "0123456789") }

// partitionTok is a name token of a time or range partition (y2026m01,
// p07, 2026); a version (v2) is not one: it is a second implementation.
var partitionTok = regexp.MustCompile(`^(?:[ymdpqwh]?\d+)+$`)

// nameTokens are a table's name words, singular, without partition
// suffixes, variants and container words.
func nameTokens(name string) []string {
	var out []string
	for _, t := range strings.Split(name, "_") {
		t = singular(t)
		if t == "" || hasDigit(t) || variantWords[t] || containerWords[t] {
			continue
		}
		out = append(out, t)
	}
	return out
}

// partitionOf reports a table that is a partition or variant of another
// live table (events_2026m01 of events, jobs_default of jobs).
func partitionOf(name string, live map[string]liveTable) bool {
	var base []string
	cut := false
	for _, t := range strings.Split(name, "_") {
		if partitionTok.MatchString(t) || variantWords[t] {
			cut = true
			continue
		}
		base = append(base, t)
	}
	if !cut {
		return false
	}
	_, ok := live[strings.Join(base, "_")]
	return ok
}

// tableHits are the role evidence in the live tables: queues awaiting a
// decision, stored schedules, and tables of the same purpose.
func tableHits(live map[string]liveTable, approvalEnums map[string]bool) []capHit {
	names := make([]string, 0, len(live))
	for n := range live {
		if !partitionOf(n, live) {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	var out []capHit
	for _, n := range names {
		t := live[n]
		hit := func(role, what string) {
			out = append(out, capHit{Role: role, Line: t.Line, End: t.End, Unit: "table:" + t.Origin, What: "table " + n + what})
		}
		if approvalTable(t, approvalEnums) {
			hit(RoleApproval, " (states pending/decided, a decision column)")
		}
		if scheduleTable(t) {
			hit(RoleScheduler, " (a stored schedule)")
		}
	}
	return append(out, similarTables(names, live)...)
}

func approvalTable(t liveTable, enums map[string]bool) bool {
	var state, decided bool
	for _, c := range t.Columns {
		state = state || stateCol.MatchString(c)
		decided = decided || decisionCol.MatchString(c)
	}
	if !state || !decided {
		return false
	}
	// A history, log or proof table records decisions; it holds no request
	// waiting for one.
	if toks := nameTokens(t.Name); len(toks) > 0 && recordWords[toks[len(toks)-1]] {
		return false
	}
	if t.States {
		return true
	}
	for _, ty := range t.Types {
		if enums[ty] {
			return true
		}
	}
	for _, tok := range nameTokens(t.Name) {
		if tok == "approval" {
			return true
		}
	}
	return false
}

func scheduleTable(t liveTable) bool {
	for _, tok := range nameTokens(t.Name) {
		if definitionWords[tok] {
			return false
		}
	}
	named := false
	for _, tok := range strings.Split(t.Name, "_") {
		named = named || strings.HasPrefix(tok, "schedule")
	}
	var timed, job bool
	for _, c := range t.Columns {
		if scheduleExpr.MatchString(c) {
			return true
		}
		timed = timed || nextRunCol.MatchString(c) || named && lastRunCol.MatchString(c)
		job = job || jobRefCol.MatchString(c) || intervalCol.MatchString(c)
	}
	return timed && job
}

// minSharedCols is how many non-generic columns two tables of the same
// purpose share at least.
const minSharedCols = 3

// similarTables groups tables of one purpose: one's name words end with
// all of the other's (notes, team_notes; a tag_registry and a
// shared_tag_catalog), the longer is not the shorter's child (no
// <name>_id column), and they share minSharedCols columns. The role is
// named after the shorter table's words.
func similarTables(names []string, live map[string]liveTable) []capHit {
	parent := map[string]string{}
	var find func(string) string
	find = func(x string) string {
		if p, ok := parent[x]; ok && p != x {
			parent[x] = find(p)
			return parent[x]
		}
		return x
	}
	label := map[string]string{}
	for _, a := range names {
		ta := nameTokens(a)
		if len(ta) == 0 || (len(ta) == 1 && len(ta[0]) < 4) {
			continue
		}
		for _, b := range names {
			tb := nameTokens(b)
			if a == b || len(ta) >= len(tb) || strings.Join(tb[len(tb)-len(ta):], "_") != strings.Join(ta, "_") {
				continue
			}
			if contains(live[b].Columns, strings.Join(ta, "_")+"_id") || contains(live[b].Columns, ta[len(ta)-1]+"_id") {
				continue
			}
			if sharedCols(live[a].Columns, live[b].Columns) < minSharedCols {
				continue
			}
			ra, rb := find(a), find(b)
			if _, ok := parent[ra]; !ok {
				parent[ra] = ra
			}
			if ra != rb {
				parent[rb] = ra
				if l, ok := label[rb]; ok {
					if _, had := label[ra]; !had {
						label[ra] = l
					}
				}
			}
			if _, ok := label[ra]; !ok {
				label[ra] = strings.Join(ta, "_")
			}
		}
	}
	var out []capHit
	for _, n := range names {
		if _, ok := parent[n]; !ok {
			continue
		}
		t := live[n]
		out = append(out, capHit{Role: RoleSimilarTable + "/" + label[find(n)], Line: t.Line, End: t.End, Unit: "table:" + t.Origin,
			What: "table " + n})
	}
	return out
}

func contains(sorted []string, s string) bool {
	i := sort.SearchStrings(sorted, s)
	return i < len(sorted) && sorted[i] == s
}

func sharedCols(a, b []string) int {
	n := 0
	for _, c := range a {
		if !genericCols[c] && contains(b, c) {
			n++
		}
	}
	return n
}

// relabel gives each group of tables of one purpose the name of the
// confirmed registry role whose owner is one of its tables: the name a
// group is shown with otherwise comes from its members, and a member
// added later must not rename a role a person confirmed.
func relabel(byRole map[string][]*impl, reg Concepts) {
groups:
	for role, ims := range byRole {
		if baseRole(role) != RoleSimilarTable {
			continue
		}
		for _, r := range reg.Roles {
			if r.Draft || r.Name == role || baseRole(r.Name) != RoleSimilarTable {
				continue
			}
			for _, im := range ims {
				if owns(r.Owner, im.unit, append(im.files(), im.aliases...)) {
					for _, x := range ims {
						x.role = r.Name
					}
					byRole[r.Name] = append(byRole[r.Name], ims...)
					delete(byRole, role)
					continue groups
				}
			}
		}
	}
}
