package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/insajin/autopus-adk/pkg/config"
	"github.com/spf13/cobra"
)

const installedCanaryTask = "installed-canary"

func newDoctorOMPCanaryCmd() *cobra.Command {
	var dir string
	cmd := &cobra.Command{Use: "omp-canary", Args: cobra.NoArgs, Short: "Verify installed OMP through local RPC and issue a private context receipt",
		RunE: func(cmd *cobra.Command, _ []string) error {
			root, err := filepath.Abs(dir)
			if err != nil {
				return err
			}
			ctx, cancel := context.WithTimeout(doctorCommandContext(cmd), 90*time.Second)
			defer cancel()
			receipt, err := issueOMPCanary(ctx, root)
			if err != nil {
				return fmt.Errorf("OMP install unverified: %w", err)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Verified %s: %s\n", receipt.Capabilities.Version, WorkflowContextReceiptRelativePath(receipt.TaskID, receipt.SessionID))
			return nil
		}}
	cmd.AddCommand(newCanaryMaintenance("status", &dir), newCanaryMaintenance("refresh", &dir), newCanaryMaintenance("prune", &dir))
	cmd.PersistentFlags().StringVar(&dir, "dir", ".", "Project root containing autopus.yaml")
	return cmd
}

func issueOMPCanary(ctx context.Context, root string) (WorkflowContextRuntimeReceipt, error) {
	var empty WorkflowContextRuntimeReceipt
	if err := requireHarnessProject(root); err != nil {
		return empty, err
	}
	state := readOMPContextDoctorReceipt(root, time.Now())
	if state.Count >= ompContextDoctorMaxReceipts {
		return empty, errors.New("OMP receipt store full; archive previous receipts before retrying")
	}
	if state.Status == "invalid" {
		return empty, errors.New("unsafe or invalid OMP receipt store")
	}
	cfg, err := config.LoadPreview(root)
	if err != nil {
		return empty, err
	}
	policy, selected, err := workflowContextPolicyFromConfig(cfg)
	if err != nil || !selected || policy.HistoryMode != config.OMPContextHistoryActive || policy.MemoryMode != config.OMPContextMemoryOff {
		return empty, errors.New("select an active OMP context policy with memory off")
	}
	path, err := exec.LookPath("omp")
	if err != nil {
		return empty, errors.New("OMP executable not found on PATH")
	}
	executable, identity, err := canonicalPipelineOMPExecutable(path)
	if err != nil {
		return empty, err
	}
	backend := pipelineOMPBackendConfig{Executable: executable, executableID: identity}
	version, err := probePipelineOMPActiveVersion(ctx, backend, pipelineOMPActiveCurrentRuntimeHooks{})
	if err != nil {
		return empty, err
	}
	input := buildOMPContextDoctorInput(ctx, root, cfg, newOMPModelDoctorExecRunner())
	if reason := ompContextDoctorCurrentFailure(input.Current); reason != "" || version != input.Current.Version {
		return empty, fmt.Errorf("installed OMP identity or settings failed verification (%s)", reason)
	}
	receipt, err := runOMPCanaryRPC(ctx, backend, version, policy)
	if err != nil {
		return empty, err
	}
	current, err := exec.LookPath("omp")
	if err != nil {
		return empty, errors.New("OMP executable disappeared")
	}
	if err := verifyPipelineOMPExecutable(executable, identity); err != nil {
		return empty, err
	}
	resolved, err := filepath.EvalSymlinks(current)
	if err != nil || resolved != executable {
		return empty, errors.New("OMP executable selection changed")
	}
	updated, err := config.LoadPreview(root)
	if err != nil {
		return empty, err
	}
	active, ok, err := workflowContextPolicyFromConfig(updated)
	if err != nil || !ok || canaryOptionsDigest(identity, active) != canaryOptionsDigest(identity, policy) {
		return empty, errors.New("OMP policy changed during verification")
	}
	if ctx.Err() != nil {
		return empty, ctx.Err()
	}
	receipt.WorkspaceID = workflowContextRuntimeHash(root)[7:]
	receipt.OptionsHash = canaryOptionsDigest(identity, policy)
	receipt.CanaryDigest = installedCanaryDigest(receipt)
	input.Receipt = ompContextDoctorReceiptState{Status: "valid", Freshness: "fresh", Receipt: receipt}
	if !validOMPContextDoctorReceipt(receipt) || checkOMPContextDoctor(input).Status != "supported" {
		return empty, errors.New("incomplete installed-canary evidence")
	}
	if err := (WorkflowContextReceiptWriter{WorkspaceRoot: root}).Write(receipt); err != nil {
		return empty, err
	}
	return receipt, nil
}

func canaryOptionsDigest(identity pipelineOMPExecutableIdentity, policy WorkflowContextEffectivePolicy) string {
	body, _ := json.Marshal(policy)
	return workflowContextRuntimeHash(string(identity.digest[:]) + string(body))
}

func installedCanaryDigest(r WorkflowContextRuntimeReceipt) string {
	r.CanaryDigest = ""
	body, _ := json.Marshal(r)
	return workflowContextRuntimeHash(string(body))
}

func matchesInstalledCanary(root string, policy WorkflowContextEffectivePolicy, r WorkflowContextRuntimeReceipt) bool {
	absolute, err := filepath.Abs(root)
	if err != nil || r.TaskID != installedCanaryTask || r.WorkspaceID != workflowContextRuntimeHash(absolute)[7:] || r.CanaryDigest != installedCanaryDigest(r) {
		return false
	}
	path, err := exec.LookPath("omp")
	if err != nil {
		return false
	}
	_, identity, err := canonicalPipelineOMPExecutable(path)
	return err == nil && r.OptionsHash == canaryOptionsDigest(identity, policy)
}
