package redproof

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

const goodRule = "package app\n\nfunc Keep(n int) int { return n }\n\nfunc Load() string { return \"ok\" }\n"

const ruleTest = `package app

import "testing"

func TestKeep(t *testing.T) {
	if Load() != "ok" {
		t.Fatal("setup: fixture did not load")
	}
	t.Run("zero", func(t *testing.T) {
		if Keep(0) != 0 { t.Fatal("zero changed") }
	})
	if got := Keep(7); got != 7 {
		t.Fatalf("lost the value: %d", got)
	}
}

func TestChatty(t *testing.T) {
	t.Log("checks that it never lost the value")
	if Keep(7) != 7 { t.Fatal("lost the value") }
}

func TestSubsSkip(t *testing.T) { t.Run("a", func(t *testing.T) { t.Skip("db") }) }

func TestSkips(t *testing.T) { t.Skip("later") }
`

// Every way to be red is told apart from the rule being broken.
func TestCheckTellsTheReasonsApart(t *testing.T) {
	dir := t.TempDir()
	put := func(name, body string) string {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600))
		return name
	}
	put("go.mod", "module example.org/app\n\ngo 1.23\n")
	put("rule.go", goodRule)
	put("rule_test.go", ruleTest)
	put("rule_plan9.go", "package app\n")
	other := put("other.txt", "package app\n\nfunc broken() {}\n")
	broken := func(name, body string) string { return "rule.go=" + put(name+".txt", body) }
	lost := broken("lost", "package app\n\nfunc Keep(n int) int { if n == 0 { return 0 }; return 1 }\n\nfunc Load() string { return \"ok\" }\n")
	for _, tc := range []struct {
		name, test, overlay, expect string
		want                        Verdict
		code                        int
	}{
		{"expected reason", "TestKeep", lost, "lost the value", Proven, 0},
		{"subtest", "TestKeep/zero", broken("zero", "package app\n\nfunc Keep(n int) int { return n + 1 }\n\nfunc Load() string { return \"ok\" }\n"), "zero changed", Proven, 0},
		{"still passes", "TestKeep", broken("comment", goodRule+"// a comment\n"), "lost the value", Survived, 3},
		{"setup fails", "TestKeep", broken("setup", "package app\n\nfunc Keep(n int) int { return 1 }\n\nfunc Load() string { return \"\" }\n"), "lost the value", WrongReason, 4},
		{"panics", "TestKeep", broken("panics", "package app\n\nfunc Keep(n int) int { panic(\"boom\") }\n\nfunc Load() string { return \"ok\" }\n"), "lost the value", WrongReason, 4},
		{"panic echoes assertion", "TestKeep", broken("echo", "package app\n\nfunc Keep(n int) int { panic(\"lost the value\") }\nfunc Load() string { return \"ok\" }\n"), "lost the value", WrongReason, 4},
		{"does not compile", "TestKeep", broken("build", "package app\n\nfunc Keep(n int) int { return }\n"), "lost the value", BuildFailed, 5},
		{"phrase printed while passing", "TestChatty", lost, "lost the value", Inconclusive, 6},
		{"skipped", "TestSkips", lost, "later", Inconclusive, 6},
		{"every subtest skipped", "TestSubsSkip", lost, "lost the value", Inconclusive, 6},
		{"file not built", "TestKeep", "rule_plan9.go=" + other, "lost the value", Inconclusive, 6},
		{"no such test", "TestMissing", lost, "lost the value", Inconclusive, 6},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rep, err := Check(t.Context(), Options{Dir: dir, Test: tc.test, Package: ".", Overlays: []string{tc.overlay}, Expect: tc.expect, Timeout: time.Minute})
			require.NoError(t, err)
			require.Equal(t, tc.want, rep.Verdict, "%s %v", rep.Reason, rep.Output)
			require.Equal(t, tc.code, rep.Verdict.ExitCode())
		})
	}
	now, err := os.ReadFile(filepath.Join(dir, "rule.go"))
	require.NoError(t, err)
	require.Equal(t, goodRule, string(now), "the tree is never written")
	for _, bad := range []Options{
		{Test: "TestKeep", Package: ".", Expect: "x"},
		{Test: "TestKeep|TestSkips", Package: ".", Expect: "x", Overlays: []string{lost}},
		{Test: "TestKeep", Package: "./...", Expect: "x", Overlays: []string{lost}},
		{Test: "TestKeep", Package: ".", Expect: " ", Overlays: []string{lost}},
		{Test: "TestKeep", Package: ".", Expect: "x", Overlays: []string{"rule.go=rule.go"}},
		{Test: "TestKeep", Package: ".", Expect: "x", Overlays: []string{"rule_test.go=lost.txt"}},
	} {
		bad.Dir, bad.Timeout = dir, time.Minute
		_, err := Check(t.Context(), bad)
		require.ErrorIs(t, err, ErrUsage)
	}
}

// A common source of truth is useful for production, but deriving both
// sides of an assertion from it can conceal both typos and extra entries.
func TestRegistryContractMutations(t *testing.T) {
	dir := t.TempDir()
	put := func(name, body string) {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(body), 0600))
	}
	put("go.mod", "module example.org/shop\n\ngo 1.23\n")
	const source = `package shop
const Product = "A"
var catalog = map[string]string{Product:"shop"}
var allowed = map[string]string{Product:"shop"}
func Accept(code string) bool { _,ok:=allowed[code]; return ok }
`
	put("shop.go", source)
	put("shop_test.go", `package shop
import ("maps"; "testing")
func TestShared(t *testing.T) {
 for k,v:=range catalog {
  if !Accept(k) || allowed[k]!=v { t.Fatal("product contract") }
 }
}
func TestIndependent(t *testing.T) {
 if !maps.Equal(allowed,map[string]string{"A":"shop"}) || !Accept("A") || Accept("B") { t.Fatal("product contract") }
}
`)
	for name, mutation := range map[string]string{
		"typo":  strings.Replace(source, `"A"`, `"AA"`, 1),
		"extra": strings.Replace(source, `allowed = map[string]string{`, `allowed = map[string]string{"B":"shop",`, 1),
	} {
		put(name+".txt", mutation)
		for test, want := range map[string]Verdict{"TestShared": Survived, "TestIndependent": Proven} {
			rep, err := Check(t.Context(), Options{Dir: dir, Test: test, Package: ".", Overlays: []string{"shop.go=" + name + ".txt"}, Expect: "product contract", Timeout: time.Minute})
			require.NoError(t, err)
			require.Equal(t, want, rep.Verdict, "%s %s: %s", name, test, rep.Reason)
		}
	}
}

func TestRedRejectsUnstableRecovery(t *testing.T) {
	dir := t.TempDir()
	for name, body := range map[string]string{
		"go.mod":     "module example.org/app\n\ngo 1.23\n",
		"rule.go":    goodRule,
		"broken.txt": "package app\nfunc Keep(n int) int { return -1 }\n",
		"rule_test.go": `package app
import ("os";"testing")
func TestKeep(t *testing.T) {
 if Keep(7)!=7 { t.Fatal("lost value") }
 if _,err:=os.Stat("seen");err==nil { t.Fatal("fixture leaked") }
 if err:=os.WriteFile("seen",nil,0600);err!=nil { t.Fatal(err) }
}`,
	} {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(body), 0600))
	}
	rep, err := Check(t.Context(), Options{Dir: dir, Test: "TestKeep", Package: ".", Overlays: []string{"rule.go=broken.txt"}, Expect: "lost value", Timeout: time.Minute})
	require.NoError(t, err)
	require.Equal(t, Inconclusive, rep.Verdict, "original code must pass again after the overlay")
}
