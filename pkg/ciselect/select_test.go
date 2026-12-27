package ciselect

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func put(t *testing.T, root, name, body string) {
	t.Helper()
	p := filepath.Join(root, name)
	require.NoError(t, os.MkdirAll(filepath.Dir(p), 0755))
	require.NoError(t, os.WriteFile(p, []byte(body), 0600))
}

func commit(t *testing.T, root string) string {
	t.Helper()
	for _, args := range [][]string{{"add", "."}, {"-c", "user.name=test", "-c", "user.email=test@example.invalid", "commit", "-qm", "fixture"}} {
		out, err := exec.Command("git", append([]string{"-C", root}, args...)...).CombinedOutput()
		require.NoError(t, err, string(out))
	}
	b, err := exec.Command("git", "-C", root, "rev-parse", "HEAD").Output()
	require.NoError(t, err)
	return strings.TrimSpace(string(b))
}

func fixture(t *testing.T) (string, SelectionIndex) {
	t.Helper()
	root := t.TempDir()
	require.NoError(t, exec.Command("git", "init", "-q", root).Run())
	for name, body := range map[string]string{
		"go.mod":              "module example.org/shop\n\ngo 1.23\n",
		"lib/price.go":        "package lib\nfunc Price() int {return 9}\n",
		"store/price_test.go": "package store\nimport (\"testing\"; \"example.org/shop/lib\")\nfunc TestPrice(t *testing.T){if lib.Price()!=9 {t.Fatal(\"price\")}}\n",
		"web/price.ts":        "export const price=9\n", "web/cart.ts": "import {price} from './price'\n",
		"web/cart.test.ts": "import './cart'\n",
		"model.py":         "amount = 9\n", "test_shop.py": "from model import amount\ndef test_price(): assert amount==9\n",
		"rs/Cargo.toml": "[package]\nname='shop'\nversion='0.1.0'\n",
		"rs/src/lib.rs": "pub fn cost()->u8{9}\n", "rs/tests/price.rs": "#[test] fn price(){ assert_eq!(shop::cost(),9); }\n",
		"required.py": "# required\n", "template.txt": "Hello\n", "shared.txt": "shared\n",
	} {
		put(t, root, name, body)
	}
	return root, SelectionIndex{Commit: commit(t, root), Complete: true, Shared: []string{"shared.txt"}, Tests: []TestObservation{
		{ID: "price", File: "store/price_test.go", Status: "pass"},
		{ID: "cart", File: "web/cart.test.ts", Status: "pass"},
		{ID: "py", File: "test_shop.py", Inputs: []string{"model.py", "template.txt"}, Status: "pass"},
		{ID: "rust", File: "rs/tests/price.rs", Inputs: []string{"rs/src/lib.rs"}, Status: "pass"},
		{ID: "always", File: "required.py", Mandatory: true, Status: "pass"},
		{ID: "discover", File: "required.py", Discovery: true, Status: "pass"},
		{ID: "retry", File: "required.py", Status: "fail"},
	}}
}

func TestCISelectImpact(t *testing.T) {
	for _, tc := range []struct{ file, body, want string }{
		{"lib/price.go", "package lib\nfunc Price() int {return 3}\n", "price"},
		{"web/price.ts", "export const price=8\n", "cart"},
		{"model.py", "amount=8\n", "py"},
		{"template.txt", "Updated\n", "py"},
		{"rs/src/lib.rs", "pub fn cost()->u8{8}\n", "rust"},
	} {
		t.Run(tc.file, func(t *testing.T) {
			root, m := fixture(t)
			put(t, root, tc.file, tc.body)
			r, err := Plan(t.Context(), root, m.Commit, m)
			require.NoError(t, err)
			require.False(t, r.SelectAll, r.Reasons)
			require.ElementsMatch(t, []string{"always", "discover", "retry", tc.want}, r.Selected)
			require.NotEmpty(t, r.Reasons[tc.want])
		})
	}
}

func TestCISelectFallbacks(t *testing.T) {
	for name, mutate := range map[string]func(*testing.T, string, *SelectionIndex){
		"stale":      func(t *testing.T, root string, m *SelectionIndex) { m.Commit = "old" },
		"incomplete": func(t *testing.T, root string, m *SelectionIndex) { m.Complete = false },
		"discovery":  func(t *testing.T, root string, m *SelectionIndex) { put(t, root, "new.py", "test=0") },
		"deleted": func(t *testing.T, root string, m *SelectionIndex) {
			require.NoError(t, os.Remove(filepath.Join(root, "model.py")))
		},
		"shared": func(t *testing.T, root string, m *SelectionIndex) { put(t, root, "shared.txt", "changed") },
		"unknown": func(t *testing.T, root string, m *SelectionIndex) {
			put(t, root, "model.py", "amount=8")
			m.Tests[2].Inputs = nil
		},
	} {
		t.Run(name, func(t *testing.T) {
			root, m := fixture(t)
			mutate(t, root, &m)
			r, err := Plan(t.Context(), root, "HEAD", m)
			require.NoError(t, err)
			require.True(t, r.SelectAll)
			require.NotEmpty(t, r.Fallback)
			require.Contains(t, r.Selected, "cart")
		})
	}
}

func TestCISelectProfile(t *testing.T) {
	root, m := fixture(t)
	profile := filepath.Join(t.TempDir(), "cover.out")
	cmd := exec.CommandContext(context.Background(), "go", "test", "-count=1", "-run", "^TestPrice$", "-coverpkg=./...", "-coverprofile="+profile, "./store")
	cmd.Dir = root
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, string(out))
	require.NoError(t, Record(t.Context(), root, &m, []string{"price=" + profile}))
	require.Equal(t, []string{"lib/price.go"}, m.Tests[0].Inputs)
}

func TestCISelectFullRunAudit(t *testing.T) {
	root, m := fixture(t)
	put(t, root, "model.py", "amount=1\n")
	full := m
	full.Commit = commit(t, root)
	full.Tests = append([]TestObservation(nil), m.Tests...)
	r, err := Plan(t.Context(), root, m.Commit, m)
	require.NoError(t, err)
	r.Compare(t.Context(), root, full)
	require.Equal(t, "fail", r.Verdict)
	require.Empty(t, r.Missed)
	full.Tests[0].Status = "fail"
	r.Compare(t.Context(), root, full)
	require.Equal(t, "missed", r.Verdict)
	require.Equal(t, []string{"price"}, r.Missed)
	for i := range full.Tests {
		full.Tests[i].Status = "pass"
	}
	r.Compare(t.Context(), root, full)
	require.Equal(t, "pass", r.Verdict)
	full.Tests = full.Tests[:len(full.Tests)-1]
	r.Compare(t.Context(), root, full)
	require.Equal(t, "inconclusive", r.Verdict)
	require.Contains(t, r.Full.Problem, "inventory")
	require.Nil(t, r.Missed)
	m.Complete = false
	fallback, err := Plan(t.Context(), root, m.Commit, m)
	require.NoError(t, err)
	fallback.Compare(t.Context(), root, full)
	require.Equal(t, "inconclusive", fallback.Verdict, "full discovery must retain a previous failure")
	require.Contains(t, fallback.Full.Problem, "retry")
	m.Tests[len(m.Tests)-1].Status = "skip"
	fallback, err = Plan(t.Context(), root, m.Commit, m)
	require.NoError(t, err)
	fallback.Compare(t.Context(), root, full)
	require.Equal(t, "inconclusive", fallback.Verdict, "full discovery must retain a prior skip")
	full.Tests = append(full.Tests, TestObservation{ID: "retry", Status: "pass"})
	fallback.Compare(t.Context(), root, full)
	require.Equal(t, "pass", fallback.Verdict)
}

func TestCISelectExecutesBothLanes(t *testing.T) {
	python, err := exec.LookPath("python3")
	require.NoError(t, err, "python3 is required for the test adapter")
	root, m := fixture(t)
	put(t, root, "model.py", "amount=8\n")
	commit(t, root)
	// The driver runs the real Python contract as an independent full-suite check.
	adapter := t.TempDir()
	put(t, adapter, "run", "#!"+python+"\n"+`import json,os,sys
sys.dont_write_bytecode=True
sys.path.insert(0,os.getcwd())
req=json.load(sys.stdin)
ids=['price','cart','py','rust','always','discover','retry'] if req['full'] else req['tests']
rows=[]
for name in ids:
    status="pass"
    if name=="cart":
        try:
            from model import amount
            assert amount==9
        except AssertionError:
            status="fail"
    rows.append(dict(id=name,status=status))
print(json.dumps(dict(complete=True,commit=req['commit'],tests=rows)))
sys.exit(any(row["status"]=="fail" for row in rows))
`)
	runner := filepath.Join(adapter, "run")
	require.NoError(t, os.Chmod(runner, 0700))
	r, err := Plan(t.Context(), root, m.Commit, m)
	require.NoError(t, err)
	require.NoError(t, r.Execute(t.Context(), root, runner, time.Minute))
	require.Equal(t, "missed", r.Verdict)
	require.Equal(t, []string{"cart"}, r.Missed)
	require.Equal(t, 0, r.Selection.Exit)
	require.Equal(t, 1, r.Full.Exit)
	require.NotNil(t, r.Full.DurationMS)
	require.NotNil(t, r.Selection.DurationMS)
	m.Complete = false
	fallback, err := Plan(t.Context(), root, m.Commit, m)
	require.NoError(t, err)
	require.NoError(t, fallback.Execute(t.Context(), root, runner, time.Minute))
	require.Equal(t, "fail", fallback.Verdict)
	require.Nil(t, fallback.Selection)
	require.Equal(t, 1, fallback.Full.Exit)
}
