// Package impact follows changed files to consumers and their verification steps.
package impact

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/insajin/autopus-adk/pkg/setup"
	"github.com/insajin/autopus-adk/pkg/verifygate"
)

// Project is a snapshot of a single repository at the supplied base.
type Project struct {
	Root    string   `json:"root"`
	Path    string   `json:"path"`
	Changed []string `json:"changed"`
	// Direct is one step from the change; Affected is everything that may
	// depend on it, the whole project when Full.
	Direct     []string `json:"direct"`
	Affected   []string `json:"affected"`
	GoPackages []string `json:"go_packages"`
	TSModules  []string `json:"ts_modules"`
	API        []string `json:"api"`
	Database   []string `json:"database"`
	Generated  []string `json:"generated"`
	Reasons    []string `json:"reasons"`
	Full       bool     `json:"full"`
	// Specs are the Playwright specs the change reaches, nearest first.
	Specs      []BrowserSpec `json:"browser_specs"`
	StaleMocks []StaleMock   `json:"stale_mocks"`
	files      []string
}

func (p *Project) widen(reason string) {
	p.Full = true
	if !slices.Contains(p.Reasons, reason) {
		p.Reasons = append(p.Reasons, reason)
	}
}

// Analyze expands static import edges, manifest consumers and shared contracts.
func Analyze(ctx context.Context, repos []setup.RepoComponent, base string) ([]Project, error) {
	result := make([]Project, len(repos))
	shared := false
	for i, r := range repos {
		p := &result[i]
		p.Root, p.Path = r.AbsPath, r.Path
		if err := p.scan(ctx, r.ModulePath, base); err != nil {
			return nil, fmt.Errorf("%s: %w", p.Path, err)
		}
		p.browser(ctx, base)
		p.direct()
		if len(p.API)+len(p.Database)+len(p.Generated) > 0 {
			shared = true
		}
	}
	if shared {
		for i := range result {
			result[i].widen("shared API, database or generated contract")
		}
	}
	propagate(result, repos)
	for i := range result {
		p := &result[i]
		if p.Full {
			p.Affected = nil
			for _, file := range p.files {
				if verifygate.IsSource(file) {
					p.Affected = append(p.Affected, file)
				}
			}
		}
		p.Affected = unique(p.Affected)
		for _, file := range p.Affected {
			if path.Ext(file) == ".go" {
				p.GoPackages = append(p.GoPackages, path.Dir(file))
			}
			if script(file) {
				p.TSModules = append(p.TSModules, file)
			}
		}
		p.GoPackages = unique(p.GoPackages)
		p.API, p.Database = unique(p.API), unique(p.Database)
	}
	return result, nil
}

func propagate(result []Project, repos []setup.RepoComponent) {
	active := map[string]bool{}
	for i, p := range result {
		if p.Full || len(p.Affected) > 0 {
			active[repos[i].Name] = true
		}
	}
	deps := setup.MapCrossRepoDeps(repos)
	for changed := true; changed; {
		changed = false
		for _, edge := range deps {
			if !active[edge.Target] {
				continue
			}
			for i, r := range repos {
				if r.Name == edge.Source && !result[i].Full {
					result[i].widen("depends on " + edge.Target + " (" + edge.Type + ")")
					active[r.Name] = true
					changed = true
				}
			}
		}
	}
}

func (p *Project) scan(ctx context.Context, module, base string) error {
	present, deleted, err := verifygate.WorkTreeStatus(ctx, p.Root)
	if err != nil {
		return fmt.Errorf("git status: %w", err)
	}
	names := append(present, deleted...)
	if base != "" {
		ref, err := gitOutput(ctx, p.Root, "rev-parse", "--verify", "--end-of-options", base+"^{commit}")
		if err != nil {
			return fmt.Errorf("base ref %q not found: %w", base, err)
		}
		diff, err := gitOutput(ctx, p.Root, "diff", "--name-only", "--no-renames", "--no-ext-diff", "-z", strings.TrimSpace(ref), "--")
		if err != nil {
			return err
		}
		names = strings.Split(diff, "\x00")
		untracked, err := gitOutput(ctx, p.Root, "ls-files", "-z", "--others", "--exclude-standard")
		if err != nil {
			return err
		}
		names = append(names, strings.Split(untracked, "\x00")...)
	}
	for _, name := range names {
		if productFile(name) {
			p.Changed = append(p.Changed, name)
		}
	}
	p.Changed = unique(p.Changed)
	list, err := gitOutput(ctx, p.Root, "ls-files", "-z", "--cached", "--others", "--exclude-standard")
	if err != nil {
		return err
	}
	for _, name := range strings.Split(list, "\x00") {
		if productFile(name) {
			p.files = append(p.files, name)
		}
	}
	p.files = unique(p.files)
	if len(p.Changed) == 0 {
		return nil
	}
	for _, file := range p.Changed {
		info, err := os.Lstat(filepath.Join(p.Root, file))
		if err != nil || !info.Mode().IsRegular() {
			p.widen("removed or non-regular file: " + file)
		}
		p.contract(file)
		if verifygate.IsSource(file) {
			p.Affected = append(p.Affected, file)
		} else if !slices.Contains([]string{".md", ".rst"}, path.Ext(file)) {
			p.widen("unresolved dependency: " + file)
		}
	}
	if p.Full || len(p.Affected) == 0 {
		return nil
	}
	p.followImports(module)
	return nil
}

func gitOutput(ctx context.Context, root string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = root
	data, err := cmd.Output()
	return string(data), err
}

var ignoredRoots = []string{".autopus", ".claude", ".codex", ".agents", ".omp", ".opencode", ".gemini", "node_modules", "vendor"}

func productFile(file string) bool {
	first, _, _ := strings.Cut(file, "/")
	return file != "" && !slices.Contains(ignoredRoots, first)
}

func unique(list []string) []string {
	slices.Sort(list)
	return slices.Compact(list)
}
