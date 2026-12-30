package cli

// SPEC-TUIUX-001 T9, probe A3 (REQ-TUX-13, REQ-TUX-15; acceptance S7, S14
// (c)): init's loop keeps the composition when the review's 뒤로 resumes the
// stage, drops it when the stage's menu goes back to the wizard, and
// keeps the saved preferences independent of the catalog. Compare with
// a control run using the final answers and again without a catalog change.

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/insajin/autopus-adk/internal/cli/tui"
	"github.com/insajin/autopus-adk/pkg/config"
)

// tuiuxCatalogs stubs the run's Codex catalog probe with acceptance
// catalogs in call order, the last one again once they run out.
func tuiuxCatalogs(t *testing.T, catalogs ...string) *int {
	t.Helper()
	data := make([][]byte, len(catalogs))
	for i, catalog := range catalogs {
		raw, err := os.ReadFile(filepath.Join(composeTableTestdata, strings.ToLower(catalog)+".json"))
		require.NoError(t, err)
		data[i] = raw
	}
	original := composeCodexCatalogProbe
	t.Cleanup(func() { composeCodexCatalogProbe = original })
	calls := new(int)
	composeCodexCatalogProbe = func(context.Context, string, time.Duration) ([]byte, error) {
		*calls++
		return data[min(*calls, len(data))-1], nil
	}
	return calls
}

// tuiuxRun is one IN run: its output, NPD, project, and wizard calls.
type tuiuxRun struct {
	out, npd, dir string
	calls         *[]tui.InitWizardOpts
}

// runTUIUXIN runs IN with the wizard seam answering results in turn and
// every form through the accessible helper.
func runTUIUXIN(t *testing.T, results []tui.InitWizardResult, lines ...string) tuiuxRun {
	t.Helper()
	calls := stubTUIUXWizard(t, results...)
	useNavComposeForms(t)
	dir := tuiuxProject(t)
	out, err := runTUIUXInit(t, dir, formInput(lines...))
	require.NoError(t, err, out)
	return tuiuxRun{out: out, npd: tuiuxNPD(t, dir), dir: dir, calls: calls}
}

// tuiuxWith returns W with its quality and methodology answers replaced.
func tuiuxWith(quality, methodology string) tui.InitWizardResult {
	w := tuiuxW()
	w.Quality, w.Methodology = quality, methodology
	return w
}

const (
	tuiuxReview     = "init · 확인"
	tuiuxDesignStep = "[2/5] Design Context"
)

// S7 (a): the review's 뒤로 after a stage that asked no form resumes the
// wizard at its last step; the run writes what W_none alone writes.
func TestInitInteractive_S7aReviewBackResumesTheWizard(t *testing.T) {
	newTUIUXEnv(t, true, "")
	run := runTUIUXIN(t, []tui.InitWizardResult{tuiuxW(), tuiuxWith("balanced", "none")}, "2\n", "\n")
	control := runTUIUXIN(t, []tui.InitWizardResult{tuiuxWith("balanced", "none")}, "\n")

	require.Len(t, *run.calls, 2)
	assert.Nil(t, (*run.calls)[0].Resume)
	assert.Equal(t, tuiuxW(), *(*run.calls)[1].Resume)
	second := run.out[strings.LastIndex(run.out, "적용할 설정\n"):]
	assert.Contains(t, second, "\n  방법론: None\n")
	assert.Equal(t, 2, strings.Count(run.out, tuiuxReview+"\n"))
	assert.Equal(t, 1, strings.Count(run.out, tuiuxDesignStep))
	assert.Equal(t, control.npd, run.npd)
}

// tuiuxIR is IR's composition answers on the Codex tab: Frontend QA on opus
// (option 3 under both catalogs) with effort low, every later form kept,
// then 적용.
var tuiuxIRCodexOpusLow = tuiuxLines([]string{"2\n", "3\n", "1\n", "3\n", "2\n"}, tuiuxEnters(2), []string{"2\n"})

// S7 (b), (b′): the review's 뒤로 resumes the stage with the composition
// kept. Native generation leaves the user model and effort untouched.
func TestInitInteractive_S7bReviewBackKeepsTheComposition(t *testing.T) {
	wrg := tuiuxWith(tui.QualityRoleGroups, "tdd")
	lines := tuiuxLines(tuiuxIRCodexOpusLow, []string{"\n", "2\n", "\n", "\n"}) // 유지, 뒤로, 유지, 적용
	run := func(t *testing.T, catalogs ...string) tuiuxRun {
		newTUIUXEnv(t, true, "")
		tuiuxCatalogs(t, catalogs...)
		return runTUIUXIN(t, []tui.InitWizardResult{wrg}, lines...)
	}
	t.Run("(b) CAT-A then CAT-B", func(t *testing.T) {
		got := run(t, "CAT-A", "CAT-B")
		newTUIUXEnv(t, true, "")
		tuiuxCatalogs(t, "CAT-B")
		control := runTUIUXIN(t, []tui.InitWizardResult{wrg}, tuiuxLines(tuiuxIRCodexOpusLow, []string{"\n", "\n"})...)

		require.Len(t, *got.calls, 1)
		assert.Equal(t, 3, strings.Count(got.out, "구성을 바꿀까요? \n"))
		assert.Equal(t, 2, strings.Count(got.out, tuiuxReview+"\n"))
		for _, block := range strings.Split(got.out, "적용할 설정\n")[1:] {
			assert.Contains(t, block, "\n  quality.providers: codex=codex-custom\n")
			assert.Contains(t, block, "\n  quality.presets.codex-custom.efforts: frontend-specialist=low\n")
		}
		preset := composeBindLoad(t, got.dir).Quality.Presets["codex-custom"]
		assert.Equal(t, "opus", preset.Agents["frontend-specialist"])
		assert.Equal(t, "low", preset.Efforts["frontend-specialist"])
		assert.Equal(t, control.npd, got.npd)
		// The metadata survived Back. Generated model and effort still inherit.
		edited := readComposeCodexProfile(t, got.dir, "frontend-specialist")
		assert.Equal(t, config.CodexProfile{}, edited)
		assert.Equal(t, readComposeCodexProfile(t, control.dir, "frontend-specialist"), edited)
		assert.Equal(t, 1, strings.Count(got.out, tuiuxDesignStep))
	})
	t.Run("(b′) CAT-A twice", func(t *testing.T) {
		got := run(t, "CAT-A")
		assert.Equal(t, "low", composeBindLoad(t, got.dir).Quality.Presets["codex-custom"].Efforts["frontend-specialist"])
		assert.Equal(t, config.CodexProfile{}, readComposeCodexProfile(t, got.dir, "frontend-specialist"))
	})
}

// S14 (c), (c′): the stage's menu going back drops the composition; the
// resumed wizard and a fresh stage write only the second entry's answers,
// from the second entry's snapshot.
func TestInitInteractive_S14cMenuBackDropsTheComposition(t *testing.T) {
	wrg := tuiuxWith(tui.QualityRoleGroups, "tdd")
	// First entry: Claude Code, Frontend QA kept, its effort low, the rest kept,
	// 적용, then the menu's 뒤로.
	first := tuiuxLines([]string{"2\n", "2\n", "1\n", "\n", "2\n"}, tuiuxEnters(2), []string{"2\n", "b\n"})
	// Second entry: Codex, Frontend QA on fable, the rest kept, 적용.
	second := tuiuxLines([]string{"2\n", "3\n", "1\n", "2\n"}, tuiuxEnters(3), []string{"2\n", "\n", "\n"})
	run := func(t *testing.T, catalogs ...string) tuiuxRun {
		newTUIUXEnv(t, true, "")
		tuiuxCatalogs(t, catalogs...)
		return runTUIUXIN(t, []tui.InitWizardResult{wrg, wrg}, tuiuxLines(first, second)...)
	}
	t.Run("(c) CAT-A then CAT-B", func(t *testing.T) {
		got := run(t, "CAT-A", "CAT-B")
		newTUIUXEnv(t, true, "")
		tuiuxCatalogs(t, "CAT-B")
		control := runTUIUXIN(t, []tui.InitWizardResult{wrg}, second...)

		require.Len(t, *got.calls, 2)
		assert.Equal(t, wrg, *(*got.calls)[1].Resume)
		// The table drawn after the first entry's 적용 binds the Claude Code
		// column to claude-custom; the second entry's first
		// table is back on balanced. (acceptance.md expects a `*` cell here,
		// which no redrawn table prints: the code fact is the binding header.)
		tables := strings.Split(got.out, "에이전트 모델 구성 ─")
		require.Len(t, tables, 5, "two tables per entry: at the start and after its 적용")
		assert.Contains(t, tables[2], "Claude Code (개별 설정: claude-custom)")
		assert.Regexp(t, `(?m)^프론트엔드 QA\s+frontend-specialist\s+sonnet\s+세션 모델\s+세션 모델`, tables[2])
		// Editing only the frontend effort cannot make the inherited reviewer
		// an explicit alias, even temporarily before the wizard goes back.
		assert.Regexp(t, `(?m)^검증·리뷰\s+reviewer\s+opus\s+세션 모델\s+세션 모델`, tables[2])
		assert.NotContains(t, tables[3], "claude-custom")
		assert.Regexp(t, `(?m)^프론트엔드 QA\s+frontend-specialist\s+sonnet\s+세션 모델\s+세션 모델`, tables[3])
		data, err := os.ReadFile(filepath.Join(got.dir, "autopus.yaml"))
		require.NoError(t, err)
		assert.NotContains(t, string(data), "claude-custom")
		assert.NotContains(t, string(data), "efforts")
		assert.Equal(t, map[string]string{"codex": "codex-custom"}, composeBindLoad(t, got.dir).Quality.Providers)
		block := got.out[strings.Index(got.out, "적용할 설정\n"):strings.Index(got.out, tuiuxReview+"\n")]
		assert.NotContains(t, block, "claude-custom")
		assert.NotContains(t, block, "efforts")
		assert.Contains(t, block, "\n  quality.providers: codex=codex-custom\n")
		assert.Equal(t, control.npd, got.npd)
		analysis := readComposeCodexProfile(t, got.dir, "qa-explorer")
		assert.Equal(t, config.CodexProfile{}, analysis)
		assert.Equal(t, readComposeCodexProfile(t, control.dir, "qa-explorer"), analysis)
	})
	t.Run("(c′) CAT-A twice", func(t *testing.T) {
		got := run(t, "CAT-A")
		assert.Equal(t, map[string]string{"codex": "codex-custom"}, composeBindLoad(t, got.dir).Quality.Providers)
		assert.Equal(t, config.CodexProfile{}, readComposeCodexProfile(t, got.dir, "qa-explorer"))
	})
}
