package cli

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/insajin/autopus-adk/pkg/config"
)

type workspaceUpdateTarget struct {
	Name    string
	Path    string
	AbsPath string
}

type workspaceUpdateSkip struct {
	Path   string
	Reason string
}

func runWorkspaceUpdate(cmd *cobra.Command, dir, only string, yes, preview bool, statusLine string) error {
	if !preview && !yes {
		return fmt.Errorf("workspace 업데이트는 여러 리포에 쓰기 때문에 --yes 또는 --auto가 필요합니다 (--plan으로 먼저 확인 가능, 현재 repo만이면 --local)")
	}
	if err := validateStatusLineMode(statusLine); err != nil {
		return err
	}

	targets, skips, err := collectWorkspaceUpdateTargets(dir, only)
	if err != nil {
		return err
	}

	out := cmd.OutOrStdout()
	mode := "update"
	if preview {
		mode = "update plan"
	}
	fmt.Fprintf(out, "Workspace %s: %d target(s)", mode, len(targets))
	if len(skips) > 0 {
		fmt.Fprintf(out, ", %d skipped", len(skips))
	}
	fmt.Fprintln(out)
	for _, skip := range skips {
		fmt.Fprintf(out, "  - %s skipped: %s\n", skip.Path, skip.Reason)
	}

	if !preview {
		if err := preflightWorkspaceUpdateTargets(cmd, targets, statusLine); err != nil {
			return err
		}
	}

	processed := 0
	var applied []appliedWorkspaceUpdate
	for _, target := range targets {
		fmt.Fprintf(out, "\n[%s] %s\n", target.Path, target.AbsPath)
		configSnapshot, err := captureWorkspaceConfigSnapshot(target.AbsPath, preview)
		if err != nil {
			if rollbackErr := rollbackAppliedWorkspaceUpdates(applied); rollbackErr != nil {
				return fmt.Errorf("%s config snapshot failed: %w; rollback failed: %v", target.Path, err, rollbackErr)
			}
			return fmt.Errorf("%s config snapshot failed: %w", target.Path, err)
		}
		beforeTransactions, err := committedTransactionSet(target.AbsPath, preview)
		if err != nil {
			if rollbackErr := rollbackAppliedWorkspaceUpdates(applied); rollbackErr != nil {
				return fmt.Errorf("%s transaction scan failed: %w; rollback failed: %v", target.Path, err, rollbackErr)
			}
			return fmt.Errorf("%s transaction scan failed: %w", target.Path, err)
		}
		if updateErr := runNestedUpdateCommand(cmd, target, yes, preview, statusLine); updateErr != nil {
			currentJournals, scanErr := newCommittedTransactions(target.AbsPath, beforeTransactions, preview)
			current := appliedWorkspaceUpdate{
				Target:         target,
				Journals:       currentJournals,
				ConfigSnapshot: configSnapshot,
			}
			rollbackErr := rollbackWorkspaceUpdateWithCurrent(applied, current)
			if scanErr != nil {
				updateErr = fmt.Errorf("%w; transaction scan failed: %v", updateErr, scanErr)
			}
			if rollbackErr != nil {
				return fmt.Errorf("%s 업데이트 실패: %w; rollback failed: %v", target.Path, updateErr, rollbackErr)
			}
			return fmt.Errorf("%s 업데이트 실패: %w", target.Path, updateErr)
		}
		newTransactions, err := newCommittedTransactions(target.AbsPath, beforeTransactions, preview)
		if err != nil {
			current := appliedWorkspaceUpdate{Target: target, ConfigSnapshot: configSnapshot}
			if rollbackErr := rollbackWorkspaceUpdateWithCurrent(applied, current); rollbackErr != nil {
				return fmt.Errorf("%s transaction scan failed: %w; rollback failed: %v", target.Path, err, rollbackErr)
			}
			return fmt.Errorf("%s transaction scan failed: %w", target.Path, err)
		}
		if !preview {
			applied = append(applied, appliedWorkspaceUpdate{
				Target:         target,
				Journals:       newTransactions,
				ConfigSnapshot: configSnapshot,
			})
		}
		processed++
	}

	if preview {
		fmt.Fprintf(out, "\nWorkspace update plan complete: %d repo(s) planned\n", processed)
		return nil
	}
	fmt.Fprintf(out, "\nWorkspace update complete: %d repo(s) updated\n", processed)
	return nil
}

func collectWorkspaceUpdateTargets(dir, only string) ([]workspaceUpdateTarget, []workspaceUpdateSkip, error) {
	components, err := detectWorkspaceComponents(dir)
	if err != nil {
		return nil, nil, err
	}
	return selectWorkspaceTargets(components, only)
}

func selectWorkspaceTargets(components []workspaceUpdateTarget, only string) ([]workspaceUpdateTarget, []workspaceUpdateSkip, error) {
	filtered, err := filterWorkspaceTargets(components, only)
	if err != nil {
		return nil, nil, err
	}
	var targets []workspaceUpdateTarget
	var skips []workspaceUpdateSkip
	for _, target := range filtered {
		if !hasAutopusConfig(target.AbsPath) {
			skips = append(skips, workspaceUpdateSkip{
				Path:   target.Path,
				Reason: "missing autopus.yaml",
			})
			continue
		}
		targets = append(targets, target)
	}

	return targets, skips, nil
}

func preflightWorkspaceUpdateTargets(cmd *cobra.Command, targets []workspaceUpdateTarget, statusLine string) error {
	ctx := cmd.Context()
	if ctx == nil {
		ctx = context.Background()
	}
	for _, target := range targets {
		if err := preflightWorkspaceTargetBehind(ctx, cmd, target, statusLine); err != nil {
			return fmt.Errorf("%s 사전 검증 실패: %w", target.Path, err)
		}
	}
	return nil
}

func preflightWorkspaceUpdateTarget(ctx context.Context, cmd *cobra.Command, target workspaceUpdateTarget, statusLine string) error {
	cfg, err := config.LoadPreview(target.AbsPath)
	if err != nil {
		return fmt.Errorf("설정 로드 실패: %w", err)
	}
	appendDetectedPlatforms(cfg)
	// Keep migrations in memory until every workspace target passes preflight.
	if _, migrateErr := config.MigrateOrchestraConfig(cfg); migrateErr != nil {
		return fmt.Errorf("orchestra 마이그레이션 실패: %w", migrateErr)
	}
	// Apply reports ownership inspection errors from the real target.
	_, _ = migrateLegacyCodexSupervisorPolicy(target.AbsPath, cfg)
	if _, statusErr := applyStatusLineMode(cmd, target.AbsPath, cfg, statusLine, false); statusErr != nil {
		return statusErr
	}
	effectiveCfg := applyFlagCC21Overrides(cfg, globalFlagsFromContext(cmd.Context()))
	for _, platform := range cfg.Platforms {
		if _, supported := lookupPlatformDescriptor(platform); !supported {
			continue
		}
		fmt.Fprintf(cmd.OutOrStdout(), "  → Checking [%s] %s...\n", target.Path, updatePlatformLabel(platform))
		if _, _, previewErr := buildPlatformPreview(ctx, target.AbsPath, effectiveCfg, platform); previewErr != nil {
			return previewErr
		}
	}
	return nil
}

func runNestedUpdateCommand(parent *cobra.Command, target workspaceUpdateTarget, yes, preview bool, statusLine string) error {
	args := appendAllowBehind(parent, []string{"update", "--dir", target.AbsPath, "--local"})
	if enabled, _ := parent.Flags().GetBool("doctor"); enabled {
		args = append(args, "--doctor")
	}
	if preview {
		args = append(args, "--plan")
	}
	if yes {
		args = append(args, "--yes")
	}
	if statusLine != "" {
		args = append(args, "--statusline-mode", statusLine)
	}

	nested := NewRootCmd()
	nested.SetArgs(args)
	nested.SetOut(parent.OutOrStdout())
	nested.SetErr(parent.ErrOrStderr())
	if in := parent.InOrStdin(); in != nil {
		nested.SetIn(in)
	}
	if parent.Context() != nil {
		nested.SetContext(parent.Context())
	}
	return nested.Execute()
}
