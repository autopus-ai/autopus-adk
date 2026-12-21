package debt

import (
	"fmt"
	"sort"
	"strings"
)

// Largest orders items for cleanup: most lines involved first.
func Largest(items []Item, top int) []Item {
	sorted := append([]Item(nil), items...)
	sort.SliceStable(sorted, func(a, b int) bool { return sorted[a].Lines > sorted[b].Lines })
	if top > 0 && len(sorted) > top {
		sorted = sorted[:top]
	}
	return sorted
}

// CleanupBrief is the instruction for a cleanup session (a person, or a
// scheduled agent): the largest items first, what to do with each, and how
// to finish.
func CleanupBrief(items []Item, top int) string {
	var rest, caps, orphans []Item
	for _, it := range items {
		switch it.Kind {
		case KindTable, KindCircular, KindContextRisk: // records and review hints have no automatic cleanup
		case KindCapability:
			caps = append(caps, it)
		case KindOrphan:
			orphans = append(orphans, it)
		default:
			rest = append(rest, it)
		}
	}
	if len(rest) == 0 && len(caps)+len(orphans) > 0 {
		return strings.TrimPrefix(capabilityBrief(caps)+orphanBrief(orphans), "\n")
	}
	return shapeBrief(rest, top) + capabilityBrief(caps) + orphanBrief(orphans)
}

func shapeBrief(items []Item, top int) string {
	if len(items) == 0 {
		return "No technical-debt items to clean up.\n"
	}
	if top <= 0 || top > len(items) {
		top = len(items)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Clean up technical debt, largest first (%d of %d items). Change behavior nowhere; tests must pass before and after.\n\n", top, len(items))
	for i, it := range Largest(items, top) {
		fmt.Fprintf(&b, "%d. %s\n   %s\n", i+1, it, action(it.Kind))
	}
	b.WriteString("\nWhen done: run the tests, then `auto debt baseline` (it records the smaller set and refuses new items), " +
		"and open one pull request with the cleanup and the updated " + BaselinePath + ". A person merges it.\n")
	return b.String()
}

func action(k Kind) string {
	switch k {
	case KindDuplicate, KindRule:
		return "Extract the repeated block into one shared function (or delete the copy no caller needs) and call it from every place."
	case KindNearLimit:
		return "Split the file along its responsibilities before the next change pushes it over the limit."
	case KindMirror:
		return "Generate both from one definition (a shared data file, an OpenAPI or protobuf schema) so the languages cannot drift."
	case KindParallel:
		return "Make one of the places the owner and have the others use it: one list, one type, one path for the concept."
	case KindCapability:
		return "Fold this implementation into the role's owner (move its callers to the owner, then delete it), or declare why it stays."
	case KindMarker:
		return "Do what the comment defers, or delete it if no longer true; if it must wait, open an issue and reference it in the comment."
	}
	return ""
}

// capabilityBrief lists, role by role, the implementations to fold into
// the owner, largest first.
func capabilityBrief(items []Item) string {
	if len(items) == 0 {
		return ""
	}
	byRole := map[string][]Item{}
	var roles []string
	for _, it := range items {
		role := it.Members[0]
		if byRole[role] == nil {
			roles = append(roles, role)
		}
		byRole[role] = append(byRole[role], it)
	}
	sort.Strings(roles)
	var b strings.Builder
	b.WriteString("\nSame role built more than once: fold each candidate into the owner (" + ConceptsPath +
		"; `auto debt concepts --draft` proposes one), largest first.\n")
	for _, role := range roles {
		list := Largest(byRole[role], 0)
		owner := "no confirmed owner"
		if _, o, ok := strings.Cut(list[0].Text, "; owner "); ok {
			owner = "owner " + o
		}
		fmt.Fprintf(&b, "- %s (%s): %d candidate(s)\n", role, owner, len(list))
		for _, it := range list {
			fmt.Fprintf(&b, "  - %s:%d %s (%d lines)\n", it.File, it.Line, it.Members[1], it.Lines)
		}
	}
	return b.String()
}

// orphanBrief counts the half-wired implementations by sort.
func orphanBrief(items []Item) string {
	if len(items) == 0 {
		return ""
	}
	n := map[string]int{}
	for _, it := range items {
		n[OrphanSort(it)]++
	}
	return fmt.Sprintf("\nHalf-wired (report only; `auto debt orphans` lists them): %d uncalled functions or types, "+
		"%d routes no client requests, %d tables nothing reads or writes. Wire each up or delete it.\n",
		n[OrphanCode], n[OrphanRoute], n[OrphanTable])
}
