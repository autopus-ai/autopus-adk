package cli_test

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Exercise both workspace preflight and the real write. A successful exit
// alone did not catch the orphan array elements emitted by 0.60.8.
func TestUpdateCmd_WorkspaceCodexMultiline(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	const header = "model_reasoning_summary = \"auto\"\nmodel_verbosity = \"medium\"\n\n[mcp_servers.context7]\ncommand = \"npx\"\n"
	const tail = "    \"-y\",\n    \"--prefix=/\",\n    \"@upstash/context7-mcp@4.5.1\",\n]\n"
	const user = "[mcp_servers.mine]\ncommand = \"mine\"\nargs = [\n  \"one#]\",\n  \"two\",\n]\n"
	const broken = header + "args = [\"-y\", \"--prefix=/\", \"@upstash/context7-mcp@4.5.1\"]\n" + tail + user
	for _, tc := range []struct {
		name, input, generator string
		ok                     bool
	}{
		{"valid", header + "args = [\n" + tail + user, "", true},
		{"damaged", broken, "0.60.8", true},
		{"unknown", broken, "", false},
		{"edited since update", broken + "# user edit\n", "0.60.8", false},
		{"different generator", broken, "0.60.7", false},
		{"not identical", strings.Replace(broken, "    \"-y\",", "    \"different\",", 1), "0.60.8", false},
		// Valid TOML that cannot be extended with a context7 subtable.
		{"conflicting output", "mcp_servers = {}\n", "", false},
		{"conflicting repair", "features = {}\n" + broken, "0.60.8", false},
		{"invalid syntax", user + "secret = accidentally_unquoted\n", "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			child := filepath.Join(root, "desktop")
			for _, dir := range []string{root, child} {
				makeWorkspaceRepo(t, dir)
				writeWorkspaceHarnessConfig(t, dir, filepath.Base(dir))
			}
			file := filepath.Join(child, ".codex", "config.toml")
			require.NoError(t, os.MkdirAll(filepath.Dir(file), 0700))
			require.NoError(t, os.WriteFile(file, []byte(tc.input), 0600))
			if tc.generator != "" {
				manifest := fmt.Sprintf(`{"version":"1.0.0","generator":%q,"platform":"codex","files":{".codex/config.toml":{"checksum":"%x","policy":"merge"}}}`, tc.generator, sha256.Sum256([]byte(strings.TrimSuffix(tc.input, "# user edit\n"))))
				require.NoError(t, os.MkdirAll(filepath.Join(child, ".autopus"), 0700))
				require.NoError(t, os.WriteFile(filepath.Join(child, ".autopus", "codex-manifest.json"), []byte(manifest), 0600))
			}
			run := func(preview bool) error {
				var out bytes.Buffer
				cmd := newTestRootCmd()
				cmd.SetOut(&out)
				cmd.SetErr(&out)
				args := []string{"update", "--dir", root, "--workspace", "--yes"}
				if preview {
					args = append(args, "--plan")
				}
				cmd.SetArgs(args)
				return cmd.Execute()
			}
			read := func() string {
				data, err := os.ReadFile(file)
				require.NoError(t, err)
				return string(data)
			}
			previewErr := run(true)
			if tc.ok {
				require.NoError(t, previewErr)
			} else {
				assert.Error(t, previewErr)
			}
			assert.Equal(t, tc.input, read())
			err := run(false)
			if !tc.ok {
				require.Error(t, err)
				assert.NotContains(t, err.Error(), "accidentally_unquoted")
				assert.Equal(t, tc.input, read())
				assert.NoFileExists(t, filepath.Join(root, ".codex", "config.toml"))
				return
			}
			require.NoError(t, err)
			assert.FileExists(t, filepath.Join(root, ".codex", "config.toml"))
			first := read()
			assert.Contains(t, first, user)
			assert.NotContains(t, first, "]\n    \"-y\",")
			if tc.generator != "" {
				backups, err := filepath.Glob(filepath.Join(child, ".autopus", "backup", "*", "transaction", "codex", ".codex", "config.toml"))
				require.NoError(t, err)
				require.NotEmpty(t, backups)
				original, err := os.ReadFile(backups[0])
				require.NoError(t, err)
				assert.Equal(t, tc.input, string(original))
			}
			require.NoError(t, run(false))
			assert.Equal(t, first, read())
		})
	}
}
