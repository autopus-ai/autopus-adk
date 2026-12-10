package debt

import (
	"context"
	"os/exec"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const sameCandidate = "type Candidate struct {\n\tID string\n\tState string\n\tCreated int\n\tDecided int\n\tLesson string\n}\n"

// Both sides of a pair of the same shape share one key: a row each declares
// them, and a third copy added later is still new (one row, one item).
func TestFalsePositives_RowExcusesOneItemNotLaterCopies(t *testing.T) {
	root := debtRepo(t)
	ctx := context.Background()
	write(t, root, "queue/a.go", "package queue\n\n"+sameCandidate)
	write(t, root, "harness/b.go", "package harness\n\n"+sameCandidate)
	items, err := Scan(ctx, root, 300)
	require.NoError(t, err)
	pars := kindItems(items, KindParallel)
	require.Len(t, pars, 2)
	require.Equal(t, DeclKey(pars[0]), DeclKey(pars[1]), "the premise: one key for both sides")
	write(t, root, FalsePositivesPath, fpRow(pars[0], "wire vs domain")+fpRow(pars[1], "other side"))
	items, err = Scan(ctx, root, 300)
	require.NoError(t, err)
	require.Empty(t, kindItems(items, KindParallel))
	require.Empty(t, declItems(items))
	_, _, err = WriteBaseline(root, items, false)
	require.NoError(t, err)

	write(t, root, "other/c.go", "package other\n\n"+sameCandidate)
	items, err = Scan(ctx, root, 300)
	require.NoError(t, err)
	assert.Len(t, kindItems(items, KindParallel), 1, "the copy no row stands for")
	base, err := LoadBaseline(root)
	require.NoError(t, err)
	block, _ := Blocking(Unknown(items, base, nil))
	require.Len(t, block, 1)
	assert.Equal(t, KindParallel, block[0].Kind)
}

// Items moved from the baseline into rows (the migration path) leave the
// baseline as read: their old places cannot excuse an edited new copy.
func TestFalsePositives_DeclaredBaselineItemsExcuseNothing(t *testing.T) {
	root := debtRepo(t)
	ctx := context.Background()
	write(t, root, "roles/roles.go", "package roles\n\nvar Roles = []string{\"planner\", \"executor\", \"reviewer\", \"tester\"}\n")
	write(t, root, "team/team.go", "package team\n\nvar Team = []string{\"planner\", \"executor\", \"reviewer\", \"auditor\"}\n")
	items, err := Scan(ctx, root, 300)
	require.NoError(t, err)
	pars := kindItems(items, KindParallel)
	require.Len(t, pars, 2)
	_, _, err = WriteBaseline(root, items, true)
	require.NoError(t, err)
	write(t, root, FalsePositivesPath, fpRow(pars[0], "unrelated")+fpRow(pars[1], "unrelated"))

	write(t, root, "roles/extra.go", "package roles\n\nvar Extra = []string{\"planner\", \"executor\", \"reviewer\", \"judge\"}\n")
	items, err = Scan(ctx, root, 300)
	require.NoError(t, err)
	base, err := LoadBaseline(root)
	require.NoError(t, err)
	block, _ := Blocking(Unknown(items, base, nil))
	var files []string
	for _, it := range block {
		files = append(files, it.File)
	}
	assert.Contains(t, files, "roles/extra.go")
	raw, err := readBaseline(root)
	require.NoError(t, err)
	assert.Len(t, raw.Items, len(base.Items)+2, "the file still holds both until rewritten")
}

// A byte-order mark and a header pasted below a comment are read, not
// rejected; a malformed orphan row is reported with the orphans, not by
// the scan that blocks.
func TestFalsePositives_BOMHeaderAndOrphanRowErrors(t *testing.T) {
	root := t.TempDir()
	out, err := exec.Command("git", "init", "-q", root).CombinedOutput()
	require.NoError(t, err, string(out))
	write(t, root, "src/seed.go", "package src\n\nfunc SeedForOtherTests() {}\n")
	ctx := context.Background()
	items, _, err := Orphans(ctx, root, nil)
	require.NoError(t, err)
	require.Len(t, items, 1)
	write(t, root, FalsePositivesPath, "\xef\xbb\xbf# declared by the debt review\n"+FalsePositivesHeader+"\n"+
		EscapeKey(items[0].Key)+"\tsrc/seed.go:3\t\tseed\n"+"orphan\\u0000uncalled-code\\u0000Other\t\t\t\n")
	items, _, err = Orphans(ctx, root, nil)
	require.NoError(t, err)
	require.Len(t, items, 1, "the seed is declared; the reason-less row is reported")
	assert.Equal(t, KindDeclaration, items[0].Kind)
	assert.Equal(t, 4, items[0].Line)
	assert.True(t, strings.Contains(items[0].Text, "needs a reason"), items[0].Text)
	scanned, err := Scan(ctx, root, 300)
	require.NoError(t, err)
	assert.Empty(t, declItems(scanned), "the scan does not report orphan rows")
}

// A route row written with the registered path still matches once the item
// reports the mounted path; a row that only shares a tail inside a segment
// does not.
func TestFalsePositives_RouteRowMatchesMountedPath(t *testing.T) {
	row := routeDeclPrefix + "/:workspaceId/security/incidents"
	assert.True(t, mountedRoute(routeDeclPrefix+"/api/v1/workspaces/:workspaceId/security/incidents", row))
	assert.False(t, mountedRoute(routeDeclPrefix+"/api/xsecurity/incidents", routeDeclPrefix+"/security/incidents"),
		"a tail inside a segment is another route")
	assert.False(t, mountedRoute(routeDeclPrefix+"/api/health", routeDeclPrefix+"/"), "a bare / row matches nothing by suffix")
	fp := falsePositives{rows: []falsePositive{{key: row, orphan: true, line: 1}}}
	mounted := Item{Kind: KindOrphan, Key: "orphan\x00uncalled-route\x00api/ws.go\x00/api/v1/workspaces/:workspaceId/security/incidents", File: "api/ws.go"}
	other := Item{Kind: KindOrphan, Key: "orphan\x00uncalled-route\x00api/ws.go\x00/api/v1/other", File: "api/ws.go"}
	kept := fp.apply([]Item{mounted, other}, true)
	require.Len(t, kept, 1)
	assert.Equal(t, other.Key, kept[0].Key)
}
