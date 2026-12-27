package verifygate

import (
	"os"
	"path/filepath"

	"github.com/insajin/autopus-adk/pkg/qa/testscenario"
)

// qaStep selects a local subset only when all affected paths are mapped.
// Missing or ambiguous coverage keeps the full regression run.
// It is planned only when another step was: those are what a source change
// asks for, and an edited README or scenario file is not a product change.
// Exit 2, a case that could not run, does not block: it is the case's or the
// machine's problem, not the change's.
func qaStep(root string, changed []string, local bool) (Step, bool) {
	files, err := testscenario.ActiveFiles(root)
	var mappings [][]string
	mapped, invalid := false, err != nil
	for _, file := range files {
		doc, err := testscenario.LoadFile(filepath.Join(root, file))
		if err != nil {
			invalid = true
			continue
		}
		for _, c := range doc.Cases {
			if c.Automation.Type != testscenario.AutomationExec || c.Automation.Exec == nil {
				continue
			}
			mappings = append(mappings, c.Paths)
			mapped = mapped || len(c.Paths) > 0
		}
	}
	if len(mappings) == 0 && !invalid {
		return Step{}, false
	}
	mode := "--all"
	if local && mapped && !invalid && selectQA(root, changed, mappings).Include != nil {
		mode = "--changed"
	}
	return Step{
		Name:            "qa exec " + mode,
		Argv:            []string{autoProgram(), "qa", "exec", mode, "--project-dir", root},
		Dir:             root,
		UnavailableExit: []int{2},
	}, true
}

// autoProgram is the running auto binary, which knows `qa exec --all`; an
// older auto earlier on PATH may not. A test binary falls back to the name.
func autoProgram() string {
	if self, err := os.Executable(); err == nil && filepath.Base(self) == "auto" {
		return self
	}
	return "auto"
}
