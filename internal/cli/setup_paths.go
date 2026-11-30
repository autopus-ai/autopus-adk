package cli

func resolveDirFromArgs(args []string) (string, error) {
	if len(args) > 0 { //nolint:revive
		return resolveDir(args[0])
	}
	return resolveDir("")
}

func resolveOutputDir(projectDir, outputDir string) string {
	if outputDir != "" { //nolint:revive
		return outputDir
	}
	return projectDir + "/.autopus/docs"
}

// resolveDirAndJSONMode resolves the optional [dir] argument and the
// --json/--format output mode shared by directory-scoped commands.
func resolveDirAndJSONMode(args []string, jsonOutput bool, format string) (string, bool, error) {
	dir, err := resolveDirFromArgs(args)
	if err != nil {
		return "", false, err
	}
	jsonMode, err := resolveJSONMode(jsonOutput, format)
	if err != nil {
		return "", false, err
	}
	return dir, jsonMode, nil
}
