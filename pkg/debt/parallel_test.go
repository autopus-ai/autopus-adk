package debt

import (
	"context"
	"strings"
	"testing"
	"time"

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
	ls := lists("a.go", strings.Split(src, "\n"))
	require.Len(t, ls, 1)
	assert.Equal(t, []string{"a1", "b1", "c1"}, ls[0].Members)
}

func TestLists_EnumTupleUnionAndMapKeys(t *testing.T) {
	cases := map[string]string{
		"a.go": "package a\n\nconst (\n\tP Role = \"planner\"\n\tE Role = \"executor\"\n\tR Role = \"reviewer\"\n)\n",
		"a.ts": "export enum Role {\n  P = \"planner\",\n  E = \"executor\",\n  R = \"reviewer\",\n}\n",
		"b.ts": "export type Role = \"planner\" | \"executor\" | \"reviewer\";\n",
		"a.py": "ROLES = (\"planner\", \"executor\", \"reviewer\")\n",
		"m.go": "package a\n\nvar m = map[string]bool{\n\t\"planner\": true,\n\t\"executor\": true,\n\t\"reviewer\": true,\n}\n",
	}
	for file, src := range cases {
		ls := lists(file, strings.Split(src, "\n"))
		if len(ls) != 1 || strings.Join(ls[0].Members, ",") != "executor,planner,reviewer" {
			t.Errorf("%s: lists = %+v, want the three roles", file, ls)
		}
	}
	if ls := lists("v.go", strings.Split("package a\n\nvar m = map[string]string{\"a\": \"planner\", \"b\": \"executor\", \"c\": \"reviewer\"}\n", "\n")); len(ls) == 1 && ls[0].Members[0] == "executor" {
		t.Errorf("map values counted as members: %+v", ls)
	}
}

func TestExistedAtHEAD_CountsCopiesInTheSameFile(t *testing.T) {
	it := Item{Key: "parallel\x00list\x00x", File: "r.go", Members: []string{"executor", "planner", "reviewer"}}
	one := []byte("package r\n\nvar A = []string{\"planner\", \"executor\", \"reviewer\"}\n")
	two := append(append([]byte{}, one...), []byte("var B = []string{\"planner\", \"executor\", \"reviewer\"}\n")...)
	if countLike(it, one) >= countLike(it, two) {
		t.Fatalf("a second copy next to the original must count as new: %d vs %d", countLike(it, one), countLike(it, two))
	}
}

func TestLists_LongLineIsLinear(t *testing.T) {
	line := "var x = []string{" + strings.Repeat(`"has spaces in it", `, 5000) + "}"
	start := time.Now()
	lists("a.go", []string{line})
	if d := time.Since(start); d > 500*time.Millisecond {
		t.Fatalf("a 100KB line took %v", d)
	}
}

func TestLists_RecordMapIsNotAList(t *testing.T) {
	src := "var m = map[string]any{\n\t\"type\": \"object\",\n\t\"properties\": x,\n\t\"required\": y,\n}\n"
	if ls := lists("a.go", strings.Split(src, "\n")); len(ls) != 0 {
		t.Fatalf("a record map is not a list: %+v", ls)
	}
	set := "var s = map[string]bool{\"planner\": true, \"executor\": true, \"reviewer\": true}\n"
	if ls := lists("a.go", strings.Split(set, "\n")); len(ls) != 1 {
		t.Fatalf("a set map is a list: %+v", ls)
	}
}

func TestSameShape_ExtendingPastTwiceIsTheSame(t *testing.T) {
	if !sameShape([]string{"a", "b", "c"}, []string{"a", "b", "c", "d", "e", "f", "g"}) {
		t.Fatal("a list extended past twice its size is the same list")
	}
}

func TestTypes_TSOneLineAndNestedBounds(t *testing.T) {
	src := "export interface Point { x: number; y: number }\nconst cfg = {\n  host: 1,\n  port: 2,\n}\nexport interface Big {\n  a: string\n  inner: {\n    q: number\n  }\n  b: string\n}\n"
	ts := types("a.ts", []byte(src), strings.Split(src, "\n"))
	if len(ts) != 2 || strings.Join(ts[0].Members, ",") != "x,y" || strings.Join(ts[1].Members, ",") != "a,b,inner" {
		t.Fatalf("types = %+v", ts)
	}
}

func TestParallels_NoTypeMatchAcrossLanguages(t *testing.T) {
	e := map[string]*fileEntry{
		"backend/user.go":  {Types: []shape{{Name: "User", Line: 3, End: 9, Members: []string{"email", "id", "name", "role"}}}},
		"frontend/user.ts": {Types: []shape{{Name: "User", Line: 1, End: 6, Members: []string{"email", "id", "name", "role"}, Exported: true}}},
	}
	if got := parallels([]string{"backend/user.go", "frontend/user.ts"}, e); len(got) != 0 {
		t.Fatalf("a wire mirror in another language is not a parallel copy: %+v", got)
	}
}
