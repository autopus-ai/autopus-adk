package cli

import (
	"os"
	"path/filepath"
)

// useRealWorkingDir makes os.Getwd return the real path of the working
// directory. A shell that cd'd through a symlink keeps the symlinked path in
// $PWD, and os.Getwd returns $PWD whenever it names the current directory.
// The config loader refuses a project directory that is itself a symlink
// (a planted link must not redirect reads and writes), so every command that
// takes its project from the working directory used to report the project
// as missing there, while the same directory worked by its real path. The
// process is already inside the real directory, so naming it by that path
// crosses no link; an explicit --dir symlink is still refused.
//
// Unix only in effect: on Windows os.Getwd asks the system and ignores
// $PWD, so setting it changes nothing there.
func useRealWorkingDir() {
	if os.Getenv("PWD") == "" {
		return // os.Getwd asks the kernel, which already gives the real path
	}
	wd, err := os.Getwd()
	if err != nil {
		return
	}
	resolved, err := filepath.EvalSymlinks(wd)
	if err != nil || resolved == wd {
		return
	}
	_ = os.Setenv("PWD", resolved)
}
