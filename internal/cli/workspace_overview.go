package cli

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/spf13/cobra"

	"github.com/insajin/autopus-adk/pkg/adapter"
	"github.com/insajin/autopus-adk/pkg/workstate"
)

type workspaceSummary struct {
	Path       string               `json:"path"`
	Branch     string               `json:"branch"`
	Head       string               `json:"head"`
	Tree       string               `json:"tree"`
	Version    string               `json:"version"`
	Harness    string               `json:"harness"`
	CI         workspaceObservation `json:"ci"`
	Deployment workspaceObservation `json:"deployment"`
	Tasks      string               `json:"tasks"`
}

type workspaceObservation struct {
	Status         string `json:"status"`
	SHA            string `json:"sha,omitempty"`
	ObservedAt     string `json:"observed_at,omitempty"`
	ObservedStatus string `json:"observed_status,omitempty"`
}

func newWorkspaceCmd() *cobra.Command {
	var dir, only, format string
	var jsonOutput bool
	run := func(cmd *cobra.Command, _ []string) error {
		jsonMode, err := resolveJSONMode(jsonOutput, format)
		if err != nil {
			return err
		}
		rows, err := workspaceOverview(doctorCommandContext(cmd), dir, only)
		if err != nil {
			if jsonMode {
				return writeJSONResultAndExit(cmd, jsonStatusError, err, "workspace_invalid", map[string]any{}, nil, nil)
			}
			return err
		}
		if jsonMode {
			return writeJSONResult(cmd, jsonStatusOK, map[string]any{"repositories": rows, "source": "local"}, nil, nil)
		}
		return renderWorkspaceOverview(cmd.OutOrStdout(), rows)
	}
	cmd := &cobra.Command{Use: "workspace", Short: "Inspect local workspace repositories and recorded evidence", Args: cobra.NoArgs, RunE: run}
	status := &cobra.Command{Use: "status", Short: "Show Git, release, harness, CI, deployment and task status", Args: cobra.NoArgs, RunE: run,
		Long: "Read root and direct Git repositories plus .autopus/workspace.yaml repositories. CI and deployment are local observations from .autopus/runtime/workspace/{ci,deployment}.json (sha, status, observed_at); mismatch means a different commit. No network requests."}
	cmd.PersistentFlags().StringVar(&dir, "dir", ".", "Workspace root")
	cmd.PersistentFlags().StringVar(&only, "only", "", "Repository paths or unique names (comma separated)")
	cmd.PersistentFlags().BoolVar(&jsonOutput, "json", false, "Output as JSON")
	cmd.PersistentFlags().StringVar(&format, "format", "text", "Output format (text|json)")
	cmd.AddCommand(status)
	return cmd
}

func workspaceOverview(ctx context.Context, dir, only string) ([]workspaceSummary, error) {
	targets, err := workspaceRepositories(dir)
	if err != nil {
		return nil, err
	}
	targets, err = filterWorkspaceTargets(targets, only)
	if err != nil {
		return nil, err
	}
	if len(targets) == 0 {
		return nil, fmt.Errorf("no Git repositories in %s", dir)
	}
	rows := make([]workspaceSummary, 0, len(targets))
	for _, target := range targets {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		rows = append(rows, workspaceRepoSummary(ctx, target))
	}
	return rows, ctx.Err()
}

func workspaceRepoSummary(ctx context.Context, target workspaceUpdateTarget) workspaceSummary {
	root := target.AbsPath
	git := func(args ...string) string {
		value, err := updateGit(ctx, root, args...)
		if err != nil || value == "" {
			return "unknown"
		}
		return value
	}
	head := git("rev-parse", "--verify", "HEAD")
	branch := git("symbolic-ref", "-q", "--short", "HEAD")
	if branch == "unknown" && head != "unknown" {
		branch = "detached"
	}
	row := workspaceSummary{Path: target.Path, Branch: branch, Head: head, Version: git("describe", "--tags", "--exact-match", "HEAD"), Tree: "unknown", Harness: workspaceHarnessVersions(root), Tasks: "unknown",
		CI: workspaceEvidence(root, "ci", head), Deployment: workspaceEvidence(root, "deployment", head)}
	if status, err := updateGit(ctx, root, "-c", "core.fsmonitor=false", "status", "--porcelain=v1", "--untracked-files=normal", "--ignore-submodules=all"); err == nil {
		row.Tree = "clean"
		if status != "" {
			row.Tree = "dirty"
		}
	}
	if tasks, err := workstate.Inspect(ctx, root); err == nil {
		var active []string
		for _, task := range tasks {
			if task.Status == "completed" || task.Status == "released" {
				continue
			}
			label := task.ID + "=" + task.Status
			if task.Stale {
				label += "*"
			}
			active = append(active, label)
		}
		row.Tasks = "none"
		if len(active) > 0 {
			row.Tasks = strings.Join(active, ",")
		}
	}
	return row
}

// The release tag and the installed generator are different observations;
// a mixed set of generator versions must remain visible.
func workspaceHarnessVersions(root string) string {
	versions := map[string]bool{}
	for _, platform := range lifecyclePlatformCatalog {
		name := platform.name
		var manifest struct {
			Platform  string `json:"platform"`
			Generator string `json:"generator"`
		}
		if workspaceReadRecord(root, filepath.Join(".autopus", name+"-manifest.json"), &manifest) && manifest.Platform == name && manifest.Generator != "" {
			versions[manifest.Generator] = true
		}
	}
	var values []string
	for version := range versions {
		values = append(values, version)
	}
	if len(values) == 0 {
		return "unknown"
	}
	sort.Strings(values)
	return strings.Join(values, ",")
}

func workspaceReadRecord(root, rel string, dst any) bool {
	path, err := adapter.SafeWorkspacePath(root, rel)
	if err != nil {
		return false
	}
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > 1<<20 {
		return false
	}
	file, err := os.Open(path)
	if err != nil {
		return false
	}
	defer file.Close()
	opened, err := file.Stat()
	if err != nil || !os.SameFile(info, opened) {
		return false
	}
	data, err := io.ReadAll(io.LimitReader(file, (1<<20)+1))
	return err == nil && len(data) <= 1<<20 && json.Unmarshal(data, dst) == nil
}

func workspaceEvidence(root, kind, head string) workspaceObservation {
	unknown := workspaceObservation{Status: "unknown"}
	var record workspaceObservation
	rel := filepath.Join(".autopus", "runtime", "workspace", kind+".json")
	if !workspaceReadRecord(root, rel, &record) || head == "unknown" {
		return unknown
	}
	at, err := time.Parse(time.RFC3339, record.ObservedAt)
	if err != nil || at.After(time.Now().Add(5*time.Minute)) {
		return unknown
	}
	if _, err := hex.DecodeString(record.SHA); err != nil || len(record.SHA) != len(head) {
		return unknown
	}
	switch record.Status {
	case "success", "failure", "failed", "queued", "pending", "running", "in_progress", "cancelled", "skipped", "inactive", "error":
	default:
		return unknown
	}
	record.ObservedStatus = ""
	if !strings.EqualFold(record.SHA, head) {
		record.ObservedStatus = record.Status
		record.Status = "mismatch"
	}
	return record
}

func renderWorkspaceOverview(out io.Writer, rows []workspaceSummary) error {
	table := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
	fmt.Fprintln(table, "Repository\tBranch\tHEAD\tTree\tTag\tADK\tCI (local)\tDeployment (local)\tTasks")
	for _, r := range rows {
		values := []string{r.Path, r.Branch, r.Head[:min(12, len(r.Head))], r.Tree, r.Version, r.Harness, r.CI.Status, r.Deployment.Status, r.Tasks}
		for i, value := range values {
			values[i] = terminalSafe(value)
			if i > 0 && value == "unknown" {
				values[i] = "알 수 없음"
			}
		}
		fmt.Fprintln(table, strings.Join(values, "\t"))
	}
	return table.Flush()
}
