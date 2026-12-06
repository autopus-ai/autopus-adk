package uxfirst

import (
	"context"
	"os"
	"os/exec"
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
	return Evaluate(root, changed, NewFiles(context.Background(), root, changed), globs, t0)
}

func missingFiles(v Coverage) []string {
	var out []string
	for _, f := range v.Missing {
		out = append(out, f.File)
	}
	return out
}

func approveProto(t *testing.T, root, id string, screens ...string) {
	t.Helper()
	_, _, err := Start(root, id, "flow", screens, t0)
	require.NoError(t, err)
	writeRel(t, root, ".autopus/ux/"+id+"/proto/index.html", "<html><body><button>Pay</button></body></html>")
	_, err = Approve(root, id, "test", t0)
	require.NoError(t, err)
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

func TestEvaluate_NewScreenNeedsApprovalCoveringIt(t *testing.T) {
	root := newUIRepo(t)
	writeRel(t, root, "app/checkout/page.tsx", "export default function C() { return null }\n")
	writeRel(t, root, "app/page.tsx", "export default function Home() { return <main>edited</main> }\n")
	changed := []string{"app/checkout/page.tsx", "app/page.tsx"}

	v := evaluate(t, root, changed, nil)
	assert.Equal(t, []string{"app/checkout/page.tsx"}, missingFiles(v), "the new page blocks; the edited one does not")

	approveProto(t, root, "settings", "app/settings/**")
	assert.Equal(t, []string{"app/checkout/page.tsx"}, missingFiles(evaluate(t, root, changed, nil)),
		"an approval for other screens does not cover it")

	approveProto(t, root, "checkout", "app/checkout/**")
	assert.Empty(t, evaluate(t, root, changed, nil).Missing)

	writeRel(t, root, ".autopus/ux/checkout/proto/index.html", "<html><body>changed</body></html>")
	v = evaluate(t, root, changed, nil)
	require.Len(t, v.Missing, 1, "a changed prototype invalidates the approval")
	assert.Equal(t, "checkout", v.Missing[0].Record)
	assert.Contains(t, v.Missing[0].Why, "changed after approval")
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
	approveProto(t, root, "checkout", "app/checkout/**")
	_, err := Approve(root, "checkout", "test", t0)
	require.NoError(t, err, "approving the same state again")
	_, err = Waive(root, "admin", "internal", []string{"app/admin/**"}, t0)
	require.NoError(t, err)
	gitDir, err := harnessfb.GitDir(root)
	require.NoError(t, err)
	s := fieldmetrics.SummarizeUX(fieldmetrics.Load(gitDir), t0.Add(-1))
	assert.Equal(t, 1, s.Approvals)
	assert.Equal(t, 1, s.Waivers)
}

func TestRevision_IsAPrototypeChangeAfterNotesWereRead(t *testing.T) {
	root := newUIRepo(t)
	_, _, err := Start(root, "checkout", "flow", nil, t0)
	require.NoError(t, err)
	writeRel(t, root, ".autopus/ux/checkout/proto/index.html", "v1")
	assert.False(t, ObserveRevision(root, "checkout", t0), "no notes read yet")
	MarkNotesRead(root, "checkout")
	assert.False(t, ObserveRevision(root, "checkout", t0), "unchanged prototype")
	writeRel(t, root, ".autopus/ux/checkout/proto/index.html", "v2")
	assert.True(t, ObserveRevision(root, "checkout", t0))
	assert.False(t, ObserveRevision(root, "checkout", t0), "the round is closed")
	gitDir, _ := harnessfb.GitDir(root)
	assert.Equal(t, 1, fieldmetrics.SummarizeUX(fieldmetrics.Load(gitDir), t0.Add(-1)).Revisions)
}
