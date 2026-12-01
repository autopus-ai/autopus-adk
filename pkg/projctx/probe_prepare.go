package projctx

import (
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"
)

// ciPrep is what CI does before it runs a tag's tests: the Makefile target
// or script that holds the go test line, the commands that run before it
// (prerequisites, earlier recipe or script lines) and the variables it
// sets on the line itself. probe never runs any of it; it only reads it to
// tell a test that needs that preparation from one that fails.
type ciPrep struct {
	via   string   // "make <target>" or the script path
	steps []string // what runs before the tests
	env   []string // variables set on the go test line
	at    string   // evidence: where the go test line is
	// artifacts are the files the preparation builds (`-o <path>`).
	artifacts []string
	// broken marks a preparation that cannot help: it hands the tests a
	// relative path while they run in their own package directories.
	broken bool
}

var (
	envAssign = regexp.MustCompile(`^([A-Za-z_][A-Za-z0-9_]*)=(.*)$`)
	buildOut  = regexp.MustCompile(`(?:^|\s)-o(?:=|\s+)(\S+)`)
)

// workDir writes the make and shell spellings of the working directory as
// an absolute path, so a value built on it reads as one.
var workDir = strings.NewReplacer("$(CURDIR)", "/workdir", "${CURDIR}", "/workdir", "$(PWD)", "/workdir", "${PWD}", "/workdir",
	"$$PWD", "/workdir", "$PWD", "/workdir")

// prepFor finds CI's preparation of the tests it runs with tag, or nil
// when CI runs them straight from a workflow line with nothing before.
func prepFor(r *Repo, tag string) *ciPrep {
	for _, run := range goTestRuns(r.cmds) {
		if !slices.Contains(strings.FieldsFunc(run.Flags["tags"], func(c rune) bool { return c == ',' || c == ' ' }), tag) || run.Cmd.Via == nil {
			continue
		}
		p := &ciPrep{at: run.Cmd.Evidence()}
		words := shellWords(workDir.Replace(run.Cmd.Text))
		for _, w := range words {
			m := envAssign.FindStringSubmatch(w)
			if m == nil {
				break
			}
			p.env = append(p.env, m[1])
			relative := strings.Contains(m[2], "/") && !strings.HasPrefix(m[2], "/")
			p.broken = p.broken || relative && slices.ContainsFunc(words, func(a string) bool { return strings.HasPrefix(a, "./") && a != "./" })
		}
		file, line := run.Cmd.Loc.File, run.Cmd.Loc.Line
		if path.Base(file) == "Makefile" {
			if m := r.makefileAt(path.Dir(file)); m != nil {
				if name, tg, ok := m.targetOf(line); ok {
					p.via = "make " + name
					seen := map[string]bool{}
					for _, q := range tg.prereqs {
						p.steps = append(p.steps, "make "+q)
						p.artifacts = append(p.artifacts, outputs(textsBefore(m.targetLines(q, seen), 1<<30))...)
					}
					p.steps = append(p.steps, textsBefore(tg.recipe, line)...)
				}
			}
		} else {
			p.via = file
			p.steps = textsBefore(r.scriptLines(file), line)
		}
		p.artifacts = append(p.artifacts, outputs(p.steps)...)
		if p.via != "" && (len(p.steps) > 0 || len(p.env) > 0) {
			return p
		}
	}
	return nil
}

// outputs are the files `-o <path>` lines build.
func outputs(lines []string) []string {
	var out []string
	for _, l := range lines {
		for _, m := range buildOut.FindAllStringSubmatch(l, -1) {
			out = append(out, path.Clean(strings.Trim(m[1], `"'`)))
		}
	}
	return out
}

// explains reports whether the preparation accounts for every failure of
// the run: each failed test's output names a file the preparation builds
// or a variable it sets. A test that fails for anything else, a package
// that failed without a failed test (a build error), or a preparation that
// would not help (broken) leaves the run a failure.
func (p *ciPrep) explains(run StepRun) bool {
	if p.broken {
		return false
	}
	failures := 0
	for _, pkg := range run.Packages {
		for _, f := range pkg.Failures {
			failures++
			if f.Test == "" || !p.named(strings.Join(f.Output, "\n")) {
				return false
			}
		}
	}
	return failures > 0
}

// named reports output that names an artifact or a variable of the
// preparation.
func (p *ciPrep) named(output string) bool {
	for _, a := range p.artifacts {
		if strings.Contains(output, a) {
			return true
		}
	}
	for _, v := range p.env {
		if strings.Contains(output, v) {
			return true
		}
	}
	return false
}

// prepareFact says CI prepares the tag's tests and how.
func prepareFact(tag string, p *ciPrep, run StepRun) Fact {
	what := strings.Join(limit(p.steps, 3), "; ")
	if len(p.env) > 0 {
		if what != "" {
			what += "; "
		}
		what += "sets " + strings.Join(p.env, ", ")
	}
	f := Fact{ID: Slug("ci-prepare", tag),
		Claim: fmt.Sprintf("CI prepares the `-tags %s` tests with `%s` first (%s); run that before them — run straight with "+
			"`go test -tags %s` they fail for lack of it.", tag, p.via, what, tag),
		Evidence: []string{p.at}}
	if len(run.Tail) > 0 {
		f.Evidence = append(f.Evidence, "output: "+run.Tail[len(run.Tail)-1])
	}
	return f
}

// textsBefore are the commands of lines before line.
func textsBefore(lines []numberedLine, line int) []string {
	var out []string
	for _, l := range lines {
		if l.line < line {
			out = append(out, l.text)
		}
	}
	return out
}
