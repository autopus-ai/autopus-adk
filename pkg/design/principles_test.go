package design

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func loadText(t *testing.T, files map[string]string, limit int) string {
	t.Helper()
	root := t.TempDir()
	for name, body := range files {
		writeFile(t, root, name, body)
	}
	ctx, err := LoadContext(root, Options{Enabled: true, MaxContextLines: limit})
	require.NoError(t, err)
	require.True(t, ctx.Found)
	return ctx.PromptSection()
}

// The reported fault: a source_of_truth file replaced the design file.
func TestDesignFileComesBeforeItsReference(t *testing.T) {
	t.Parallel()
	for name, refs := range map[string]string{
		"reference only":       "[docs/research.md]",
		"design file is named": "[DESIGN.md, docs/research.md]",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			out := loadText(t, map[string]string{
				"docs/research.md": "# Old research\nOLD-RESEARCH-LINE\n",
				"DESIGN.md":        "---\nsource_of_truth: " + refs + "\n---\n\n# Design\n\n## First Principle\n\nPRINCIPLE-LINE\n",
			}, 80)
			assert.Equal(t, 1, strings.Count(out, "PRINCIPLE-LINE"))
			assert.Less(t, strings.Index(out, "PRINCIPLE-LINE"), strings.Index(out, "OLD-RESEARCH-LINE"))
			assert.NotContains(t, out, "Left out")
		})
	}
}

func TestLongDesignFileKeepsPrinciplesAndNamesWhatItLost(t *testing.T) {
	t.Parallel()
	var doc strings.Builder
	doc.WriteString("# Design\n")
	for i := range 40 {
		fmt.Fprintf(&doc, "\n## Area %d\n%s", i, repeatedLines(fmt.Sprintf("area %d", i), 5))
	}
	doc.WriteString("\n## First Principle\nEN-RULE\n\n### Dialogs\nEN-CHILD-RULE\n\n## 디자인 원칙\nKO-RULE\n\n## After\nplain\n")
	out := loadText(t, map[string]string{"DESIGN.md": doc.String()}, 20)
	for _, want := range []string{"EN-RULE", "EN-CHILD-RULE", "KO-RULE", "Left out (limit 20 lines"} {
		assert.Contains(t, out, want)
	}
	_, left, _ := strings.Cut(out, "Left out")
	for i := 5; i < 40; i++ {
		assert.Contains(t, left, fmt.Sprintf("Area %d", i))
	}
	assert.NotContains(t, left, "Principle")
}

func TestReferenceKeepsAShareOfTheLines(t *testing.T) {
	t.Parallel()
	out := loadText(t, map[string]string{
		"DESIGN.md": "---\nsource_of_truth: [docs/a.md, docs/b.md]\n---\n# Design\n" + repeatedLines("own", 100),
		"docs/a.md": "# A\n" + repeatedLines("ref", 100),
		"docs/b.md": "# B\nSECOND\n",
	}, 40)
	assert.Equal(t, 19, strings.Count(out, "own "))
	assert.Equal(t, 19, strings.Count(out, "ref "))
	assert.NotContains(t, out, "SECOND")
	assert.Contains(t, out, "- docs/b.md: the whole file")
}

func TestPrincipleSectionsAreReadFromRealHeadings(t *testing.T) {
	t.Parallel()
	principles := func(doc string) string { return strings.Join(summarize(doc, 5, true).principles, "\n") }

	assert.Equal(t, "## Principles\n```sh\n# not a heading\n```\nkept",
		principles("# Doc\n\n## Principles\n```sh\n# not a heading\n```\nkept\n\n## Other\nx\n"))
	// A title that says "principles" does not make the whole file one.
	assert.Equal(t, "# Design Principles\nintro", principles("# Design Principles\nintro\n\n## Colors\nblue\n"))
	assert.Equal(t, "# 원칙\n## 화면\n짧게", principles("# 원칙\n\n## 화면\n짧게\n\n# 색\n파랑\n"))
}

func TestSetextHeadingsAreHeadings(t *testing.T) {
	t.Parallel()
	principles := func(doc string) string { return strings.Join(summarize(doc, 5, true).principles, "\n") }
	assert.Equal(t, "Principles\n----------\nkept", principles("# Doc\n\nPrinciples\n----------\nkept\n\nColors\n------\nblue\n"))
	// A line of dashes after a list, a quote or a blank line is a rule.
	for _, doc := range []string{"- Principles\n---\nx\n", "> Principles\n---\nx\n", "Principles\n\n---\nx\n", "```\nPrinciples\n---\n```\nx\n"} {
		assert.Empty(t, principles(doc), doc)
	}
}

func TestWindowsFilesAreRead(t *testing.T) {
	t.Parallel()
	out := loadText(t, map[string]string{
		"DESIGN.md": "\ufeff---\r\nsource_of_truth: [docs/a.md]\r\n---\r\n# D\r\n\r\n## 원칙\r\nRULE\r\n",
		"docs/a.md": "# A\r\nREF\r\n",
	}, 20)
	assert.Contains(t, out, "## 원칙\nRULE\n")
	assert.Contains(t, out, "REF")
	assert.NotContains(t, out, "source_of_truth:")
}

// Old principles in a reference document must not flood the context.
func TestOnlyTheDesignFilesPrinciplesPassTheLimit(t *testing.T) {
	t.Parallel()
	out := loadText(t, map[string]string{
		"DESIGN.md":        "---\nsource_of_truth: [docs/research.md]\n---\n# D\nown\n",
		"docs/research.md": "# R\n\n## Principles we tried\n" + repeatedLines("OLD", 150),
	}, 20)
	assert.Equal(t, 17, strings.Count(out, "OLD "))
}

func TestConfiguredDesignFileKeepsTheProjectsPrinciples(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	writeFile(t, root, "docs/base.md", "# Base\n"+repeatedLines("base", 30))
	writeFile(t, root, "DESIGN.md", "# D\n\n## First Principle\nPRINCIPLE-LINE\n")
	opts := Options{Enabled: true, Paths: []string{"docs/base.md"}, MaxContextLines: 10}
	ctx, err := LoadContext(root, opts)
	require.NoError(t, err)
	assert.Equal(t, "docs/base.md", ctx.SourcePath)
	assert.Contains(t, ctx.Summary, "PRINCIPLE-LINE")
	assert.Equal(t, "DESIGN.md", ctx.PrinciplesPath)

	require.NoError(t, os.Remove(filepath.Join(root, "DESIGN.md")))
	ctx, err = LoadContext(root, opts)
	require.NoError(t, err)
	assert.True(t, ctx.Found)
	assert.Empty(t, ctx.Diagnostics)
}

func TestAReferenceThatCannotBeReadHidesNothing(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	writeFile(t, root, "DESIGN.md", "---\nsource_of_truth: [docs/dir.md, docs/a.md]\n---\n# D\nOWN\n")
	writeFile(t, root, "docs/a.md", "REF\n")
	require.NoError(t, os.Mkdir(filepath.Join(root, "docs/dir.md"), 0o755))
	ctx, err := LoadContext(root, Options{Enabled: true})
	require.NoError(t, err)
	assert.Contains(t, ctx.PromptSection(), "OWN")
	assert.Contains(t, ctx.PromptSection(), "REF")
	assert.Contains(t, ctx.PromptSection(), "docs/dir.md: unreadable")
}

func TestSourceOfTruthMayBeOnePath(t *testing.T) {
	t.Parallel()
	assert.Equal(t, []string{"docs/a.md"}, parseSourceOfTruth("---\nsource_of_truth: docs/a.md\n---\n"))
	assert.Empty(t, parseSourceOfTruth("---\nsource_of_truth:\n---\n"))
}

func TestPrinciplesDoNotFloodThePrompt(t *testing.T) {
	t.Parallel()
	s := summarize("## Principles\n"+repeatedLines("rule", 5000), 10, true)
	assert.Len(t, s.principles, 200)
	assert.Equal(t, []string{"Principles (first 200 of 5001 lines shown)"}, s.omitted)
}

func TestPackShowsThePrinciples(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	writeFile(t, root, "DESIGN.md", "# Design\n\n## First Principle\nPRINCIPLE-LINE\n")
	pack, err := BuildPack(root, PackOptions{ContextOptions: Options{Enabled: true}})
	require.NoError(t, err)
	assert.Contains(t, pack.Markdown(), "## First Principle\nPRINCIPLE-LINE\n")

	writeFile(t, root, "DESIGN.md", "# Design\n\n## First Principle\n"+repeatedLines("rule", 250))
	pack, err = BuildPack(root, PackOptions{ContextOptions: Options{Enabled: true}})
	require.NoError(t, err)
	assert.Contains(t, pack.Markdown(), "First Principle (first 200 of 251 lines shown)")

	writeFile(t, root, "DESIGN.md", "# Design\n\n## Palette\nblue\n")
	pack, err = BuildPack(root, PackOptions{ContextOptions: Options{Enabled: true}})
	require.NoError(t, err)
	assert.Contains(t, pack.Markdown(), "- Principles: none in DESIGN.md")
}

func TestCompareText(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	for name, n := range map[string]int{
		"before/shrunk": 100, "after/shrunk": 80,
		"before/grown": 100, "after/grown": 300,
		"before/edge": 100, "after/edge": 150,
		"before/below": 100, "after/below": 149,
		"before/tiny": 4, "after/tiny": 30,
		"after/sub/new": 500, "before/gone": 10,
	} {
		// Spaces never count.
		writeFile(t, dir, name+".txt", strings.Repeat("글 \n", n))
	}
	writeFile(t, dir, "after/shrunk.png", "not text")
	got, err := CompareText(filepath.Join(dir, "before"), filepath.Join(dir, "after"))
	require.NoError(t, err)
	assert.Equal(t, []ScreenText{
		{"below", 100, 149, false}, {"edge", 100, 150, true}, {"gone", 10, -1, false}, {"grown", 100, 300, true},
		{"shrunk", 100, 80, false}, {"sub/new", -1, 500, false}, {"tiny", 4, 30, false},
	}, got.Screens)
	assert.Contains(t, got.Markdown(), "| grown | 100 | 300 | +200 **grew** |")
	assert.Contains(t, got.Markdown(), "| shrunk | 100 | 80 | -20 |")
}

func TestCompareTextRefusesToPassOnNothing(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeFile(t, dir, "before/a.txt", "a")
	writeFile(t, dir, "after/b.txt", "b")
	require.NoError(t, os.Mkdir(filepath.Join(dir, "empty"), 0o755))
	_, err := CompareText(filepath.Join(dir, "before"), filepath.Join(dir, "after"))
	require.ErrorIs(t, err, ErrNothingCompared)
	_, err = CompareText("", filepath.Join(dir, "empty"))
	require.ErrorContains(t, err, "no .txt capture")
	only, err := CompareText("", filepath.Join(dir, "after"))
	require.NoError(t, err)
	assert.Equal(t, []ScreenText{{"b", -1, 1, false}}, only.Screens)
}
