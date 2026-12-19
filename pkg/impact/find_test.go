package impact

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/insajin/autopus-adk/pkg/setup"
	"github.com/stretchr/testify/require"
)

func TestFindBeforeEditing(t *testing.T) {
	lib := repo(t, map[string]string{
		".autopus/concepts.yaml": "roles:\n  - name: normalize\n    owner: internal/text.go\n  - name: normalize-ui\n    owner: ui/text.ts\n    draft: true\n",
		"internal/text.go":       "package sample\n// Normalize trims a name.\nfunc (c Client) Normalize(name string) string { return name }\n",
		"internal/text_test.go":  "package sample\nfunc TestTrim() { c.Normalize(\"hidden-value\") }\n",
		".autopus/tmp.go":        "func Normalize() {}\n",
		"not-code.md":            "Normalize\n",
	})
	client := repo(t, map[string]string{
		"feature one.ts": "export function lookup(value: string) {\n  return normalize(value)\n}\n",
		"app.py":         "def import_batch(row):\n    return normalize(row)\n",
		"src/test.rs":    "pub fn sanitize(text: &str) -> String { normalize(text) }\n",
	})
	write(t, lib.AbsPath, "new.py", "def normalize(): pass\n")
	results, err := Find(t.Context(), []setup.RepoComponent{lib, client}, "normalize")
	require.NoError(t, err)
	require.Len(t, results, 2)
	require.Equal(t, []Owner{{Role: "normalize", Path: "internal/text.go"}, {Role: "normalize-ui", Path: "ui/text.ts", Draft: true}}, results[0].Owners)
	require.Equal(t, []DiscoveryLocation{{File: "internal/text.go", Line: 3, Symbol: "Normalize"}}, results[0].Definitions)
	require.Equal(t, []DiscoveryLocation{{File: "internal/text_test.go", Line: 2, Symbol: "TestTrim"}}, results[0].Tests)
	require.Equal(t, []DiscoveryLocation{
		{File: "app.py", Line: 2, Symbol: "import_batch"},
		{File: "feature one.ts", Line: 2, Symbol: "lookup"},
		{File: "src/test.rs", Line: 1, Symbol: "sanitize"},
	}, results[1].References)
	data, err := json.Marshal(results)
	require.NoError(t, err)
	require.NotContains(t, string(data), "hidden-value")
}

func TestFindLiteralAndLimits(t *testing.T) {
	r := repo(t, map[string]string{
		"lib.ts":   "export const normalize = () => 1\n" + strings.Repeat("normalize()\n", 200),
		"owner.ts": "export function normalizeMany() {}\n",
	})
	for _, q := range []string{"", "  ", "x\nnormalize", "normalize\n", strings.Repeat("a", 300)} {
		_, err := Find(t.Context(), []setup.RepoComponent{r}, q)
		require.Error(t, err)
	}
	got, err := Find(t.Context(), []setup.RepoComponent{r}, "normalize")
	require.NoError(t, err)
	require.True(t, got[0].Truncated)
	require.Equal(t, []DiscoveryLocation{{File: "lib.ts", Line: 1, Symbol: "normalize"}, {File: "owner.ts", Line: 1, Symbol: "normalizeMany"}}, got[0].Definitions)
	require.NotEmpty(t, got[0].References)
	require.Less(t, len(got[0].References), 200)
	for _, q := range []string{".*", "--help"} {
		out, err := Find(t.Context(), []setup.RepoComponent{r}, q)
		require.NoError(t, err)
		require.Empty(t, out[0].Definitions)
		require.Empty(t, out[0].References)
	}
}
