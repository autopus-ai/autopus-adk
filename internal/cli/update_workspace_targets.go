package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/insajin/autopus-adk/pkg/setup"
)

func detectWorkspaceComponents(dir string) ([]workspaceUpdateTarget, error) {
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}

	targets, err := workspaceRepositories(absDir)
	if err != nil || len(targets) > 0 {
		return targets, err
	}

	return []workspaceUpdateTarget{{
		Name:    filepath.Base(absDir),
		Path:    ".",
		AbsPath: absDir,
	}}, nil
}

func shouldAutoWorkspaceUpdate(dir string) bool {
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return false
	}
	if _, err := os.Lstat(filepath.Join(absDir, ".autopus", "workspace.yaml")); !os.IsNotExist(err) {
		return true
	}
	if !hasWorkspacePolicy(absDir) {
		return false
	}
	info := setup.DetectMultiRepo(absDir)
	return info != nil && len(info.Components) >= 2
}

func hasWorkspacePolicy(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, ".autopus", "project", "workspace.md"))
	return err == nil
}

func parseWorkspaceOnly(only string) []string {
	var filters []string
	for _, raw := range strings.Split(only, ",") {
		filter := filepath.ToSlash(strings.TrimSpace(raw))
		if filter == "" {
			continue
		}
		filters = append(filters, filter)
	}
	return filters
}

func workspaceRepositories(dir string) ([]workspaceUpdateTarget, error) {
	repos, err := setup.ConfiguredWorkspaceRepositories(dir)
	if err != nil {
		return nil, err
	}
	targets := make([]workspaceUpdateTarget, 0, len(repos))
	for _, repo := range repos {
		targets = append(targets, workspaceUpdateTarget{Name: repo.Name, Path: repo.Path, AbsPath: repo.AbsPath})
	}
	return targets, nil
}

// An ambiguous short name must never select multiple update destinations.
func filterWorkspaceTargets(components []workspaceUpdateTarget, only string) ([]workspaceUpdateTarget, error) {
	if only == "" {
		return components, nil
	}
	filters := parseWorkspaceOnly(only)
	if len(filters) == 0 {
		return nil, fmt.Errorf("--only requires a repository name")
	}
	selected := map[string]bool{}
	for _, filter := range filters {
		match := ""
		for _, component := range components {
			if filter != component.Name && strings.TrimPrefix(filter, "./") != component.Path {
				continue
			}
			if match != "" {
				return nil, fmt.Errorf("ambiguous --only target %q: use ./path", filter)
			}
			match = component.Path
		}
		if match == "" {
			return nil, fmt.Errorf("--only 대상 %q을 찾을 수 없습니다", filter)
		}
		selected[match] = true
	}
	var targets []workspaceUpdateTarget
	for _, component := range components {
		if selected[component.Path] {
			targets = append(targets, component)
		}
	}
	return targets, nil
}

func hasAutopusConfig(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, "autopus.yaml"))
	return err == nil
}

func resolveUpdateTargets(dir string, args []string, localFlag, workspaceFlag bool, workspaceOnly string) (bool, string, error) {
	if len(args) > 0 {
		switch target := strings.TrimSpace(args[0]); target {
		case "", ".", "local":
			localFlag = true
		case "all", "workspace":
			workspaceFlag = true
		default:
			workspaceFlag = true
			workspaceOnly = target
		}
	}
	if localFlag && (workspaceFlag || workspaceOnly != "") {
		return false, "", fmt.Errorf("--local은 workspace 대상 지정과 함께 사용할 수 없습니다")
	}
	if workspaceOnly != "" {
		workspaceFlag = true
	}
	if !localFlag && !workspaceFlag && shouldAutoWorkspaceUpdate(dir) {
		workspaceFlag = true
	}
	return workspaceFlag, workspaceOnly, nil
}
