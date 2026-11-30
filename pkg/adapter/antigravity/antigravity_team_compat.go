package antigravity

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/insajin/autopus-adk/pkg/adapter"
)

// sanitizeUnsupportedClaudeTeamMappings is the final Antigravity platform
// boundary. Shared prose can describe orchestration semantics, but generated
// Antigravity files must never expose callable Claude team primitives or a
// dangling reference to a team skill that is not compiled for this platform.
func sanitizeUnsupportedClaudeTeamMappings(files []adapter.FileMapping) []adapter.FileMapping {
	return adapter.RewriteMappings(files, func(file adapter.FileMapping, body string) string {
		if filepath.ToSlash(file.TargetPath) == ".gemini/settings.json" {
			return dedupeAntigravitySettingsPermissions(body)
		}
		return sanitizeUnsupportedClaudeTeamSurface(body)
	})
}

func sanitizeUnsupportedClaudeTeamSurface(body string) string {
	return adapter.UnsupportedClaudeTeamSurface(body)
}

func dedupeAntigravitySettingsPermissions(body string) string {
	var settings map[string]any
	if err := json.Unmarshal([]byte(body), &settings); err != nil {
		return body
	}
	permissions, ok := settings["permissions"].(map[string]any)
	if !ok {
		return body
	}
	for _, key := range []string{"allow", "deny"} {
		values, ok := permissions[key].([]any)
		if !ok {
			continue
		}
		seen := make(map[string]bool, len(values))
		deduped := make([]any, 0, len(values))
		for _, value := range values {
			text, isString := value.(string)
			if isString && seen[text] {
				continue
			}
			if isString {
				seen[text] = true
			}
			deduped = append(deduped, value)
		}
		permissions[key] = deduped
	}
	out, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return body
	}
	return string(out) + "\n"
}

func rewriteSanitizedAntigravityMappings(root string, files []adapter.FileMapping) ([]adapter.FileMapping, error) {
	files = sanitizeUnsupportedClaudeTeamMappings(files)
	for _, file := range files {
		path := filepath.Join(root, file.TargetPath)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return nil, fmt.Errorf("sanitized Antigravity directory creation failed %s: %w", filepath.Dir(path), err)
		}
		if err := os.WriteFile(path, file.Content, antigravityFileMode(file.TargetPath)); err != nil {
			return nil, fmt.Errorf("sanitized Antigravity surface write failed %s: %w", file.TargetPath, err)
		}
	}
	return files, nil
}
