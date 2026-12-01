package projctx

import (
	"encoding/json"
	"regexp"
	"strings"
)

// Scripts are a root package.json's scripts, with the line each is
// declared on.
type Scripts struct {
	File  string
	text  map[string]string
	lines map[string]int
}

var scriptCall = regexp.MustCompile(`\b(?:npm|pnpm|yarn|bun)\s+(?:run(?:-script)?\s+)?([A-Za-z0-9:_.\-]+)`)

// loadScripts reads package.json at the root; nil without one.
func (r *Repo) loadScripts() *Scripts {
	text, ok := r.Read("package.json")
	if !ok {
		return nil
	}
	var pkg struct {
		Scripts map[string]string `json:"scripts"`
	}
	if json.Unmarshal([]byte(text), &pkg) != nil || len(pkg.Scripts) == 0 {
		return nil
	}
	s := &Scripts{File: "package.json", text: pkg.Scripts, lines: map[string]int{}}
	for i, line := range strings.Split(text, "\n") {
		for name := range pkg.Scripts {
			if _, done := s.lines[name]; !done && strings.Contains(line, `"`+name+`":`) {
				s.lines[name] = i + 1
			}
		}
	}
	return s
}

// calls are the script lines a shell line runs through the package
// manager, scripts that call other scripts followed a few levels deep.
func (s *Scripts) calls(text string) (string, []numberedLine) {
	if s == nil {
		return "", nil
	}
	var out []numberedLine
	seen := map[string]bool{}
	var follow func(string, int)
	follow = func(text string, depth int) {
		for _, m := range scriptCall.FindAllStringSubmatch(text, -1) {
			name := m[1]
			body, ok := s.text[name]
			if !ok || seen[name] || depth > 4 {
				continue
			}
			seen[name] = true
			for _, part := range strings.Split(body, "&&") {
				out = append(out, numberedLine{s.lines[name], strings.TrimSpace(part)})
			}
			follow(body, depth+1)
		}
	}
	follow(text, 0)
	return s.File, out
}

// commands are the shell lines CI runs, with the Makefile targets and
// package scripts they call expanded.
func (r *Repo) commands() []Command {
	scripts := r.loadScripts()
	var out []Command
	for _, run := range r.CI.Runs {
		out = append(out, Command{Loc: run.Loc, Job: run.Job, Text: run.Text, Optional: run.Optional})
		via := run.Loc
		for _, expand := range []func(string) (string, []numberedLine){r.Make.calls, scripts.calls} {
			file, lines := expand(run.Text)
			for _, l := range lines {
				out = append(out, Command{Loc: Loc{file, l.line}, Via: &via, Job: run.Job, Text: l.text, Optional: run.Optional})
			}
		}
	}
	return out
}
