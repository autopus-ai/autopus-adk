package debt

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fpRepo is debtRepo (one duplicate, b.go and c.go) plus a parallel type
// pair: the same named record in two packages.
func fpRepo(t *testing.T) string {
	t.Helper()
	root := debtRepo(t)
	write(t, root, "queue/a.go", "package queue\n\ntype Candidate struct {\n\tID string\n\tState string\n\tCreated int\n\tDecided int\n\tLesson string\n}\n")
	write(t, root, "harness/b.go", "package harness\n\ntype Candidate struct {\n\tID string\n\tState string\n\tCreated int\n\tDecided int\n\tPattern string\n}\n")
	return root
}

func fpRow(it Item, reason string) string {
	return EscapeKey(DeclKey(it)) + "\tsomewhere.go:1\t\t" + reason + "\n"
}

func declItems(items []Item) []Item {
	var out []Item
	for _, it := range kindItems(items, KindDeclaration) {
		if it.File == FalsePositivesPath {
			out = append(out, it)
		}
	}
	return out
}

// The positive control is the scan before any row: one duplicate and two
// parallel items. Declaring them removes them, holds nothing stale, and a
// baseline rewrite drops them without --force.
func TestFalsePositives_DeclaredItemsLeaveReportAndBaseline(t *testing.T) {
	root := fpRepo(t)
	ctx := context.Background()
	items, err := Scan(ctx, root, 300)
	require.NoError(t, err)
	dups, pars := kindItems(items, KindDuplicate), kindItems(items, KindParallel)
	require.Len(t, dups, 1)
	require.Len(t, pars, 2, "each side of the pair is an item")
	_, _, err = WriteBaseline(root, items, false)
	require.NoError(t, err)

	write(t, root, FalsePositivesPath, FalsePositivesHeader+"\n# a comment\n\n"+
		fpRow(dups[0], "separate state machines")+fpRow(pars[0], "wire vs domain")+
		strings.ReplaceAll(fpRow(pars[1], "same pair, other side"), `\u0000`, `\x00`))
	after, err := Scan(ctx, root, 300)
	require.NoError(t, err)
	assert.Empty(t, kindItems(after, KindDuplicate))
	assert.Empty(t, kindItems(after, KindParallel))
	assert.Empty(t, declItems(after), "every row matched")
	assert.Len(t, after, len(items)-3, "only the three declared items left")

	_, removed, err := WriteBaseline(root, after, false)
	require.NoError(t, err, "dropping declared items needs no --force")
	assert.Equal(t, 3, removed)
	base, err := LoadBaseline(root)
	require.NoError(t, err)
	for _, b := range base.Items {
		assert.NotEqual(t, KindParallel, b.Kind)
		assert.NotEqual(t, KindDuplicate, b.Kind)
	}
}

// A declared type moved to another file keeps its row; deleting the code
// makes the row a stale bad-declaration item that blocks like new debt.
func TestFalsePositives_MoveKeepsRowDeleteReportsIt(t *testing.T) {
	root := fpRepo(t)
	ctx := context.Background()
	items, err := Scan(ctx, root, 300)
	require.NoError(t, err)
	pars := kindItems(items, KindParallel)
	require.Len(t, pars, 2)
	write(t, root, FalsePositivesPath, fpRow(pars[0], "wire vs domain")+fpRow(pars[1], "other side"))
	_, _, err = WriteBaseline(root, items, true)
	require.NoError(t, err)

	body, err := os.ReadFile(filepath.Join(root, "harness", "b.go"))
	require.NoError(t, err)
	require.NoError(t, os.Remove(filepath.Join(root, "harness", "b.go")))
	write(t, root, "harness/sub/moved.go", "package harness\n\n// moved down\n\n"+strings.TrimPrefix(string(body), "package harness\n"))
	moved, err := Scan(ctx, root, 300)
	require.NoError(t, err)
	assert.Empty(t, kindItems(moved, KindParallel), "the moved type is still declared")
	assert.Empty(t, declItems(moved))

	require.NoError(t, os.Remove(filepath.Join(root, "harness", "sub", "moved.go")))
	gone, err := Scan(ctx, root, 300)
	require.NoError(t, err)
	stale := declItems(gone)
	require.Len(t, stale, 2, "both rows outlived their items")
	assert.Equal(t, 1, stale[0].Line)
	assert.Contains(t, stale[0].Text, "matches no item")
	base, err := LoadBaseline(root)
	require.NoError(t, err)
	block, _ := Blocking(Unknown(gone, base, nil))
	assert.Len(t, block, 2, "a stale row blocks the check")
}

// A row without a reason, a malformed row and a kind that cannot be
// declared are each rejected and declare nothing; a second row for one
// item is stale.
func TestFalsePositives_BadRowsAreRejected(t *testing.T) {
	root := fpRepo(t)
	ctx := context.Background()
	items, err := Scan(ctx, root, 300)
	require.NoError(t, err)
	dup := kindItems(items, KindDuplicate)[0]
	_, _, err = WriteBaseline(root, items, false)
	require.NoError(t, err)
	write(t, root, FalsePositivesPath, fpRow(dup, "  ")+"only\ttwo\n"+
		"marker\\u0000abc\ta\tb\tnot declarable\n")
	got, err := Scan(ctx, root, 300)
	require.NoError(t, err)
	assert.Len(t, kindItems(got, KindDuplicate), 1, "a row without a reason declares nothing")
	bad := declItems(got)
	require.Len(t, bad, 3)
	assert.Contains(t, bad[0].Text, "needs a reason")
	assert.Contains(t, bad[1].Text, "needs 4 tab-separated columns")
	assert.Contains(t, bad[2].Text, "is not a duplicate, parallel, orphan or churned-pin item key")
	_, _, err = WriteBaseline(root, got, false)
	assert.ErrorIs(t, err, ErrNewDebt, "a baseline is not written over a rejected row")

	write(t, root, FalsePositivesPath, fpRow(dup, "one")+fpRow(dup, "two"))
	got, err = Scan(ctx, root, 300)
	require.NoError(t, err)
	assert.Empty(t, kindItems(got, KindDuplicate), "the first row applies")
	bad = declItems(got)
	require.Len(t, bad, 1, "a row stands for one item: the second has none left")
	assert.Equal(t, 2, bad[0].Line)
	assert.Contains(t, bad[0].Text, "matches no item")
}

// An orphan row matches by sort and name, with or without the file in the
// key, so a moved function keeps it; a stale orphan row is reported by
// Orphans, never by Scan (which does not measure orphans).
func TestFalsePositives_OrphanRowsSurviveAMove(t *testing.T) {
	root := t.TempDir()
	out, err := exec.Command("git", "init", "-q", root).CombinedOutput()
	require.NoError(t, err, string(out))
	write(t, root, "src/seed.go", "package src\n\nfunc SeedForOtherTests() {}\n\nfunc ReallyDead() {}\n")
	ctx := context.Background()
	items, _, err := Orphans(ctx, root, nil)
	require.NoError(t, err)
	require.Len(t, items, 2, "positive control: both are uncalled")
	var seed Item
	for _, it := range items {
		if strings.Contains(it.Text, "SeedForOtherTests") {
			seed = it
		}
	}
	assert.Equal(t, "orphan\x00uncalled-code\x00SeedForOtherTests", DeclKey(seed))
	full := EscapeKey(seed.Key) + "\tsrc/seed.go:3\t\ttest seed used across packages\n"
	write(t, root, FalsePositivesPath, full+"orphan\\u0000uncalled-code\\u0000NoSuchFunc\t\t\tgone\n")

	require.NoError(t, os.Remove(filepath.Join(root, "src", "seed.go")))
	write(t, root, "other/place.go", "package other\n\n\nfunc SeedForOtherTests() {}\n\nfunc ReallyDead() {}\n")
	items, _, err = Orphans(ctx, root, nil)
	require.NoError(t, err)
	var texts []string
	for _, it := range items {
		texts = append(texts, string(it.Kind)+" "+strings.SplitN(it.Text, ":", 2)[0])
	}
	assert.ElementsMatch(t, []string{"orphan uncalled-code ReallyDead",
		"bad-declaration false positive orphan\\u0000uncalled-code\\u0000NoSuchFunc matches no item; remove the row"}, texts)

	scanned, err := Scan(ctx, root, 300)
	require.NoError(t, err)
	assert.Empty(t, declItems(scanned), "Scan does not judge orphan rows")
}
