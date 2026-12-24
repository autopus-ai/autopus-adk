package uxfirst

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/insajin/autopus-adk/pkg/fieldmetrics"
	"github.com/insajin/autopus-adk/pkg/harnessfb"
)

// newUIRepo is a committed React project with one existing page.
func newUIRepo(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	writeRel(t, root, "package.json", `{"dependencies":{"react":"19.0.0","next":"15.0.0"}}`)
	writeRel(t, root, "app/page.tsx", "export default function Home() { return <main>home</main> }\n")
	git(t, root, "init", "-q")
	git(t, root, "add", "-A")
	git(t, root, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-qm", "base")
	return root
}

func git(t *testing.T, root string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_SYSTEM=/dev/null")
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, string(out))
}

func evaluate(t *testing.T, root string, changed []string, globs []string) Coverage {
	t.Helper()
	ctx := context.Background()
	return Evaluate(root, changed, NewFiles(ctx, root, changed), Rewritten(ctx, root, changed), globs)
}

func missingFiles(v Coverage) []string {
	var out []string
	for _, f := range v.Missing {
		out = append(out, f.File)
	}
	return out
}

func TestNewFiles_AddedAndUntrackedOnly(t *testing.T) {
	root := newUIRepo(t)
	writeRel(t, root, "app/page.tsx", "export default function Home() { return <main>edited</main> }\n")
	writeRel(t, root, "app/checkout/page.tsx", "x")
	writeRel(t, root, "app/cart/page.tsx", "x")
	git(t, root, "add", "app/cart/page.tsx")
	got := NewFiles(context.Background(), root, []string{"app/page.tsx", "app/checkout/page.tsx", "app/cart/page.tsx"})
	assert.ElementsMatch(t, []string{"app/checkout/page.tsx", "app/cart/page.tsx"}, got)
}

func TestEvaluate_NewScreenNeedsReferencesCoveringIt(t *testing.T) {
	root := newUIRepo(t)
	writeRel(t, root, "app/checkout/page.tsx", "export default function C() { return null }\n")
	writeRel(t, root, "app/page.tsx", "export default function Home() { return <main>edited</main> }\n")
	changed := []string{"app/checkout/page.tsx", "app/page.tsx"}

	v := evaluate(t, root, changed, nil)
	assert.Equal(t, []string{"app/checkout/page.tsx"}, missingFiles(v), "the new page blocks; the edited one does not")

	research(t, root, "settings", "app/settings/**")
	assert.Equal(t, []string{"app/checkout/page.tsx"}, missingFiles(evaluate(t, root, changed, nil)),
		"references for other screens do not cover it")

	_, _, err := Start(root, "checkout", "flow", []string{"app/checkout/**"}, t0)
	require.NoError(t, err)
	v = evaluate(t, root, changed, nil)
	require.Len(t, v.Missing, 1, "a started record alone covers nothing")
	assert.Equal(t, "checkout", v.Missing[0].Record)
	assert.Contains(t, v.Missing[0].Why, "0 of 2")

	research(t, root, "checkout", "app/checkout/**")
	assert.Empty(t, evaluate(t, root, changed, nil).Missing)
	require.NoError(t, os.RemoveAll(filepath.Join(root, ".autopus/ux/checkout/refs")))
	assert.Empty(t, evaluate(t, root, changed, nil).Missing, "a clone without the local screenshots stays covered")
}

func TestEvaluate_ExemptionNeedsAReason(t *testing.T) {
	root := newUIRepo(t)
	writeRel(t, root, "app/admin/page.tsx", "// autopus:ux-exempt internal admin screen\nexport default function A() {}\n")
	writeRel(t, root, "app/spike/page.tsx", "// autopus:ux-exempt\nexport default function S() {}\n")
	v := evaluate(t, root, []string{"app/admin/page.tsx", "app/spike/page.tsx"}, nil)
	assert.Equal(t, []Exempt{{File: "app/admin/page.tsx", Reason: "internal admin screen"}}, v.Exempt)
	require.Len(t, v.Missing, 1)
	assert.Equal(t, "app/spike/page.tsx", v.Missing[0].File)
	assert.Contains(t, v.Missing[0].Why, "no reason")
}

func TestEvaluate_WaiverCoversItsScreens(t *testing.T) {
	root := newUIRepo(t)
	writeRel(t, root, "app/checkout/page.tsx", "x")
	changed := []string{"app/checkout/page.tsx"}
	require.Len(t, evaluate(t, root, changed, nil).Missing, 1, "positive control")
	_, err := Waive(root, "checkout", "", []string{"app/checkout/**"}, t0)
	assert.ErrorContains(t, err, "--reason")
	_, err = Waive(root, "checkout", "internal tool", nil, t0)
	assert.ErrorContains(t, err, "--screen")
	_, err = Waive(root, "checkout", "internal tool", []string{"app/checkout/**"}, t0)
	require.NoError(t, err)
	assert.Empty(t, evaluate(t, root, changed, nil).Missing)
}

// A started record puts its screens in scope even when they already exist.
func TestEvaluate_StartedRecordCoversEdits(t *testing.T) {
	root := newUIRepo(t)
	writeRel(t, root, "app/page.tsx", "export default function Home() { return <main>edited</main> }\n")
	changed := []string{"app/page.tsx"}
	assert.Empty(t, evaluate(t, root, changed, nil).Missing, "an edit alone is out of scope")
	_, _, err := Start(root, "home", "redesign the home page", []string{"app/page.tsx"}, t0)
	require.NoError(t, err)
	v := evaluate(t, root, changed, nil)
	require.Len(t, v.Missing, 1)
	assert.Equal(t, "home", v.Missing[0].Record)

	_, _, err = Start(root, "noscreens", "a flow without screens yet", nil, t0)
	require.NoError(t, err)
	writeRel(t, root, "src/util.go", "package x\n")
	assert.Equal(t, []string{"app/page.tsx"}, missingFiles(evaluate(t, root, []string{"app/page.tsx", "src/util.go"}, nil)),
		"a record without screens covers UI files only")
}

func TestEvaluate_ScreenGlobsAndBackendRoutes(t *testing.T) {
	root := newUIRepo(t)
	writeRel(t, root, "src/features/cart/Screen.tsx", "x")
	writeRel(t, root, "src/pages/About.tsx", "x")
	changed := []string{"src/features/cart/Screen.tsx", "src/pages/About.tsx"}
	assert.Equal(t, []string{"src/features/cart/Screen.tsx"}, missingFiles(evaluate(t, root, changed, []string{"src/features/**/Screen.tsx"})))

	api := t.TempDir()
	writeRel(t, api, "package.json", `{"dependencies":{"express":"5.0.0"}}`)
	git(t, api, "init", "-q")
	writeRel(t, api, "routes/users.js", "module.exports = {}\n")
	writeRel(t, api, "views/index.html", "<p>x</p>")
	assert.Equal(t, []string{"views/index.html"}, missingFiles(evaluate(t, api, []string{"routes/users.js", "views/index.html"}, nil)),
		"an Express router is not a screen; its HTML view is (positive control)")
	assert.False(t, MayApply(api, []string{"routes/users.go", "README.md"}, nil), "no UI file, no record")
}

func TestMetrics_CountedOncePerKey(t *testing.T) {
	root := newUIRepo(t)
	research(t, root, "checkout", "app/checkout/**")
	shot(t, root, "checkout", "c.png", 99)
	_, err := AddRef(root, "checkout", product("https://example.com/c", "c.png"))
	require.NoError(t, err, "one more reference on a researched record")
	_, err = Waive(root, "admin", "internal", []string{"app/admin/**"}, t0)
	require.NoError(t, err)
	gitDir, err := harnessfb.GitDir(root)
	require.NoError(t, err)
	s := fieldmetrics.SummarizeUX(fieldmetrics.Load(gitDir), t0.Add(-1))
	assert.Equal(t, 1, s.Researched)
	assert.Equal(t, 1, s.Waivers)
}

// Screens approved with a version that had prototype approval stay covered.
func TestEvaluate_EarlierApprovalStillCovers(t *testing.T) {
	root := newUIRepo(t)
	writeRel(t, root, "app/checkout/page.tsx", "x")
	_, _, err := Start(root, "checkout", "flow", []string{"app/checkout/**"}, t0)
	require.NoError(t, err)
	changed := []string{"app/checkout/page.tsx"}
	require.Len(t, evaluate(t, root, changed, nil).Missing, 1, "positive control")
	writeRel(t, root, ".autopus/ux/checkout/approval.json", `{"id":"checkout","files":{"index.html":"ab"},"screens":["app/checkout/**"]}`)
	assert.Empty(t, evaluate(t, root, changed, nil).Missing)
}

func TestEvaluate_RewrittenScreenIsDesignWork(t *testing.T) {
	root := newUIRepo(t)
	lines := func(prefix string, n int) string {
		var b strings.Builder
		for i := range n {
			fmt.Fprintf(&b, "<p>%s %d</p>\n", prefix, i)
		}
		return b.String()
	}
	writeRel(t, root, "app/big/page.tsx", lines("old", 200))
	writeRel(t, root, "app/moved/page.tsx", lines(strings.Repeat("moved ", 20), 100))
	writeRel(t, root, "src/components/List.tsx", lines("old", 100))
	git(t, root, "add", "-A")
	git(t, root, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-qm", "screens")
	changed := []string{"app/big/page.tsx", "app/group/moved/page.tsx", "src/components/List.tsx"}
	check := func() []string { return missingFiles(evaluate(t, root, changed, nil)) }

	require.NoError(t, os.MkdirAll(filepath.Join(root, "app/group/moved"), 0o755))
	git(t, root, "mv", "app/moved/page.tsx", "app/group/moved/page.tsx")
	writeRel(t, root, "src/components/List.tsx", lines("new", 100))
	writeRel(t, root, "app/big/page.tsx", lines("old", 140)+lines("new", 60))
	assert.Empty(t, check(), "60 of 200 lines is an edit; a move and a component are no screens to design")
	writeRel(t, root, "app/big/page.tsx", "  "+strings.ReplaceAll(lines("old", 200), "\n", "\n  "))
	assert.Empty(t, check(), "indentation alone is no rewrite")
	writeRel(t, root, "app/big/page.tsx", lines("old", 60)+lines("new", 60))
	assert.Equal(t, []string{"app/big/page.tsx"}, check(), "half of the file is new")
	writeRel(t, root, "app/big/page.tsx", lines("new", 59))
	assert.Empty(t, check(), "a short file is a small edit")

	writeRel(t, root, "app/big/page.tsx", lines("old", 200)+strings.Repeat("\n", 200))
	assert.Empty(t, check(), "blank lines are no rewrite")
	writeRel(t, root, "app/big/page.tsx", lines("old", 61)+strings.TrimSuffix(lines("new", 60), "\n"))
	assert.Empty(t, check(), "60 of 121 lines, the last one unterminated")

	moved := "app/group/moved/page.tsx"
	writeRel(t, root, moved, lines(strings.Repeat("moved ", 20), 100)+lines("n", 100))
	git(t, root, "add", moved)
	assert.NotContains(t, NewFiles(context.Background(), root, changed), moved, "git still sees a rename")
	assert.Equal(t, []string{moved}, check(), "a moved screen is compared with what it was")
}

// The comment the block message offers works for every file it blocks.
func TestEvaluate_ExemptionLiftsARecordsScreen(t *testing.T) {
	root := newUIRepo(t)
	_, _, err := Start(root, "home", "redesign", []string{"app/page.tsx"}, t0)
	require.NoError(t, err)
	writeRel(t, root, "app/page.tsx", "// edited\n")
	require.Len(t, evaluate(t, root, []string{"app/page.tsx"}, nil).Missing, 1, "positive control")
	writeRel(t, root, "app/page.tsx", "// autopus:ux-exempt copy fix only\n")
	v := evaluate(t, root, []string{"app/page.tsx"}, nil)
	assert.Empty(t, v.Missing)
	assert.Equal(t, []Exempt{{File: "app/page.tsx", Reason: "copy fix only"}}, v.Exempt)
}

// A waived record puts none of its other screens in scope.
func TestEvaluate_WaivedRecordLeavesOtherEditsAlone(t *testing.T) {
	root := newUIRepo(t)
	_, _, err := Start(root, "home", "redesign", []string{"app/page.tsx"}, t0)
	require.NoError(t, err)
	require.Len(t, evaluate(t, root, []string{"app/page.tsx"}, nil).Missing, 1, "positive control")
	_, err = Waive(root, "home", "moved", []string{"app/other/**"}, t0)
	require.NoError(t, err)
	assert.Empty(t, evaluate(t, root, []string{"app/page.tsx"}, nil).Missing)
}

// A test or story beside a screen is not the screen.
func TestEvaluate_RecordLeavesTestsAndStoriesAlone(t *testing.T) {
	root := newUIRepo(t)
	_, _, err := Start(root, "home", "redesign", []string{"app/**"}, t0)
	require.NoError(t, err)
	got := evaluate(t, root, []string{"app/page.tsx", "app/page.test.tsx", "app/page.stories.tsx"}, nil)
	assert.Equal(t, []string{"app/page.tsx"}, missingFiles(got))
}
