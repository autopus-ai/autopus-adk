package codex

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/insajin/autopus-adk/pkg/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGenerateAndUpdate_PreserveTrailingCommentTableHeaders(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	configPath := filepath.Join(dir, codexConfigRelPath)
	require.NoError(t, os.MkdirAll(filepath.Dir(configPath), 0o755))
	existing := `[features] # keep feature note
goals = false
custom_feature = true

[plugins."user#local"] # keep quoted hash note
enabled = false
`
	require.NoError(t, os.WriteFile(configPath, []byte(existing), 0o644))

	adapter := NewWithRoot(dir)
	cfg := config.DefaultFullConfig("table-comment-project")
	operations := []struct {
		name string
		run  func(context.Context, *config.HarnessConfig) error
	}{
		{
			name: "Generate",
			run: func(ctx context.Context, cfg *config.HarnessConfig) error {
				_, err := adapter.Generate(ctx, cfg)
				return err
			},
		},
		{
			name: "Update",
			run: func(ctx context.Context, cfg *config.HarnessConfig) error {
				_, err := adapter.Update(ctx, cfg)
				return err
			},
		},
	}

	for _, operation := range operations {
		t.Run(operation.name, func(t *testing.T) {
			require.NoError(t, operation.run(context.Background(), cfg))
			body, err := os.ReadFile(configPath)
			require.NoError(t, err)
			content := string(body)
			assert.Equal(t, 1, strings.Count(content, "[features] # keep feature note"))
			assert.Equal(t, 1, strings.Count(content, `[plugins."user#local"] # keep quoted hash note`))
			assert.Contains(t, content, "goals = true")
			assert.Contains(t, content, "custom_feature = true")
			assert.Contains(t, content, "enabled = false")
		})
	}
}

func TestValidateCodexTOMLStructure_TableHeaderCommentsFailClosed(t *testing.T) {
	t.Parallel()

	valid := []string{
		"[features] # note\ngoals = true\n",
		"[plugins.\"user#local\"] # note\nenabled = true\n",
		"[[agents]] # note\nname = \"worker\"\n",
	}
	for _, content := range valid {
		require.NoError(t, validateCodexTOMLStructure(content))
	}

	invalid := []string{
		"[features] trailing # note\ngoals = true\n",
		"[features # note]\ngoals = true\n",
		"[features]] # note\ngoals = true\n",
		"[features] \"quoted # suffix\"\ngoals = true\n",
	}
	for _, content := range invalid {
		assert.Error(t, validateCodexTOMLStructure(content))
	}
}

func TestManagedMultilineArgsRoundTrip(t *testing.T) {
	t.Parallel()
	const other = "[mcp_servers.local]\nargs = [\n    \"-l\",\n    \"a=b#c\",\n]\n"
	const existing = `[mcp_servers.context7]
command = "npx"
args = [ # opening note
    "-y",
    # prefix note
    '@upstash/context7-mcp@latest',
    # operator note
] # closing note
enabled = true
` + other
	const rendered = `[mcp_servers.context7]
command = "npx"
args = ["-y", "--prefix=/", "new"]
`
	merged, err := mergeCodexConfig(existing, rendered)
	require.NoError(t, err)
	require.NoError(t, validateCodexTOMLStructure(merged))
	assert.Contains(t, merged, rendered)
	again, err := mergeCodexConfig(merged, rendered)
	require.NoError(t, err)
	assert.Equal(t, merged, again)
	cleaned := removeAutopusCodexConfig(existing)
	require.NoError(t, validateCodexTOMLStructure(cleaned))
	for _, got := range []string{merged, cleaned} {
		assert.Contains(t, got, other)
		assert.Contains(t, got, "enabled = true")
		assert.NotContains(t, got, "@upstash/context7-mcp@latest")
		for _, comment := range []string{"# opening note", "# prefix note", "# operator note", "# closing note"} {
			assert.Equal(t, 1, strings.Count(got, comment))
		}
	}
}

func TestCodexConfigMultilineRenderAndUserValues(t *testing.T) {
	t.Parallel()
	const user = "notes = \"\"\"\n[mcp_servers.context7]\nargs = ['untouched']\n\"\"\"\n"
	const rendered = "[mcp_servers.context7]\ncommand = \"npx\"\nargs = [\n    \"-y\",\n    \"--prefix=/\",\n    \"@upstash/context7-mcp@4.5.1\",\n]\n"
	got, err := mergeCodexConfig(user, rendered)
	require.NoError(t, err)
	assert.Contains(t, got, user)
	assert.Contains(t, got, rendered)
	require.NoError(t, validateCodexTOMLStructure(got))
	assert.Equal(t, user, removeAutopusCodexConfig(got))
}

func TestCodexMergeRefusesBrokenRender(t *testing.T) {
	t.Parallel()
	for _, current := range []string{"", "[features]\nhooks = true\n"} {
		_, err := mergeCodexConfig(current, "[mcp_servers.context7]\nargs = [\n")
		require.Error(t, err)
	}
}

func TestContext7UserLaunchSurvivesUpdateAndClean(t *testing.T) {
	t.Parallel()
	const stock = `[mcp_servers.context7]
command = "npx"
args = ["-y", "--prefix=/", "@upstash/context7-mcp@4.5.1"]
`
	for _, opts := range []string{
		"command = \"npx\"\nargs = [\n  \"-y\",\n  \"@upstash/context7-mcp@4.5.1\",\n  \"--transport\", \"stdio\", # keep\n]\n",
		"url = \"https://context.example.invalid/mcp\"\n",
		"command = \"custom\"\nargs = [\"a#]b\"]\n",
	} {
		input := "[mcp_servers.context7]\n" + opts
		got, err := mergeCodexConfig(input, stock)
		require.NoError(t, err)
		assert.Equal(t, input, got)
		assert.Equal(t, input, removeAutopusCodexConfig(got))
	}
}
