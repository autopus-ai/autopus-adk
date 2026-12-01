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
}

var envAssign = regexp.MustCompile(`^([A-Za-z_][A-Za-z0-9_]*)=`)

// prepFor finds CI's preparation of the tests it runs with tag, or nil
// when CI runs them straight from a workflow line with nothing before.
func prepFor(r *Repo, tag string) *ciPrep {
	for _, run := range goTestRuns(r.cmds) {
		if !slices.Contains(strings.FieldsFunc(run.Flags["tags"], func(c rune) bool { return c == ',' || c == ' ' }), tag) || run.Cmd.Via == nil {
			continue
		}
		p := &ciPrep{at: run.Cmd.Evidence()}
		for _, w := range shellWords(run.Cmd.Text) {
			m := envAssign.FindStringSubmatch(w)
			if m == nil {
				break
			}
			p.env = append(p.env, m[1])
		}
		file, line := run.Cmd.Loc.File, run.Cmd.Loc.Line
		if path.Base(file) == "Makefile" {
			if m := r.makefileAt(path.Dir(file)); m != nil {
				if name, tg, ok := m.targetOf(line); ok {
					p.via = "make " + name
					for _, q := range tg.prereqs {
						p.steps = append(p.steps, "make "+q)
					}
					p.steps = append(p.steps, textsBefore(tg.recipe, line)...)
				}
			}
		} else {
			p.via = file
			p.steps = textsBefore(r.scriptLines(file), line)
		}
		if p.via != "" && (len(p.steps) > 0 || len(p.env) > 0) {
			return p
		}
	}
	return nil
}

// prepExplained matches a failure a missing preparation causes: a binary
// or generated file that is not there, a command not found.
var prepExplained = regexp.MustCompile(`(?i)no such file or directory|executable file not found|command not found|not found in \$PATH|cannot find|is not set|not built`)

// explains reports whether a failed run's output is what running without
// the preparation produces: a missing file or command, or a variable the
// preparation sets.
func (p *ciPrep) explains(run StepRun) bool {
	text := strings.Join(run.Tail, "\n")
	for _, pkg := range run.Packages {
		text += "\n" + pkg.SkipLine
	}
	if prepExplained.MatchString(text) {
		return true
	}
	for _, v := range p.env {
		if strings.Contains(text, v) {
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
