package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/insajin/autopus-adk/pkg/config"
	"github.com/insajin/autopus-adk/pkg/harnessfb"
)

func reviewerFile(t *testing.T, dir, model, effort string) {
	t.Helper()
	p := filepath.Join(dir, claudeReviewers)
	require.NoError(t, os.MkdirAll(filepath.Dir(p), 0o755))
	require.NoError(t, os.WriteFile(p, []byte("---\nname: reviewer\nmodel: "+model+"\neffort: "+effort+"\n---\nbody model: haiku\n"), 0o644))
}

// AC-5: doctor shows each reviewer's model as configured and flags a Claude
// reviewer definition that still overrides its session.
func TestReviewerModels_ShownAndFlagged(t *testing.T) {
	dir := t.TempDir()
	cfg, err := config.LoadPreview(dir)
	require.NoError(t, err)
	cfg.Orchestra.Providers = map[string]config.ProviderEntry{"claude": {Binary: "claude", Args: []string{"-p", "--model", "claude-x-1", "--effort", "high"}}}
	wantModel, wantEffort := cfg.Quality.ClaudeReviewerProfile()
	require.NotEmpty(t, wantModel)

	reviewerFile(t, dir, wantModel, wantEffort)
	var out bytes.Buffer
	renderReviewerModelsText(&out, dir, cfg)
	assert.Contains(t, out.String(), "claude-code .claude/agents/autopus/reviewer.md: "+wantModel)
	assert.Contains(t, out.String(), "orchestra provider claude: claude-x-1 (high)")
	assert.NotContains(t, out.String(), "differs from the managed reviewer setting")

	reviewerFile(t, dir, "some-other-model", wantEffort)
	out.Reset()
	renderReviewerModelsText(&out, dir, cfg)
	assert.Contains(t, out.String(), "reviewer.md: some-other-model")
	assert.Contains(t, out.String(), "differs from the managed reviewer setting "+wantModel)
}

// AC-5: the Stop hook's review round names the model the review ran on,
// or the model the reviewer agent is set to when no review ran yet.
func TestReviewModelNote(t *testing.T) {
	dir := t.TempDir()
	assert.Empty(t, reviewModelNote(reviewFirst, harnessfb.ReviewState{}, dir), "nothing configured, nothing said")
	reviewerFile(t, dir, "inherit", "")
	assert.Contains(t, reviewModelNote(reviewFirst, harnessfb.ReviewState{}, dir), "inherits the session model")
	reviewerFile(t, dir, "opus", "max")
	assert.Contains(t, reviewModelNote(reviewFirst, harnessfb.ReviewState{}, dir), "set to run on opus, effort max")
	note := reviewModelNote(reviewSettled, harnessfb.ReviewState{Known: true, Reviews: 1, Model: "claude-opus-5-5"}, dir)
	assert.Contains(t, note, "The review of this change ran on claude-opus-5-5")
}
