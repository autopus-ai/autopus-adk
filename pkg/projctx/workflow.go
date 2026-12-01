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
	// Dir is the working directory the line runs in, relative to the root.
	Dir string
	// Optional marks a step with continue-on-error: it does not gate.
	Optional bool
	// Gating marks a workflow that runs on pushes or pull requests (or is
	// called by one), not only on a schedule or by hand.
	Gating bool
}

// StepUse is a step that `uses:` an action, with its `with:` inputs.
type StepUse struct {
	Loc      Loc
	Job      string
	Uses     string
	With     map[string]string
	Optional bool
	Gating   bool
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
	// Unparsed are workflow files that did not parse: what they run is
	// unknown, so no check may read "not found" in them as proof.
	Unparsed []string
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
			ci.Unparsed = append(ci.Unparsed, path.Join(WorkflowsDir, name))
			continue
		}
		w := &wfCtx{file: path.Join(WorkflowsDir, name), src: strings.Split(string(files[name]), "\n")}
		ci.addWorkflow(w, doc.Content[0])
	}
	return ci, true
}

// wfCtx is what a step inherits from its workflow and job.
type wfCtx struct {
	file   string
	src    []string
	gating bool
	dir    string
	job    string
	matrix map[string][]string
}

// gatingEvent reports a trigger that runs the workflow on a change (or from
// one that does); a schedule or a manual dispatch judges no change.
func gatingEvent(ev string) bool {
	return ev != "schedule" && ev != "workflow_dispatch" && ev != "repository_dispatch"
}

func (ci *CI) addWorkflow(w *wfCtx, top *yaml.Node) {
	for key, val := range mapPairs(top) {
		switch key.Value {
		case "on", "true": // a YAML 1.1 reader turns "on" into true
			for _, ev := range scalarsOf(val) {
				w.gating = w.gating || gatingEvent(ev)
			}
			for ev := range mapPairs(val) {
				w.gating = w.gating || gatingEvent(ev.Value)
			}
		case "defaults":
			w.dir = runDir(val, w.dir)
		}
	}
	for key, val := range mapPairs(top) {
		switch key.Value {
		case "env":
			ci.addEnv(w.file, "", val)
		case "jobs":
			for id, job := range mapPairs(val) {
				jw := *w
				jw.job = id.Value
				ci.addJob(&jw, job)
			}
		}
	}
}

// runDir reads defaults.run.working-directory under n, or keeps dir.
func runDir(n *yaml.Node, dir string) string {
	for k, v := range mapPairs(n) {
		if k.Value != "run" {
			continue
		}
		for k2, v2 := range mapPairs(v) {
			if k2.Value == "working-directory" {
				return path.Clean(v2.Value)
			}
		}
	}
	return dir
}

func scalarsOf(n *yaml.Node) []string {
	switch {
	case n == nil:
	case n.Kind == yaml.ScalarNode:
		return []string{n.Value}
	case n.Kind == yaml.SequenceNode:
		var out []string
		for _, c := range n.Content {
			out = append(out, c.Value)
		}
		return out
	}
	return nil
}

func (ci *CI) addJob(w *wfCtx, n *yaml.Node) {
	for key, val := range mapPairs(n) {
		switch key.Value {
		case "defaults":
			w.dir = runDir(val, w.dir)
		case "strategy":
			for k, v := range mapPairs(val) {
				if k.Value == "matrix" {
					w.matrix = map[string][]string{}
					for mk, mv := range mapPairs(v) {
						w.matrix[mk.Value] = scalarsOf(mv)
					}
				}
			}
		}
	}
	for key, val := range mapPairs(n) {
		switch key.Value {
		case "env":
			ci.addEnv(w.file, w.job, val)
		case "services":
			for name, svc := range mapPairs(val) {
				image := svc.Value
				for k, v := range mapPairs(svc) {
					if k.Value == "image" {
						image = v.Value
					}
				}
				ci.Services = append(ci.Services, Service{Loc: Loc{w.file, name.Line}, Job: w.job, Name: name.Value, Image: image})
			}
		case "steps":
			for _, step := range val.Content {
				ci.addStep(w, step)
			}
		}
	}
}

func (ci *CI) addStep(w *wfCtx, step *yaml.Node) {
	var run, uses, with *yaml.Node
	optional, dir := false, w.dir
	for key, val := range mapPairs(step) {
		switch key.Value {
		case "run":
			run = val
		case "uses":
			uses = val
		case "with":
			with = val
		case "env":
			ci.addEnv(w.file, w.job, val)
		case "continue-on-error":
			optional = strings.TrimSpace(val.Value) == "true"
		case "working-directory":
			dir = path.Clean(val.Value)
		}
	}
	if run != nil {
		for _, l := range w.runLines(run) {
			for _, text := range w.expandMatrix(l.text) {
				ci.Runs = append(ci.Runs, RunLine{Loc: Loc{w.file, l.line}, Job: w.job, Text: text, Dir: dir, Optional: optional, Gating: w.gating})
			}
		}
	}
	if uses != nil {
		u := StepUse{Loc: Loc{w.file, uses.Line}, Job: w.job, Uses: uses.Value, With: map[string]string{}, Optional: optional, Gating: w.gating}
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
