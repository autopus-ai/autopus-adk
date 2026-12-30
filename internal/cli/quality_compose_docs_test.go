package cli

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// SPEC-MODELUX-001 REQ-MUX-23 / S18: the help of auto quality, auto update,
// and auto init, docs/quality.md, docs/quality.ko.md, and CHANGELOG.md document the role groups, the table, the binding, the
// update question rules, the GAP 1 classes, and the OMP requested-route
// scope. Every statement below comes from the code that prints it, so
// renaming a group, moving an agent, or rewording a label fails here until
// the documents follow.

// composeDocGroups returns each role group's label and its members in
// display order, as the composition step prints them.
func composeDocGroups(lang string) []string {
	var want []string
	for _, group := range composeRoleGroups {
		want = append(want, group.Label(lang), strings.Join(group.Agents, ", "))
	}
	return want
}

// composeDocLabels returns the table and status labels a document names in
// lang: the OMP column scope, the platform default cell, and the three GAP 1
// classes, the customized one with N for its count.
func composeDocLabels(lang string) []string {
	labels := composeTableLabelsFor(lang)
	text := composeTextFor(lang)
	return []string{
		labels.ompRequested,
		labels.platformDefault,
		text.StatusCurrent,
		text.StatusHistorical,
		strings.Replace(text.StatusCustomized, "%d", "N", 1),
	}
}

// composeDocUpdateRules are the update question rules every document states:
// the flags that keep the step from reading stdin and the preview flags that
// skip it.
var composeDocUpdateRules = []string{
	"Enter", "`--yes`", "`-y`", "`--auto`", "`--check`", "`CI`", "`--workspace`",
	"`--plan`", "`--preview`", "`--dry-run`",
}

func TestQualityHelp_LongDocumentsGroupsTableAndBinding(t *testing.T) {
	t.Parallel()

	long := newQualityCmd().Long
	help := flowText(long)
	for _, want := range composeDocGroups("en") {
		assert.Contains(t, help, want)
	}
	for _, want := range composeDocLabels("en") {
		assert.Contains(t, help, want)
	}
	for _, want := range []string{
		composeTextFor("en").Question,
		"agent=tier",
		"quality.presets.custom",
		"quality.default: custom",
		"never modified",
		"`auto quality show --agents`",
		"--apply",
		// Only the composition writes refuse a reference file; the subcommands
		// that take arguments keep their behavior (REQ-MUX-16).
		"The composition step and the per-tool editors refuse to write",
	} {
		assert.Contains(t, help, want)
	}
	for i, line := range strings.Split(long, "\n") {
		assert.LessOrEqual(t, len([]rune(line)), 80, "help line %d is wider than 80 columns: %q", i+1, line)
	}
}

func TestUpdateHelp_LongDocumentsTheCompositionQuestionRules(t *testing.T) {
	t.Parallel()

	update, _, err := NewRootCmd().Find([]string{"update"})
	require.NoError(t, err)
	help := flowText(update.Long)
	for _, want := range []string{"모델과 추론 강도", "auto quality review code", "auto quality review spec", "--configure-models", "--plan", "--preview", "--dry-run"} {
		assert.Contains(t, help, want)
	}
	// The compatibility editor is opt-in, and existing scripting and
	// preview flags remain available even when the menu is not shown.
	for _, flag := range []string{"yes", "auto", "check", "workspace", "plan", "preview", "dry-run", "configure-models"} {
		found := update.Flags().Lookup(flag) != nil || update.InheritedFlags().Lookup(flag) != nil
		assert.True(t, found, "auto update has no --%s flag", flag)
	}
	assert.NotNil(t, update.Flags().ShorthandLookup("y"), "auto update has no -y shorthand")
}

func TestInitHelp_LongDocumentsSessionDefaults(t *testing.T) {
	t.Parallel()

	initCmd, _, err := NewRootCmd().Find([]string{"init"})
	require.NoError(t, err)
	help := flowText(initCmd.Long)
	for _, want := range []string{"코드 리뷰", "탐색 QA", "프론트엔드 QA", "UX 판정", "고급", "--yes", "--quality", "설계 문서 리뷰"} {
		assert.Contains(t, help, want)
	}
	found := initCmd.Flags().Lookup("yes") != nil && initCmd.InheritedFlags().Lookup("quality") != nil
	assert.True(t, found, "auto init must have --yes and inherit --quality")
}

// composeDocRefusal names who refuses a reference file in each quality
// locale: the composition step and the per-tool editors, never the
// subcommands that take arguments (REQ-MUX-16).
var composeDocRefusal = map[string]string{
	"en": "The composition step and the per-tool editors refuse to write",
	"ko": "구성 단계와 도구별 편집기는 quality 블록에",
}

// TestComposeDocs_ReadmesDocumentGroupsTableBindingAndUpdate checks docs/quality.md
// in English and docs/quality.ko.md in Korean, in the words the step prints in
// that locale.
func TestComposeDocs_ReadmesDocumentGroupsTableBindingAndUpdate(t *testing.T) {
	t.Parallel()

	for path, lang := range map[string]string{"docs/quality.md": "en", "docs/quality.ko.md": "ko"} {
		doc := flowText(readRepoFile(t, strings.Split(path, "/")...))
		for _, want := range append(composeDocGroups(lang), composeDocLabels(lang)...) {
			assert.Contains(t, doc, want, "%s is missing %q", path, want)
		}
		for _, want := range append([]string{
			composeTextFor(lang).Question,
			"`agent=tier`",
			"`quality.presets.custom`",
			"`quality.default: custom`",
			"`auto quality show --agents`",
			"`auto quality --apply`",
			composeTableLabelsFor(lang).sessionModel,
			"`model: inherit`",
			"`model_reasoning_effort`",
			composeDocRefusal[lang],
		}, composeDocUpdateRules...) {
			assert.Contains(t, doc, want, "%s is missing %q", path, want)
		}
	}
}

// TestComposeDocs_ChangelogDocumentsTheFeatureAndTheWriterChange checks the
// Korean CHANGELOG entry, including the refusal of the composition writes and
// the per-tool editor on a quality block holding a YAML reference.
func TestComposeDocs_ChangelogDocumentsTheFeatureAndTheWriterChange(t *testing.T) {
	t.Parallel()

	changelog := flowText(readRepoFile(t, "CHANGELOG.md"))
	for _, want := range append(composeDocGroups("ko"), composeDocLabels("ko")...) {
		assert.Contains(t, changelog, want, "CHANGELOG.md is missing %q", want)
	}
	for _, want := range append([]string{
		"SPEC-MODELUX-001",
		composeTextFor("ko").Question,
		"역할별 직접 구성",
		"`agent=tier`",
		"`quality.presets.custom`",
		"`auto quality show --agents`",
		"구성 쓰기와 도구별 편집기 저장은",
		errQualityWriteRefused.Error(),
	}, composeDocUpdateRules...) {
		assert.Contains(t, changelog, want, "CHANGELOG.md is missing %q", want)
	}
}
