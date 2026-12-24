package testgate

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
)

var (
	nodeDirFlags = []string{"--prefix", "-C", "--dir", "--cwd"}
	nodeSelect   = []string{"--filter", "-F", "-w", "--workspace", "-r", "--recursive", "--workspaces", "-ws"}
	// builtins are package-manager subcommands that are never a script.
	builtins = []string{"install", "i", "ci", "add", "remove", "update", "publish", "link", "audit", "config", "cache",
		"create", "init", "why", "ls", "list", "outdated", "store", "version", "pack"}
)

// nodeRun follows npm, pnpm, yarn and bun to the test runner a package
// script or the manager itself starts.
func (w *walker) nodeRun(manager string, args []string) {
	in := *w
	var sub string
	i := 0
	for ; i < len(args) && sub == ""; i++ {
		a := args[i]
		name, value, used := option(a, at(args, i+1), append(nodeDirFlags[:len(nodeDirFlags):len(nodeDirFlags)], nodeSelect[:4]...))
		switch {
		case slices.Contains(nodeSelect, name):
			return // one workspace of several: not followed
		case slices.Contains(nodeDirFlags, name):
			in.dir = w.path(value)
			if used {
				i++
			}
		case !strings.HasPrefix(a, "-"):
			sub = a
		}
	}
	rest := args[i:]
	switch sub {
	case "", "workspace", "workspaces":
		return
	case "run", "run-script":
		if sub, rest = firstArg(rest); sub == "" {
			return
		}
	case "exec", "dlx", "x":
		if tool, toolArgs := firstArg(rest); tool != "" {
			in.command(append([]string{tool}, toolArgs...))
		}
		return
	case "t":
		sub = "test"
	case "test":
		if manager == "bun" {
			return // bun's own runner, not the package script
		}
	}
	if slices.Contains(builtins, sub) || in.dir == "" {
		return
	}
	script, ok := packageScript(in.dir, sub)
	if !ok {
		if manager != "npm" {
			in.command(append([]string{sub}, rest...)) // pnpm vitest, yarn jest
		}
		return
	}
	if sep := slices.Index(rest, "--"); sep >= 0 {
		rest = append(rest[:sep:sep], rest[sep+1:]...)
	} else if manager == "npm" {
		// Without --, npm keeps the options and passes the operands on.
		rest = slices.DeleteFunc(slices.Clone(rest), func(a string) bool { return strings.HasPrefix(a, "-") })
	}
	for _, a := range rest {
		script += " '" + strings.ReplaceAll(a, "'", `'\''`) + "'"
	}
	in.nested(func(n *walker) {
		before := len(n.out.Runs)
		n.line(script)
		for k := before; k < len(n.out.Runs); k++ {
			n.out.Runs[k].Match = display(append([]string{manager}, args...)...)
		}
	})
}

func packageScript(dir, name string) (string, bool) {
	data, ok := readScript(filepath.Join(dir, "package.json"))
	if !ok {
		return "", false
	}
	var pkg struct {
		Scripts map[string]string `json:"scripts"`
	}
	if json.Unmarshal([]byte(data), &pkg) != nil {
		return "", false
	}
	script, ok := pkg.Scripts[name]
	return script, ok
}

var nodeToolValued = []string{"-c", "--config", "-t", "--testNamePattern", "--project", "--root", "--dir", "--reporter",
	"--pool", "--maxWorkers", "--minWorkers", "--testTimeout", "--environment", "--outputFile", "--retry", "--bail",
	"-g", "--grep", "--grep-invert", "--workers", "-j", "--retries", "--timeout", "--output", "-w", "--testPathPattern",
	"--testPathPatterns", "--selectProjects", "--changedSince"}

// nodeTool reads a vitest, jest or playwright invocation.
func (w *walker) nodeTool(tool string, args []string) {
	r := Run{Tool: tool, Match: display(append([]string{tool}, args...)...), Dir: w.dir}
	operands := 0
	for i := 0; i < len(args); i++ {
		a := args[i]
		if !strings.HasPrefix(a, "-") {
			if operands++; operands == 1 {
				switch {
				case tool == "vitest" && (a == "run" || a == "watch" || a == "dev"), tool == "playwright" && a == "test":
					continue
				case tool == "vitest" && (a == "list" || a == "bench" || a == "init"), tool == "playwright":
					return
				}
			}
			r.Filtered = true
			continue
		}
		name, value, used := option(a, at(args, i+1), nodeToolValued)
		if used {
			i++
		}
		switch name {
		case "--version", "-h", "--help", "--list", "--listTests", "--showConfig":
			return
		case "-t", "--testNamePattern", "-g", "--grep", "--grep-invert", "--changed", "--related", "--findRelatedTests",
			"-o", "--onlyChanged", "--onlyFailures", "-f", "--last-failed", "--only-changed", "--testPathPattern",
			"--testPathPatterns", "--runTestsByPath", "--changedSince":
			r.Filtered = true
		case "-c", "--config", "--project", "--root", "--dir", "--selectProjects":
			r.Variant = append(r.Variant, name+"="+value)
		case "-u", "--update", "--updateSnapshot", "--update-snapshots", "--coverage", "--ui", "--headed", "--debug":
			r.Special = true
		}
	}
	if tool != "playwright" || operands > 0 {
		w.add(r)
	}
}
