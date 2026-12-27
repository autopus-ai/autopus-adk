package ciselect

import (
	"context"
	"errors"
	"path"
	"slices"
	"strings"

	"github.com/insajin/autopus-adk/pkg/impact"
	"github.com/insajin/autopus-adk/pkg/setup"
	"github.com/insajin/autopus-adk/pkg/verifygate"
)

type Report struct {
	required     []string
	Base         string              `json:"base"`
	Commit       string              `json:"commit"`
	FullRequired bool                `json:"full_suite_required"`
	SelectAll    bool                `json:"select_all"`
	Fallback     string              `json:"fallback,omitempty"`
	Changed      []string            `json:"changed"`
	Selected     []string            `json:"selected"`
	Excluded     []string            `json:"excluded"`
	Reasons      map[string][]string `json:"reasons"`
	Missed       []string            `json:"missed_failures"`
	Verdict      string              `json:"verdict"`
	Selection    *SuiteRun           `json:"selection_run,omitempty"`
	Full         *SuiteRun           `json:"full_run,omitempty"`
}

// A fallback must retain every test the normal decision forces.
func (o TestObservation) requiredReason() string {
	switch {
	case o.Mandatory:
		return "mandatory"
	case o.Discovery:
		return "discovery"
	case o.Status != "pass":
		return "previous " + o.Status
	}
	return ""
}

// Plan joins repository impact with observed test inputs. A full fallback
// means run the project inventory, never just the IDs of a stale index.
func Plan(ctx context.Context, root, base string, m SelectionIndex) (Report, error) {
	r := Report{Base: base, FullRequired: true, Verdict: "shadow", Selected: []string{}, Excluded: []string{}, Changed: []string{}, Reasons: map[string][]string{}}
	head, err := git(ctx, root, "rev-parse", "--verify", "HEAD")
	if err != nil {
		return r, errors.New("ci select requires a Git checkout with a commit")
	}
	r.Commit = head
	widen := func(reason string) (Report, error) {
		r.SelectAll, r.Fallback = true, reason
		r.Selected, r.Excluded = []string{}, []string{}
		r.Reasons = map[string][]string{}
		for _, o := range m.Tests {
			r.Selected = append(r.Selected, o.ID)
			if o.requiredReason() != "" {
				r.required = append(r.required, o.ID)
			}
		}
		slices.Sort(r.Selected)
		return r, nil
	}
	sha, err := git(ctx, root, "rev-parse", "--verify", "--end-of-options", base+"^{commit}")
	if err != nil {
		return widen("unavailable base")
	}
	r.Base = sha
	if m.Commit != sha {
		return widen("missing or stale dependency index")
	}
	if _, err := git(ctx, root, "merge-base", "--is-ancestor", sha, head); err != nil {
		return widen("base is not an ancestor")
	}
	if err := m.validate(true); err != nil {
		return widen(err.Error())
	}
	if err := m.checkPaths(ctx, root); err != nil {
		return widen(err.Error())
	}
	repo, err := setup.ScanRepoComponent(root)
	if err != nil {
		return widen("repository could not be inspected")
	}
	projects, err := impact.Analyze(ctx, []setup.RepoComponent{*repo}, sha)
	if err != nil {
		return widen("impact unavailable: " + err.Error())
	}
	p := projects[0]
	r.Changed = p.Changed
	// New, removed and renamed paths can change discovery even for tests
	// that previously opened none of those paths.
	structural, err := git(ctx, root, "diff", "--name-only", "--diff-filter=ACDRTUXB", "--no-renames", "--no-ext-diff", "-z", sha, "--")
	if err != nil || structural != "" {
		return widen("file added, removed, renamed or changed type")
	}
	current, err := git(ctx, root, "ls-files", "--cached", "-z")
	if err != nil {
		return widen("file inventory unavailable")
	}
	tracked := map[string]bool{}
	for _, f := range strings.Split(current, "\x00") {
		tracked[f] = true
	}
	affected := map[string]bool{}
	if !p.Full {
		for _, f := range p.Affected {
			affected[f] = true
		}
	}
	for _, f := range r.Changed {
		if !tracked[f] {
			return widen("new path: " + f)
		}
		if slices.Contains(m.Shared, f) || shared(f) {
			return widen("shared input: " + f)
		}
		affected[f] = true
	}
	if len(r.Changed) == 0 {
		return widen("no changed product inputs")
	}
	if p.Full {
		// A non-source input can be resolved by actual per-test observations.
		// impact stops import expansion on a full scan, so never narrow a
		// mixed source and data change, or a contract/dynamic-import warning.
		if slices.ContainsFunc(r.Changed, verifygate.IsSource) || slices.ContainsFunc(p.Reasons, func(s string) bool { return !strings.HasPrefix(s, "unresolved dependency: ") }) {
			return widen(strings.Join(p.Reasons, ", "))
		}
	}
	// Rust rows include all crates in their build graph as observed paths.
	// A change anywhere in one of those crates also reaches the row.
	crates := map[string]string{}
	for _, f := range r.Changed {
		if path.Ext(f) == ".rs" {
			c := crate(f, tracked)
			if c == "" {
				return widen("unresolved crate: " + f)
			}
			crates[c] = f
		}
	}
	reached := map[string]bool{}
	for _, o := range m.Tests {
		reasons := []string{}
		if reason := o.requiredReason(); reason != "" {
			reasons = append(reasons, reason)
		} else if path.Ext(o.File) == ".py" && len(o.Inputs) == 0 {
			return widen("missing Python observations: " + o.ID)
		}
		for _, input := range append(slices.Clone(o.Inputs), o.File) {
			if affected[input] {
				reasons = append(reasons, "affected: "+input)
				reached[input] = true
			}
			if len(crates) > 0 && path.Ext(input) == ".rs" {
				if f := crates[crate(input, tracked)]; f != "" {
					reasons = append(reasons, "crate: "+f)
					reached[f] = true
				}
			}
		}
		if len(reasons) == 0 {
			r.Excluded = append(r.Excluded, o.ID)
			continue
		}
		slices.Sort(reasons)
		r.Reasons[o.ID] = slices.Compact(reasons)
		r.Selected = append(r.Selected, o.ID)
	}
	for _, f := range r.Changed {
		if !reached[f] && (len(r.Changed) > 1 || !staticSource(f)) {
			return widen("unmapped input: " + f)
		}
	}
	if len(r.Selected) == 0 || len(reached) == 0 {
		return widen("no attributable checks")
	}
	slices.Sort(r.Selected)
	slices.Sort(r.Excluded)
	return r, nil
}

func staticSource(f string) bool {
	return verifygate.IsSource(f) && path.Ext(f) != ".py" && path.Ext(f) != ".rs"
}

func crate(f string, files map[string]bool) string {
	for d := path.Dir(f); ; d = path.Dir(d) {
		if files[path.Join(d, "Cargo.toml")] {
			return d
		}
		if d == "." {
			return ""
		}
	}
}

func shared(f string) bool {
	switch path.Base(f) {
	case "go.mod", "go.sum", "go.work", "go.work.sum", "Cargo.toml", "Cargo.lock", "build.rs", "conftest.py", "pytest.ini", "pyproject.toml", "__init__.py", "package.json", "tsconfig.json", "package-lock.json", "yarn.lock", "pnpm-lock.yaml":
		return true
	}
	return strings.HasPrefix(f, ".github/workflows/")
}
