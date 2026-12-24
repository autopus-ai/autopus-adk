package cireport

import (
	"maps"
	"path"
	"regexp"
	"slices"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// ScriptStep is one `run:` step that a pull request runs.
type ScriptStep struct {
	File string
	Job  string
	// Dir is the step's working directory relative to the repository root.
	Dir    string
	Script string
	// Env holds the env: values of the workflow, job and step.
	Env map[string]string
	// Paths are the pull_request paths patterns of the workflow; empty when
	// it runs whatever the pull request changes.
	Paths []string
}

// maxWorkflowCalls bounds nested local reusable workflows.
const maxWorkflowCalls = 3

var expression = regexp.MustCompile(`\$\{\{(.*?)\}\}`)

// PullRequestSteps lists the shell steps of the workflows that run on pull
// requests, following local reusable workflows. It leaves out what a pull
// request may not run or may not fail on: jobs and steps whose condition
// names another event, continue-on-error, and directories an expression sets.
func PullRequestSteps(files map[string][]byte) []ScriptStep {
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)
	var out []ScriptStep
	for _, name := range names {
		root := workflowRoot(files[name])
		paths, ok := pullRequestPaths(root)
		if !ok {
			continue
		}
		out = append(out, workflowSteps(files, name, root, paths, 0)...)
	}
	return out
}

func workflowRoot(data []byte) *yaml.Node {
	var doc yaml.Node
	if yaml.Unmarshal(data, &doc) != nil || len(doc.Content) == 0 {
		return nil
	}
	return doc.Content[0]
}

func child(n *yaml.Node, name string) *yaml.Node {
	for key, val := range pairs(n) {
		if key == name {
			return val
		}
	}
	return nil
}

func text(n *yaml.Node) string {
	if n == nil {
		return ""
	}
	return n.Value
}

// pullRequestPaths reports whether an open or updated pull request, or a
// merge queue entry, starts the workflow, and its paths patterns.
func pullRequestPaths(root *yaml.Node) ([]string, bool) {
	on := child(root, "on")
	if on == nil {
		on = child(root, "true") // a YAML 1.1 reader's spelling of on:
	}
	if on == nil {
		return nil, false
	}
	if on.Kind != yaml.MappingNode {
		events := scalars(on)
		return nil, slices.Contains(events, "pull_request") || slices.Contains(events, "merge_group")
	}
	for key, event := range pairs(on) {
		if key != "pull_request" {
			continue
		}
		types := scalars(child(event, "types"))
		if len(types) > 0 && !slices.Contains(types, "synchronize") {
			continue
		}
		return scalars(child(event, "paths")), true
	}
	return nil, child(on, "merge_group") != nil
}

func workflowSteps(files map[string][]byte, file string, root *yaml.Node, paths []string, depth int) []ScriptStep {
	var out []ScriptStep
	base := defaultDir(root, "")
	for id, job := range pairs(child(root, "jobs")) {
		if !runsOnPullRequest(job) {
			continue
		}
		if called, ok := strings.CutPrefix(text(child(job, "uses")), "./.github/workflows/"); ok && depth < maxWorkflowCalls {
			out = append(out, workflowSteps(files, called, workflowRoot(files[called]), paths, depth+1)...)
			continue
		}
		name := id
		if label := text(child(job, "name")); label != "" {
			name = label
		}
		dir, steps := defaultDir(job, base), child(job, "steps")
		env := addEnv(addEnv(nil, root), job)
		if steps == nil {
			continue
		}
		for _, step := range steps.Content {
			script := text(child(step, "run"))
			if script == "" || !runsOnPullRequest(step) {
				continue
			}
			where := dir
			if d := text(child(step, "working-directory")); d != "" {
				where = d
			}
			where = strings.TrimPrefix(shellExpressions(where), "$GITHUB_WORKSPACE/")
			if strings.Contains(where, "$") {
				continue
			}
			out = append(out, ScriptStep{File: file, Job: name, Dir: path.Clean("./" + where), Script: shellExpressions(script),
				Env: addEnv(env, step), Paths: paths})
		}
	}
	return out
}

// addEnv is env with the env: values of n over it.
func addEnv(env map[string]string, n *yaml.Node) map[string]string {
	out := map[string]string{}
	maps.Copy(out, env)
	for name, value := range pairs(child(n, "env")) {
		out[name] = expression.ReplaceAllLiteralString(value.Value, "$?")
	}
	return out
}

func defaultDir(n *yaml.Node, fallback string) string {
	if d := text(child(child(child(n, "defaults"), "run"), "working-directory")); d != "" {
		return d
	}
	return fallback
}

var (
	eventIs = regexp.MustCompile(`github\.event_name\s*==\s*['"]([a-z_]+)['"]`)
	// otherConditions depend on more than the change: a pull request's ref
	// is refs/pull/N/merge, and labels, inputs and actors vary.
	otherConditions = regexp.MustCompile(`github\.(ref|ref_name|ref_type|actor|triggering_actor)\b|github\.event\.(label|pull_request\.labels|inputs|schedule)|\binputs\.|(^|[^!])\b(failure|cancelled)\(\)`)
	eventIsNot      = regexp.MustCompile(`github\.event_name\s*!=\s*['"](pull_request|merge_group)['"]`)
)

// runsOnPullRequest reports whether a job or step can run, and fail the
// run, on a pull request as far as its text tells.
func runsOnPullRequest(n *yaml.Node) bool {
	if text(child(n, "continue-on-error")) == "true" {
		return false
	}
	cond := text(child(n, "if"))
	if strings.TrimSpace(strings.Trim(strings.TrimSpace(cond), "${}")) == "false" || eventIsNot.MatchString(cond) {
		return false
	}
	named := eventIs.FindAllStringSubmatch(cond, -1)
	if len(named) == 0 {
		return !otherConditions.MatchString(cond)
	}
	return slices.ContainsFunc(named, func(m []string) bool { return m[1] == "pull_request" || m[1] == "merge_group" })
}

// shellExpressions turns ${{ ... }} into a shell variable, so a reader of
// the script sees one unknown word.
func shellExpressions(s string) string {
	return expression.ReplaceAllStringFunc(s, func(m string) string {
		if strings.TrimSpace(expression.FindStringSubmatch(m)[1]) == "github.workspace" {
			return "$GITHUB_WORKSPACE"
		}
		return "$GITHUB_EXPRESSION"
	})
}
