package debt

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRuleSamePackageAndContract(t *testing.T) {
	const owner = "package orders\nfunc canShip(n int) bool { return n>=2 && n<=15 }\n"
	root := lintRepo(t, map[string]string{
		"a.go":          owner,
		"b.go":          "package orders\nfunc validate(count int) bool { return count >= 2 /* lower */ && count <= 15 }\n",
		"diff.go":       "package orders\nfunc other(n int) bool { return n>=2 && n<15 }\n",
		"width.go":      "package orders\nfunc wider(n uint) bool { return n>=2 && n<=15 }\n",
		"local_test.go": strings.Replace(owner, "canShip", "testRule", 1),
		"other/pkg.go":  owner,
		"tagged.go":     "//go:build offline\n\n" + strings.Replace(owner, "canShip", "offline", 1),
		"simple.go":     "package orders\nfunc open(n int) bool { return n>1 }\nfunc visible(n int) bool { return n>1 }\n",
	})
	scan := func() []Item {
		items, err := Scan(t.Context(), root, 0)
		require.NoError(t, err)
		var rules []Item
		for _, it := range items {
			if it.Kind == "duplicate-rule" {
				rules = append(rules, it)
			}
		}
		return rules
	}
	got := scan()
	require.Len(t, got, 1)
	assert.Equal(t, []string{"a.go", "b.go"}, got[0].Places())
	// A v5 baseline already measured Go. Adding other languages must not
	// switch this check to added-line-only migration behavior.
	assert.Len(t, New(got, Baseline{Version: 5}), 1)
	old := Baseline{Version: 4}
	// Items already measured by v4 must not require an unrelated migration.
	assert.False(t, old.hasUnmeasured([]Item{{Kind: KindVacuous}, {Kind: KindTable}}))
	assert.True(t, old.hasUnmeasured(got))
	assert.Empty(t, Unknown(got, old, func(Item) bool { return false }))
	assert.Len(t, Unknown(got, old, func(Item) bool { return true }), 1)
	_, _, err := WriteBaseline(root, got, false)
	require.NoError(t, err)
	base, err := LoadBaseline(root)
	require.NoError(t, err)
	assert.Empty(t, New(scan(), base))
	write(t, root, "c.go", strings.Replace(owner, "canShip", "batch", 1))
	assert.Len(t, New(scan(), base), 1)
	write(t, root, "b.go", "package orders\nfunc validate(n int) bool { return canShip(n) }\n")
	write(t, root, "c.go", "package orders\nfunc batch(n int) bool { return canShip(n) }\n")
	assert.Empty(t, scan())
}
