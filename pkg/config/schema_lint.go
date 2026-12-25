package config

import (
	"fmt"
	"path"
	"regexp"
	"strings"
)

// LintConf configures the change-stage checks `auto debt check` runs.
type LintConf struct {
	// SafeWriteHelpers are the project's safe write helpers: names shown in
	// the advice, and paths (a file or directory) whose code may write
	// files raw. Without one, and without an `autopus:safe-write-helper`
	// comment in the code, raw writes are not checked.
	SafeWriteHelpers []string `yaml:"safe_write_helpers,omitempty"`
	// SharedComponents are the project's shared UI components, each with
	// the library components a new file may not import around it.
	SharedComponents []SharedComponent `yaml:"shared_components,omitempty"`
}

// SharedComponent is one shared UI component.
type SharedComponent struct {
	// Path is its file or directory, which may import what it wraps.
	Path string `yaml:"path"`
	// Replaces are what it wraps: a module ("@radix-ui/react-dialog"), or
	// one export of a module ("@mui/material#Dialog").
	Replaces []string `yaml:"replaces"`
}

func (l LintConf) validate() error {
	for i, c := range l.SharedComponents {
		p := path.Clean(strings.TrimSpace(c.Path))
		if strings.TrimSpace(c.Path) == "" || path.IsAbs(p) || p == "." || p == ".." || strings.HasPrefix(p, "../") {
			return fmt.Errorf("lint.shared_components[%d].path %q must be a file or directory inside the project", i, c.Path)
		}
		if len(c.Replaces) == 0 {
			return fmt.Errorf("lint.shared_components[%d] (%s) needs replaces: the modules it wraps, such as \"@radix-ui/react-dialog\" or \"@mui/material#Dialog\"", i, c.Path)
		}
		for _, r := range c.Replaces {
			mod, name, named := SplitExport(r)
			if mod == "" || strings.HasPrefix(mod, ".") || named && !jsName.MatchString(name) {
				return fmt.Errorf("lint.shared_components[%d].replaces %q must be a module or module#Export", i, r)
			}
		}
	}
	return nil
}

// SplitExport splits "module#Export". A leading # is part of the module: a
// package's own subpath import ("#internal/toast").
func SplitExport(s string) (module, export string, named bool) {
	if at := strings.LastIndexByte(s, '#'); at > 0 {
		return s[:at], s[at+1:], true
	}
	return s, "", false
}

var jsName = regexp.MustCompile(`^[A-Za-z_$][\w$]*$`)
