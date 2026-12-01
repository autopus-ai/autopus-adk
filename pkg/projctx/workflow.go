package projctx

import (
	"path"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/insajin/autopus-adk/pkg/cireport"
)

// WorkflowsDir is the GitHub Actions directory scan reads.
const WorkflowsDir = ".github/workflows"

// Loc is a place in a file, rendered file:line.
type Loc struct {
	File string
	Line int
}

func (l Loc) String() string {
	if l.Line <= 0 {
		return l.File
	}
	return l.File + ":" + itoa(l.Line)
}

// RunLine is one logical shell line of a workflow `run:` block (backslash
// continuations joined), with the job it belongs to.
type RunLine struct {
	Loc  Loc
	Job  string
	Text string
	// Optional marks a step with continue-on-error: it does not gate.
	Optional bool
}

// StepUse is a step that `uses:` an action, with its `with:` inputs.
type StepUse struct {
	Loc      Loc
	Job      string
	Uses     string
	With     map[string]string
	Optional bool
}

// EnvSet is one variable a workflow, job or step sets.
type EnvSet struct {
	Loc  Loc
	Job  string
	Name string
}

// Service is a container a job starts beside its steps.
type Service struct {
	Loc   Loc
	Job   string
	Name  string
	Image string
}

// CI is what scan reads from the workflows.
type CI struct {
	Runs     []RunLine
	Uses     []StepUse
	Env      []EnvSet
	Services []Service
}

// loadCI reads the GitHub Actions workflows under root; files that do not
// parse are skipped.
func loadCI(root string) (CI, bool) {
	files, err := cireport.LoadWorkflows(path.Join(root, WorkflowsDir))
	if err != nil || len(files) == 0 {
		return CI{}, false
	}
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)
	var ci CI
	for _, name := range names {
		var doc yaml.Node
		if yaml.Unmarshal(files[name], &doc) != nil || len(doc.Content) == 0 {
			continue
		}
		ci.addWorkflow(path.Join(WorkflowsDir, name), doc.Content[0])
	}
	return ci, true
}

func (ci *CI) addWorkflow(file string, top *yaml.Node) {
	for key, val := range mapPairs(top) {
		switch key.Value {
		case "env":
			ci.addEnv(file, "", val)
		case "jobs":
			for id, job := range mapPairs(val) {
				ci.addJob(file, id.Value, job)
			}
		}
	}
}

func (ci *CI) addJob(file, job string, n *yaml.Node) {
	for key, val := range mapPairs(n) {
		switch key.Value {
		case "env":
			ci.addEnv(file, job, val)
		case "services":
			for name, svc := range mapPairs(val) {
				image := ""
				for k, v := range mapPairs(svc) {
					if k.Value == "image" {
						image = v.Value
					}
				}
				if svc.Kind == yaml.ScalarNode {
					image = svc.Value
				}
				ci.Services = append(ci.Services, Service{Loc: Loc{file, name.Line}, Job: job, Name: name.Value, Image: image})
			}
		case "steps":
			for _, step := range val.Content {
				ci.addStep(file, job, step)
			}
		}
	}
}

func (ci *CI) addStep(file, job string, step *yaml.Node) {
	var run, uses, with *yaml.Node
	optional := false
	for key, val := range mapPairs(step) {
		switch key.Value {
		case "run":
			run = val
		case "uses":
			uses = val
		case "with":
			with = val
		case "env":
			ci.addEnv(file, job, val)
		case "continue-on-error":
			optional = strings.TrimSpace(val.Value) == "true"
		}
	}
	if run != nil {
		first := run.Line
		if run.Style&(yaml.LiteralStyle|yaml.FoldedStyle) != 0 {
			first++ // the text starts on the line after `|`
		}
		for _, l := range shellLines(run.Value, first) {
			ci.Runs = append(ci.Runs, RunLine{Loc: Loc{file, l.line}, Job: job, Text: l.text, Optional: optional})
		}
	}
	if uses != nil {
		u := StepUse{Loc: Loc{file, uses.Line}, Job: job, Uses: uses.Value, With: map[string]string{}, Optional: optional}
		for k, v := range mapPairs(with) {
			u.With[k.Value] = v.Value
		}
		ci.Uses = append(ci.Uses, u)
	}
}

func (ci *CI) addEnv(file, job string, n *yaml.Node) {
	for key := range mapPairs(n) {
		ci.Env = append(ci.Env, EnvSet{Loc: Loc{file, key.Line}, Job: job, Name: key.Value})
	}
}

// mapPairs iterates a mapping node's key and value nodes.
func mapPairs(n *yaml.Node) func(func(*yaml.Node, *yaml.Node) bool) {
	return func(yield func(*yaml.Node, *yaml.Node) bool) {
		if n == nil || n.Kind != yaml.MappingNode {
			return
		}
		for i := 0; i+1 < len(n.Content); i += 2 {
			if !yield(n.Content[i], n.Content[i+1]) {
				return
			}
		}
	}
}

type numberedLine struct {
	line int
	text string
}

// shellLines splits shell text into logical lines, joining backslash
// continuations; each keeps the number of its first physical line.
func shellLines(text string, first int) []numberedLine {
	var out []numberedLine
	var cur strings.Builder
	start := first
	for i, raw := range strings.Split(text, "\n") {
		if cur.Len() == 0 {
			start = first + i
		}
		line := strings.TrimSpace(raw)
		if cont, ok := strings.CutSuffix(line, "\\"); ok {
			cur.WriteString(cont + " ")
			continue
		}
		cur.WriteString(line)
		if t := strings.TrimSpace(cur.String()); t != "" && !strings.HasPrefix(t, "#") {
			out = append(out, numberedLine{start, t})
		}
		cur.Reset()
	}
	if t := strings.TrimSpace(cur.String()); t != "" {
		out = append(out, numberedLine{start, t})
	}
	return out
}
