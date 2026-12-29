package cli

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"

	"github.com/spf13/cobra"
)

const proofInstructions = "Run auto qa hunt verify --explored '<actions and observations>' after exploration, then auto qa proof <id> for this tree. Only for an internal change with no runnable or sensitive surface, record auto qa proof --internal '<reason>'."

// Check even cached passes, without spending the build retry budget. A
// missing proof remains unverified after the bounded reminders.
func checkPendingQA(cmd *cobra.Command, in stopHookInput, root string, out stopHookOutput) stopHookOutput {
	if readStopState(in.SessionID, "qa-pending") != followupTreeKey(root) {
		return out
	}
	err := currentQAProof(cmd.Context(), root)
	if err == nil {
		return out
	}
	note := "Full QA unverified: " + err.Error() + ". " + proofInstructions
	attempts, _ := strconv.Atoi(readStopState(in.SessionID, "qa-reminders"))
	if attempts >= verifyStopMaxBlocks || saveStopState(in.SessionID, "qa-reminders", strconv.Itoa(attempts+1)) != nil {
		out.SystemMessage = joinWarnings(out.SystemMessage, note)
		return out
	}
	out.Decision = "block"
	out.Reason = note
	return out
}

func currentQAProof(ctx context.Context, root string) error {
	var p qaProof
	err := readQAState(root, proofFile, proofSchema, &p)
	if err == nil {
		var scope string
		scope, err = proofScope(ctx, root)
		if err == nil && p.Scope != scope {
			err = errors.New("evidence is for a different tree")
		}
		if err == nil {
			err = p.validate(ctx, root, nil)
		}
	}
	return err
}

// Keep the build cache separate from the verdict consumed by review record.
// Revalidate on a cached build too: receipt writes do not change its tree hash.
func persistStopResult(root string, r lastRun) {
	if (r.Kind == lastPass || r.TestFirstGap != "") && readStopState(followupTreeKey(root), "qa-required") == r.ContentTree && r.ContentTree != "" {
		if err := currentQAProof(context.Background(), root); err != nil {
			r.Kind, r.TestFirstGap = lastUnverified, ""
			r.Result = "Full QA unverified: " + err.Error() + ". " + proofInstructions
		}
	}
	if data, err := json.Marshal(r); err == nil {
		_ = saveStopState(followupTreeKey(root), "last", string(data))
	}
}
