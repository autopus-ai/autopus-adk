package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/insajin/autopus-adk/pkg/adapter"
	"github.com/insajin/autopus-adk/pkg/privatedir"
	"github.com/spf13/cobra"
)

const canaryWindow = 2 * time.Hour

type canaryRecord struct {
	ID      string    `json:"id"`
	Version string    `json:"version"`
	Expires time.Time `json:"expires_at"`
	State   string    `json:"state"`
	Digest  string    `json:"-"`
}

func canaryAge(expiry, now time.Time, window time.Duration) string {
	if now.After(expiry) {
		return "expired"
	}
	if expiry.Sub(now) <= window {
		return "expiring"
	}
	return "fresh"
}

func newCanaryMaintenance(action string, dir *string) *cobra.Command {
	var id string
	var within time.Duration
	var apply, ifNeeded, asJSON bool
	cmd := &cobra.Command{Use: action, Args: cobra.NoArgs, Short: map[string]string{
		"status":  "List installed canary expiration times",
		"refresh": "Run a new live check, preserving historical records",
		"prune":   "Preview expired, owned receipts; --apply removes them",
	}[action]}
	cmd.Flags().StringVar(&id, "id", "", "Select one receipt session ID")
	cmd.Flags().DurationVar(&within, "within", canaryWindow, "Expiration warning window")
	cmd.Flags().BoolVar(&asJSON, "json", false, "Output JSON")
	if action == "refresh" {
		cmd.Flags().BoolVar(&ifNeeded, "if-needed", false, "Only check a missing, invalidated, expired or expiring installation")
	}
	if action == "prune" {
		cmd.Flags().BoolVar(&apply, "apply", false, "Confirm removal of the listed expired receipts")
	}
	cmd.RunE = func(cmd *cobra.Command, _ []string) error {
		root, err := filepath.Abs(*dir)
		if err != nil {
			return err
		}
		if err := requireHarnessProject(root); err != nil {
			return err
		}
		if within < 0 {
			return errors.New("negative expiration window")
		}
		now := time.Now().UTC()
		state := readOMPContextDoctorReceipt(root, now)
		if state.Status == "invalid" {
			return errors.New("unsafe or invalid OMP receipt store")
		}
		rows := []canaryRecord{}
		matched := false
		for _, r := range state.Installed {
			if id != "" && r.SessionID != id {
				continue
			}
			matched = true
			expires := r.Capabilities.CheckedAt.Add(ompContextDoctorFreshness)
			age := canaryAge(expires, now, within)
			if action == "prune" && age != "expired" {
				continue
			}
			rows = append(rows, canaryRecord{r.SessionID, r.Capabilities.Version, expires, age, r.CanaryDigest})
		}
		if id != "" && !matched {
			return errors.New("unknown installed-canary ID")
		}
		result := "status"
		switch action {
		case "refresh":
			result = "fresh"
			if !ifNeeded || len(rows) == 0 || rows[0].State != "fresh" || !currentCanaryMatches(root, rows[0].ID, state.Installed) {
				ctx, cancel := context.WithTimeout(doctorCommandContext(cmd), 90*time.Second)
				defer cancel()
				r, err := issueOMPCanary(ctx, root)
				if err != nil {
					return err
				}
				result = "refreshed"
				rows = []canaryRecord{{r.SessionID, r.Capabilities.Version, r.Capabilities.CheckedAt.Add(ompContextDoctorFreshness), "fresh", r.CanaryDigest}}
			}
		case "prune":
			result = "preview"
			if apply {
				for _, r := range rows {
					if err := removeExpiredCanary(cmd.Context(), root, r); err != nil {
						return err
					}
				}
				result = "pruned"
			}
		}
		if asJSON {
			return printJSON(cmd.OutOrStdout(), map[string]any{"result": result, "records": rows})
		}
		fmt.Fprintf(cmd.OutOrStdout(), "%s · %d receipt(s)\n", result, len(rows))
		for _, row := range rows {
			fmt.Fprintf(cmd.OutOrStdout(), "%s %s %s expires_at=%s\n", row.ID, row.Version, row.State, row.Expires.Format(time.RFC3339))
		}
		return nil
	}
	return cmd
}

func currentCanaryMatches(root, id string, receipts []WorkflowContextRuntimeReceipt) bool {
	cfg, err := loadHarnessConfigForDir(root, globalFlags{})
	if err != nil {
		return false
	}
	policy, ok, err := workflowContextPolicyFromConfig(cfg)
	if err != nil || !ok {
		return false
	}
	for _, r := range receipts {
		if r.SessionID == id {
			return matchesInstalledCanary(root, policy, r)
		}
	}
	return false
}

func removeExpiredCanary(ctx context.Context, root string, row canaryRecord) error {
	rel := WorkflowContextReceiptRelativePath(installedCanaryTask, row.ID)
	path, err := adapter.SafeWorkspacePath(root, rel)
	if err != nil {
		return err
	}
	for dir := root; ; dir = filepath.Dir(dir) {
		if _, err := os.Lstat(filepath.Join(dir, ".git")); !os.IsNotExist(err) {
			tracked, err := exec.CommandContext(ctx, "git", "-C", root, "ls-files", "--", rel).Output()
			if err != nil || len(tracked) > 0 {
				return errors.New("cannot prove OMP receipt is untracked")
			}
			break
		}
		if filepath.Dir(dir) == dir {
			break
		}
	}
	r, err := decodeOMPContextDoctorReceipt(path)
	if err != nil || r.CanaryDigest != row.Digest || installedCanaryDigest(r) != row.Digest || r.TaskID != installedCanaryTask ||
		r.Capabilities.ProbeSource != installedCanaryTask || r.WorkspaceID != workflowContextRuntimeHash(root)[7:] ||
		r.SessionID != row.ID || time.Since(r.Capabilities.CheckedAt) <= ompContextDoctorFreshness {
		return errors.New("refusing changed, foreign or unexpired receipt")
	}
	return privatedir.Remove(filepath.Dir(path), filepath.Base(path))
}
