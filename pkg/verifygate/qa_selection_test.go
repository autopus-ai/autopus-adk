package verifygate

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTreeHash_ActiveExecInputs(t *testing.T) {
	const dir = ".autopus/qa/test-scenarios/"
	root := redRepo(t, map[string]string{".gitignore": dir + "ignored.yaml\nqa/automation/\n", "add.go": redAddBase}, map[string]string{"add.go": redAddFix})
	first := treeHash(t, root)
	writeFiles(t, root, map[string]string{dir + "candidates/staged.yaml": execScenarios})
	require.Equal(t, first, treeHash(t, root))
	for _, file := range []string{dir + "active.yaml", dir + "ignored.yaml", "qa/automation/active.yaml/add.yaml"} {
		writeFiles(t, root, map[string]string{file: execScenarios})
		added := treeHash(t, root)
		require.NotEqual(t, first, added, file)
		writeFiles(t, root, map[string]string{file: strings.Replace(execScenarios, "exit_code: 0", "exit_code: 1", 1)})
		first = treeHash(t, root)
		require.NotEqual(t, added, first, file)
	}
}

func TestQASelectionKeepsUnmappedCasesAndWidensUncertainChanges(t *testing.T) {
	root := redRepo(t, map[string]string{
		"go.mod":          redModule,
		"list/rows.go":    "package list\n",
		"list/other.go":   "package list\n",
		"listing/main.go": "package listing\n",
		"search.go":       "package redgate\n",
		"shared/store.go": "package shared\n",
		"billing/tax.go":  "package billing\n",
	}, map[string]string{"list/rows.go": "package list\nconst count=1\n"})
	rules := [][]string{{"list/"}, {"search.go"}, {"billing/"}, {"shared/"}, nil}
	got := ChangedQA(t.Context(), root, rules)
	require.Equal(t, []bool{true, false, false, false, true}, got.Include)
	require.Equal(t, 2, got.Selected)
	require.False(t, got.HighRisk)
	risky := selectQA(root, []string{"billing/tax.go"}, rules)
	require.True(t, risky.HighRisk)
	require.True(t, risky.Surface)
	require.True(t, risky.Mapped)
	require.Equal(t, 5, risky.Selected)
	more := selectQA(root, []string{"list/rows.go", "search.go"}, rules)
	require.Equal(t, []bool{true, true, false, false, true}, more.Include)
	for _, tc := range []struct {
		file, reason string
		extra        []string
	}{

		{"shared/store.go", "shared", nil},
		{"listing/main.go", "unmapped", nil},
		{"list/rows.go", "overlapping", []string{"list/rows.go"}},
		{"search.go", "invalid", []string{"../outside"}},
		{"search.go", "stale", []string{"missing.go"}},
	} {
		got := selectQA(root, []string{tc.file}, append(rules, tc.extra))
		require.Contains(t, got.Reason, tc.reason)
		require.Equal(t, 6, got.Selected)
		require.Nil(t, got.Include)
	}
	gitRun(t, root, "rm", "--quiet", "search.go")
	removed := ChangedQA(t.Context(), root, rules)
	require.Equal(t, []string{"search.go"}, removed.Unverified)
	require.Equal(t, 5, removed.Selected)
}

func TestStopPlanOnlyNarrowsExplicitlyMappedChanges(t *testing.T) {
	mapped := func(rule string) string {
		return strings.Replace(execScenarios, "ac: AC-1", "ac: AC-1\n    paths: ["+rule+"]", 1)
	}
	root := redRepo(t, map[string]string{
		"go.mod": redModule, "add.go": redAddBase, "search.go": "package redgate\n",
		".autopus/qa/test-scenarios/add.yaml":    mapped("add.go"),
		".autopus/qa/test-scenarios/search.yaml": mapped("search.go"),
	}, map[string]string{"add.go": redAddFix})
	mode := func(steps []Step) string {
		for _, s := range steps {
			if len(s.Argv) > 3 && s.Argv[1] == "qa" {
				return s.Argv[3]
			}
		}
		return ""
	}
	require.Equal(t, "--changed", mode(StopPlan(root, []string{"add.go"})))
	require.Equal(t, "--all", mode(Plan(root, []string{"add.go"})))
	require.Equal(t, "--all", mode(StopPlan(root, []string{"add.go", "go.mod"})))
}
