package projctx

import (
	"encoding/json"
	"path"
	"strings"
)

// Scripts are a package.json's scripts, with the line each is declared on.
type Scripts struct {
	File  string
	text  map[string]string
	lines map[string]int
}

// lifecycleScripts are the scripts npm runs by name without `run`.
var lifecycleScripts = map[string]bool{"test": true, "start": true, "stop": true, "restart": true}

// scriptNames are the package scripts a shell line runs. npm runs a script
// only through `run`/`run-script` or a lifecycle name (`npm ci` installs);
// bun only through `run` (`bun test` is its own runner); pnpm and yarn
// also run a script by its bare name.
func (s *Scripts) scriptNames(text string) []string {
	words := shellWords(text)
	var out []string
	for i := 0; i+1 < len(words); i++ {
		tool, next := words[i], words[i+1]
		name := ""
		switch {
		case (tool == "npm" || tool == "pnpm" || tool == "yarn" || tool == "bun") && (next == "run" || next == "run-script"):
			if i+2 < len(words) {
				name = words[i+2]
			}
		case tool == "npm" && lifecycleScripts[next]:
			name = next
		case tool == "pnpm" || tool == "yarn":
			name = next
		}
		if _, ok := s.text[name]; ok {
			out = append(out, name)
		}
	}
	return out
}

// scriptsAt reads dir's package.json (cached); nil without scripts.
func (r *Repo) scriptsAt(dir string) *Scripts {
	if s, ok := r.scripts[dir]; ok {
		return s
	}
	file := path.Join(dir, "package.json")
	var s *Scripts
	if text, ok := r.Read(file); ok {
		var pkg struct {
			Scripts map[string]string `json:"scripts"`
		}
		if json.Unmarshal([]byte(text), &pkg) == nil && len(pkg.Scripts) > 0 {
			s = &Scripts{File: file, text: pkg.Scripts, lines: map[string]int{}}
			for i, line := range strings.Split(text, "\n") {
				for name := range pkg.Scripts {
					if _, done := s.lines[name]; !done && strings.Contains(line, `"`+name+`":`) {
						s.lines[name] = i + 1
					}
				}
			}
		}
	}
	r.scripts[dir] = s
	return s
}

// calls are the script lines a shell line runs through the package
// manager, scripts that call other scripts followed a few levels deep.
func (s *Scripts) calls(text string) []numberedLine {
	if s == nil {
		return nil
	}
	var out []numberedLine
	seen := map[string]bool{}
	var follow func(string, int)
	follow = func(text string, depth int) {
		for _, name := range s.scriptNames(text) {
			if seen[name] || depth > 4 {
				continue
			}
			seen[name] = true
			for _, part := range strings.Split(s.text[name], "&&") {
				out = append(out, numberedLine{s.lines[name], strings.TrimSpace(part)})
			}
			follow(s.text[name], depth+1)
		}
	}
	follow(text, 0)
	return out
}

// makefileAt reads dir's Makefile (cached); nil without one.
func (r *Repo) makefileAt(dir string) *Makefile {
	if m, ok := r.makes[dir]; ok {
		return m
	}
	file := path.Join(dir, "Makefile")
	var m *Makefile
	if text, ok := r.Read(file); ok {
		m = parseMakefile(file, text)
	}
	r.makes[dir] = m
	return m
}

// commands are the shell lines CI runs, with the Makefile targets, package
// scripts and repository shell scripts they call expanded (one level),
// each in the directory it runs in.
func (r *Repo) commands() []Command {
	var out []Command
	for _, run := range r.CI.Runs {
		base := Command{Loc: run.Loc, Job: run.Job, Text: run.Text, Optional: run.Optional, Gating: run.Gating}
		out = append(out, base)
		via := run.Loc
		add := func(file string, lines []numberedLine) {
			for _, l := range lines {
				c := base
				c.Loc, c.Via, c.Text = Loc{file, l.line}, &via, l.text
				out = append(out, c)
			}
		}
		dir := run.Dir
		if dir == "" {
			dir = "."
		}
		for _, call := range makeCalls(run.Text) {
			if m := r.makefileAt(path.Join(dir, call.dir)); m != nil {
				seen := map[string]bool{}
				for _, t := range call.targets {
					add(m.File, m.targetLines(t, seen))
				}
			}
		}
		if s := r.scriptsAt(dir); s != nil {
			add(s.File, s.calls(run.Text))
		}
		for _, p := range r.shellScripts(run.Text, dir) {
			add(p, r.scriptLines(p))
		}
	}
	return out
}
