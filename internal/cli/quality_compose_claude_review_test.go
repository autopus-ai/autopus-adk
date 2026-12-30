package cli

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/insajin/autopus-adk/pkg/config"
)

const claudeReviewLineDefault = "리뷰 provider claude 모델 = CLI 사용자 설정"

var claudeFormerDefaultArgs = []string{"--print", "--model", "claude-fable-5-1", "--effort", "max"}

func withClaudeArgs(cfg *config.HarnessConfig, args []string) *config.HarnessConfig {
	entry := cfg.Orchestra.Providers["claude"]
	entry.Args = append([]string(nil), args...)
	cfg.Orchestra.Providers["claude"] = entry
	return cfg
}

func TestClaudeReviewModelLine_NamesTheSeparateReviewModel(t *testing.T) {
	t.Parallel()
	text := composeTextFor("ko")
	disabled := config.DefaultFullConfig("p")
	disabled.Orchestra.Enabled = false
	routed := config.DefaultFullConfig("p")
	routed.Orchestra.Providers["claude"] = config.ProviderEntry{Backend: config.ProviderBackendOMP, Model: "anthropic/opus"}

	tests := []struct {
		name string
		cfg  *config.HarnessConfig
		want string
	}{
		{"default uses the CLI", config.DefaultFullConfig("p"), claudeReviewLineDefault},
		{"explicit Fable", withClaudeArgs(config.DefaultFullConfig("p"), claudeFormerDefaultArgs), "리뷰 provider claude 모델 = claude-fable-5-1"},
		{"explicit Opus", withClaudeArgs(config.DefaultFullConfig("p"), []string{"--print", "--model", "opus"}), "리뷰 provider claude 모델 = opus"},
		{"model-less print", withClaudeArgs(config.DefaultFullConfig("p"), []string{"--print"}), claudeReviewLineDefault},
		{"orchestra off has no review provider", disabled, ""},
		{"backend-routed provider has no CLI model", routed, ""},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.want, claudeReviewModelLine("", tt.cfg, text))
		})
	}
}

func TestUpdate_ExplicitClaudeReviewProviderRemainsIndependent(t *testing.T) {
	newComposeUpdateRun(t, false, "")
	dir, cfg := composeSessionProject(t, "D")
	require.NoError(t, config.Save(dir, withClaudeArgs(cfg, claudeFormerDefaultArgs)))
	out, err := runComposeUpdate(t, driverFailingReader{t}, "--dir", dir, "--yes")
	require.NoError(t, err, out)
	updated, err := config.Load(dir)
	require.NoError(t, err)
	assert.Equal(t, []string{"--print", "--model", "claude-fable-5-1", "--effort", "max", "--output-format", "json"}, updated.Orchestra.Providers["claude"].Args)
}

// An interactive update draws the review model line under the table.
func TestUpdateCompose_InteractiveTableNamesTheClaudeReviewModel(t *testing.T) {
	newComposeUpdateRun(t, true, "")
	dir, cfg := composeSessionProject(t, "D")
	require.NoError(t, config.Save(dir, cfg))

	out, err := runComposeUpdate(t, reaEnter(strings.NewReader("\n")), "--dir", dir)

	require.NoError(t, err, out)
	assert.Contains(t, out, "에이전트 모델 구성")
	assert.Equal(t, 1, strings.Count(out, claudeReviewLineDefault+"\n"), out)
}

func TestQualityShow_NamesTheConfiguredClaudeReviewModel(t *testing.T) {
	originalLanguage := composeLanguage
	t.Cleanup(func() { composeLanguage = originalLanguage })
	composeLanguage = func() string { return "ko" }

	for name, tc := range map[string]struct {
		cfg  *config.HarnessConfig
		want string
	}{
		"default":      {config.DefaultFullConfig("p"), claudeReviewLineDefault},
		"former fable": {withClaudeArgs(config.DefaultFullConfig("p"), claudeFormerDefaultArgs), "리뷰 provider claude 모델 = claude-fable-5-1"},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			require.NoError(t, config.Save(dir, tc.cfg))
			root := NewRootCmd()
			buf := &bytes.Buffer{}
			root.SetOut(buf)
			root.SetErr(buf)
			root.SetArgs([]string{"--config", filepath.Join(dir, "autopus.yaml"), "quality", "show"})

			require.NoError(t, root.Execute())
			assert.Contains(t, buf.String(), "quality.effective.claude = ")
			assert.Equal(t, 1, strings.Count(buf.String(), tc.want+"\n"), buf.String())
		})
	}
}

// A model the file takes from the environment is never shown, as in the
// review tab (REQ-RVM-26): the line names nothing rather than the value.
func TestQualityShow_ClaudeReviewLineNeverShowsAnEnvironmentValue(t *testing.T) {
	t.Setenv("REVIEW_MODEL", "rvm-sentinel-7f3a9c")
	dir := writeReviewRL(t)
	replaceReviewFile(t, dir, "--model, claude-opus-5-5,", `--model, "${REVIEW_MODEL}",`)

	root := NewRootCmd()
	buf := &bytes.Buffer{}
	root.SetOut(buf)
	root.SetErr(buf)
	root.SetArgs([]string{"--config", filepath.Join(dir, "autopus.yaml"), "quality", "show"})

	require.NoError(t, root.Execute())
	assert.NotContains(t, buf.String(), "rvm-sentinel-7f3a9c")
	assert.NotContains(t, buf.String(), "claude review provider model")
	assert.NotContains(t, buf.String(), "리뷰 provider claude 모델")
}
