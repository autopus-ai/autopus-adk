package debt

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func kindsOf(items []Item, kind Kind) []string {
	var out []string
	for _, it := range items {
		if it.Kind == kind {
			out = append(out, it.File)
		}
	}
	return out
}

func TestParallels_SameListTypeAndName(t *testing.T) {
	root := debtRepo(t)
	write(t, root, "roles/roles.go", "package roles\n\nvar Roles = []string{\"planner\", \"executor\", \"reviewer\", \"tester\"}\n")
	write(t, root, "cli/agents.go", "package cli\n\nvar agentRoles = map[string]bool{\n\t\"planner\": true,\n\t\"executor\": true,\n\t\"reviewer\": true,\n}\n")
	write(t, root, "queue/a.go", "package queue\n\ntype Candidate struct {\n\tID string\n\tState string\n\tCreated int\n\tDecided int\n\tLesson string\n}\n")
	write(t, root, "harness/b.go", "package harness\n\ntype Candidate struct {\n\tID string\n\tState string\n\tCreated int\n\tDecided int\n\tPattern string\n}\n")
	write(t, root, "other/c.go", "package other\n\ntype Options struct {\n\tA, B, C, D string\n}\n")
	write(t, root, "more/d.go", "package more\n\ntype Options struct {\n\tA, B, C, E string\n}\n")
	items, err := Scan(context.Background(), root, 300)
	require.NoError(t, err)
	got := strings.Join(kindsOf(items, KindParallel), " ")
	assert.Contains(t, got, "roles/roles.go")
	assert.Contains(t, got, "cli/agents.go")
	assert.Contains(t, got, "queue/a.go")
	assert.Contains(t, got, "harness/b.go")
	for _, it := range items {
		if it.Kind == KindParallel && it.File == "cli/agents.go" {
			assert.Contains(t, it.String(), "also at roles/roles.go:3")
		}
	}
}

// A new parallel list is new debt; adding a value to a known one is not.
func TestParallels_RatchetNewCopyNotAnEdit(t *testing.T) {
	root := debtRepo(t)
	write(t, root, "roles/roles.go", "package roles\n\nvar Roles = []string{\"planner\", \"executor\", \"reviewer\", \"tester\"}\n")
	write(t, root, "cli/agents.go", "package cli\n\nvar agentRoles = []string{\"planner\", \"executor\", \"reviewer\"}\n")
	items, err := Scan(context.Background(), root, 300)
	require.NoError(t, err)
	_, _, err = WriteBaseline(root, items, false)
	require.NoError(t, err)
	base, err := LoadBaseline(root)
	require.NoError(t, err)

	write(t, root, "cli/agents.go", "package cli\n\nvar agentRoles = []string{\"planner\", \"executor\", \"reviewer\", \"tester\"}\n")
	items, err = Scan(context.Background(), root, 300)
	require.NoError(t, err)
	assert.Empty(t, kindsOf(New(items, base), KindParallel), "a value added to a known list")

	write(t, root, "web/roles.ts", "export const ROLES = ['planner', 'executor', 'reviewer', 'tester']\n")
	items, err = Scan(context.Background(), root, 300)
	require.NoError(t, err)
	assert.Equal(t, []string{"web/roles.ts"}, kindsOf(New(items, base), KindParallel), "a third copy is new")
}

func TestLists_IgnoreCallsAndImports(t *testing.T) {
	src := "import (\n\t\"fmt\"\n\t\"os\"\n\t\"strings\"\n)\nfmt.Println(\"a\", \"b\", \"c\")\nvar x = []string{\"a1\", \"b1\", \"c1\"}\n"
	ls := lists(strings.Split(src, "\n"))
	require.Len(t, ls, 1)
	assert.Equal(t, []string{"a1", "b1", "c1"}, ls[0].Members)
}
