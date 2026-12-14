package codex

import (
	"errors"
	"fmt"
	"regexp"

	"github.com/pelletier/go-toml/v2"

	"github.com/insajin/autopus-adk/pkg/adapter"
)

// Reject invalid values that a bracket counter cannot detect. Parser errors
// may contain literal configuration secrets. Only return the location.
func validateCodexSyntax(data []byte) error {
	var doc map[string]any
	if err := toml.Unmarshal(data, &doc); err != nil {
		var loc *toml.DecodeError
		if errors.As(err, &loc) {
			row, col := loc.Position()
			return fmt.Errorf("invalid TOML in %s at line %d, column %d", codexConfigRelPath, row, col)
		}
		return fmt.Errorf("invalid TOML in %s", codexConfigRelPath)
	}
	return nil
}

// Version 0.60.8 overwrote only the opening line of a multiline args
// assignment. Recover only the exact three duplicated arguments it shipped.
// Require both the recorded bytes and the original command, with no comment
// or additional token inside the discarded suffix. The update transaction
// snapshots the damaged bytes on disk before writing the prepared mapping.
var duplicateContextArgs = regexp.MustCompile(
	`(?m)^\[mcp_servers\.context7\]\r?\ncommand = "npx"\r?\n` +
		`args = \["-y", "--prefix=/", "@upstash/context7-mcp@4\.5\.1"\]` +
		`([ \t]*\r?\n[ \t]*"-y",[ \t]*\r?\n[ \t]*"--prefix=/",[ \t]*\r?\n[ \t]*"@upstash/context7-mcp@4\.5\.1",?[ \t]*\r?\n[ \t]*\])[ \t]*\r?$`)

func repairCodexConfig(data []byte, manifest *adapter.Manifest) []byte {
	entry, ok := codexManifestConfigEntry(manifest)
	if !ok || manifest.Platform != adapterName || manifest.Generator != "0.60.8" ||
		entry.Policy != adapter.OverwriteMerge || entry.Checksum != checksum(string(data)) {
		return data
	}
	hit := duplicateContextArgs.FindSubmatchIndex(data)
	if hit == nil || validateCodexSyntax(data) == nil {
		return data
	}
	candidate := append(data[:hit[2]:hit[2]], data[hit[3]:]...)
	if validateCodexSyntax(candidate) != nil {
		return data
	}
	return candidate
}

// A custom Context7 launch belongs to the user, including its argument
// order. Only manage the stock launch and its historical unpinned form.
// Preserve remote servers as a unit; adding a command would conflict with URL.
func customContext7(content string) bool {
	var doc map[string]any
	if toml.Unmarshal([]byte(content), &doc) != nil {
		return false
	}
	servers, _ := doc["mcp_servers"].(map[string]any)
	server, ok := servers["context7"].(map[string]any)
	if !ok {
		return false
	}
	if _, remote := server["url"]; remote || server["command"] != "npx" {
		return true
	}
	if _, present := server["args"]; !present {
		return false
	}
	args, _ := server["args"].([]any)
	if len(args) == 2 && args[0] == "-y" && args[1] == "@upstash/context7-mcp@latest" {
		return false
	}
	return !(len(args) == 3 && args[0] == "-y" && args[1] == "--prefix=/" && args[2] == "@upstash/context7-mcp@4.5.1")
}
