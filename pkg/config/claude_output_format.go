package config

import "slices"

// Let the CLI read the operator's model and effort settings.
func claudeDefaultArgs(printFlag string) []string {
	return []string{printFlag, OutputFormatFlag, ClaudeOutputFormat}
}

// withoutDefaultClaudeOutputFormat drops a trailing `--output-format json`
// pair, the one piece migration adds, so a historical model tail is still
// recognised after the output format was appended to it.
func withoutDefaultClaudeOutputFormat(tail []string) []string {
	n := len(tail)
	if n >= 2 && tail[n-2] == OutputFormatFlag && tail[n-1] == ClaudeOutputFormat {
		return tail[:n-2]
	}
	return tail
}

// migrateClaudeOutputFormat keeps the JSON result envelope while retiring
// the exact ADK-shipped model arguments. Preserve user models and effort.
// A backend-routed entry has no argv, a wrapper binary owns its own flag
// contract, and an argv without a print flag is not a headless call.
func migrateClaudeOutputFormat(entry ProviderEntry) (ProviderEntry, bool) {
	if entry.Backend != "" || entry.Binary != "claude" ||
		!slices.ContainsFunc(entry.Args, func(arg string) bool { return slices.Contains(claudePrintFlags, arg) }) {
		return entry, false
	}
	// Only the last shipped exact provider tuple carries enough ownership
	// evidence. Older aliases and Fable may be hand-written choices.
	if model, former := ClaudeProviderFormerDefault(entry); former && model == "claude-opus-5-5" &&
		entry.ModelPolicy == "" && entry.Model == "" && !entry.PromptViaArgs && len(entry.Tools) == 0 &&
		(entry.Subprocess == (SubprocessProvConf{}) ||
			entry.Subprocess == (SubprocessProvConf{Timeout: ClaudeOrchestraTimeoutSeconds})) {
		entry.Args = claudeDefaultArgs(entry.Args[0])
		return entry, true
	}
	args, changed := withOutputFormat(entry.Args, ClaudeOutputFormat, claudeLegacyOutputFormat)
	entry.Args = args
	return entry, changed
}
