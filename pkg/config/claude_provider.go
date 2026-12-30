package config

import "slices"

const (
	// ClaudeOrchestraEffort is a suggestion for explicit selections in the
	// interactive model editor. New projects omit both override flags.
	ClaudeOrchestraEffort = "max"

	claudePrintFlag = "--print"

	// ClaudeOutputFormat is the stdout format the shipped Claude orchestra
	// provider asks for: one type=result object whose result is the answer and
	// whose usage and modelUsage carry the call's tokens, which text lacks.
	ClaudeOutputFormat = "json"
	// claudeLegacyOutputFormat is replaced by migration: it carries no usage.
	claudeLegacyOutputFormat = "text"
)

// claudePrintFlags are the print-flag spellings a stored default may carry.
// `-p` is the CLI's own short alias.
var claudePrintFlags = []string{claudePrintFlag, "-p"}

// Only complete, unpinned CLI defaults are eligible for migration. Extra
// arguments, custom timeouts and explicit choices belong to the operator.
var historicalClaudeDefaultModelArgs = [][]string{
	{"--model", "claude-opus-5-5", "--effort", "max"},
	{"--model", "opus", "--effort", "high"},
	{"--model", "opus", "--effort", "max"},
	// v0.50.116-v0.50.133; replaced when Fable became Ultra-only.
	{"--model", "claude-fable-5-1", "--effort", "max"},
}

// DefaultClaudeProviderEntry returns the canonical Claude orchestra provider
// entry: `claude --print` streams a single response to the subprocess backend.
func DefaultClaudeProviderEntry() ProviderEntry {
	return ProviderEntry{
		Binary:     "claude",
		Args:       claudeDefaultArgs(claudePrintFlag),
		Subprocess: SubprocessProvConf{Timeout: ClaudeOrchestraTimeoutSeconds},
	}
}

// ClaudeProviderFormerDefault recognizes a former model argument vector.
// Check ownership of the remaining provider fields before migrating it.
func ClaudeProviderFormerDefault(entry ProviderEntry) (string, bool) {
	if entry.Backend != "" || entry.ModelPolicy == ProviderModelPolicyPinned || entry.Binary != "claude" {
		return "", false
	}
	args := entry.Args
	if len(args) == 0 || !slices.Contains(claudePrintFlags, args[0]) {
		return "", false
	}
	tail := withoutDefaultClaudeOutputFormat(args[1:])
	if !slices.ContainsFunc(historicalClaudeDefaultModelArgs, func(shipped []string) bool {
		return slices.Equal(tail, shipped)
	}) {
		return "", false
	}
	return tail[1], true
}
