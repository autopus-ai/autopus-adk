package hostile

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"time"
)

// Scenario names, in the order they run. Normal is the reference.
const (
	Normal         = "normal"
	ShallowClone   = "shallow-clone"
	LinkedWorktree = "linked-worktree"
	SymlinkPath    = "symlink-path"
	NoGH           = "no-gh-on-path"
	IsolatedHome   = "isolated-home"
	Offline        = "offline"
)

// Scenarios lists every scenario name.
var Scenarios = []string{Normal, ShallowClone, LinkedWorktree, SymlinkPath, NoGH, IsolatedHome, Offline}

// writeScenarios are the scenarios a run that may write gets: every run
// there already has an isolated HOME, so isolated-home is not repeated.
var writeScenarios = slices.DeleteFunc(slices.Clone(Scenarios), func(s string) bool { return s == IsolatedHome })

// scenario is where and with what environment a command runs.
type scenario struct {
	name   string
	dir    string
	env    []string
	prefix []string // a command the run goes through (the offline sandbox)
	tmp    string   // the run's TMPDIR, emptied before each run
	// reset puts a throwaway copy back before each run; nil in the
	// help-only set, which never writes.
	reset func(context.Context) error
}

// setupTimeout bounds one git clone or worktree add.
const setupTimeout = 2 * time.Minute

// env bundles what both scenario sets are built from.
type setupEnv struct {
	root, scratch string
	ch            changes
	offline       []string
}

// helpSet prepares the places a `--help` run gets: the user's checkout
// and real HOME where the scenario allows, since --help writes nothing. A
// scenario that cannot be prepared is returned in skipped with the reason.
func (e setupEnv) helpSet(ctx context.Context) (out []scenario, skipped map[string]string) {
	skipped = map[string]string{}
	dir := filepath.Join(e.scratch, "help")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, map[string]string{Normal: err.Error()}
	}
	base := os.Environ()
	add := func(name, cwd string, env []string, prefix []string) {
		tmp := filepath.Join(dir, "tmp-"+name)
		out = append(out, scenario{name: name, dir: cwd, env: setEnv(env, "TMPDIR", tmp), prefix: prefix, tmp: tmp})
	}
	add(Normal, e.root, base, nil)
	if err := cloneWithChanges(ctx, e.root, filepath.Join(dir, "shallow"), true, e.ch); err != nil {
		skipped[ShallowClone] = err.Error()
	} else {
		add(ShallowClone, filepath.Join(dir, "shallow"), base, nil)
	}
	if err := linkedWorktree(ctx, e.root, filepath.Join(dir, "wtbase"), filepath.Join(dir, "linked"), e.ch); err != nil {
		skipped[LinkedWorktree] = err.Error()
	} else {
		add(LinkedWorktree, filepath.Join(dir, "linked"), base, nil)
	}
	if link := filepath.Join(dir, "link"); os.Symlink(e.root, link) != nil {
		skipped[SymlinkPath] = "could not make a symlink here"
	} else {
		add(SymlinkPath, link, setEnv(base, "PWD", link), nil)
	}
	if p, err := shadowPath(filepath.Join(dir, "path"), os.Getenv("PATH")); err != nil {
		skipped[NoGH] = err.Error()
	} else {
		add(NoGH, e.root, setEnv(base, "PATH", p), nil)
	}
	home := filepath.Join(dir, "home")
	if err := freshDir(home); err != nil {
		skipped[IsolatedHome] = err.Error()
	} else {
		add(IsolatedHome, e.root, isolatedEnv(base, home, ""), nil)
	}
	add(Offline, e.root, proxyEnv(base), e.offline)
	return out, skipped
}

// writeSet prepares throwaway places for every run other than --help
// (--dry-run, --no-record, declared arguments): each scenario has its own
// clone carrying the uncommitted changes, reset before every run, and an
// isolated HOME, so nothing a command writes reaches the user's checkout
// or home.
func (e setupEnv) writeSet(ctx context.Context) (out []scenario, skipped map[string]string) {
	skipped = map[string]string{}
	dir := filepath.Join(e.scratch, "write")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, map[string]string{Normal: err.Error()}
	}
	base := os.Environ()
	for _, name := range writeScenarios {
		s := scenario{name: name, tmp: filepath.Join(dir, "tmp-"+name), prefix: nil}
		home := filepath.Join(dir, "home-"+name)
		repo := filepath.Join(dir, "repo-"+name)
		var err error
		switch name {
		case ShallowClone:
			err = cloneWithChanges(ctx, e.root, repo, true, e.ch)
		case LinkedWorktree:
			err = linkedWorktree(ctx, e.root, filepath.Join(dir, "wtbase"), repo, e.ch)
		default:
			err = cloneWithChanges(ctx, e.root, repo, false, e.ch)
		}
		if err != nil {
			skipped[name] = err.Error()
			continue
		}
		s.dir, s.env = repo, isolatedEnv(base, home, s.tmp)
		switch name {
		case SymlinkPath:
			link := filepath.Join(dir, "link")
			if os.Symlink(repo, link) != nil {
				skipped[name] = "could not make a symlink here"
				continue
			}
			s.dir, s.env = link, setEnv(s.env, "PWD", link)
		case NoGH:
			p, err := shadowPath(filepath.Join(dir, "path"), os.Getenv("PATH"))
			if err != nil {
				skipped[name] = err.Error()
				continue
			}
			s.env = setEnv(s.env, "PATH", p)
		case Offline:
			s.env, s.prefix = proxyEnv(s.env), e.offline
		}
		root, ch := e.root, e.ch
		s.reset = func(ctx context.Context) error {
			if err := freshDir(home); err != nil {
				return err
			}
			return resetCopy(ctx, repo, root, ch)
		}
		out = append(out, s)
	}
	return out, skipped
}
