package cli

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	qacompile "github.com/insajin/autopus-adk/pkg/qa/compile"
	"github.com/insajin/autopus-adk/pkg/qa/hunt"
	"github.com/insajin/autopus-adk/pkg/qa/scenario"
	"github.com/insajin/autopus-adk/pkg/qa/testscenario"
	"github.com/insajin/autopus-adk/pkg/verifygate"
	"github.com/spf13/cobra"
)

const proofSchema = "autopus.qa-proof.v1"
const proofFile = "proof.json"

type qaProof struct {
	Schema   string `json:"schema"`
	Scope    string `json:"scope"`
	Spec     string `json:"spec,omitempty"`
	Internal string `json:"internal,omitempty"`
}

func newQAProofCmd() *cobra.Command {
	var dir, internal string
	cmd := &cobra.Command{
		Use: "proof [INTENT-ID]", Short: "Verify actual scenario and exploration evidence for this working tree",
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			root, err := filepath.Abs(dir)
			if err != nil {
				return err
			}
			ctx := cmd.Context()
			lock, err := qaStateLock(ctx, root)
			if err != nil {
				return err
			}
			defer func() { _ = lock.Unlock() }()
			scope, err := proofScope(ctx, root)
			if err != nil {
				return err
			}
			rec := qaProof{Schema: proofSchema, Scope: scope, Internal: strings.TrimSpace(internal)}
			if len(args) == 1 {
				rec.Spec = args[0]
			}
			if (rec.Spec == "") == (rec.Internal == "") {
				return errors.New("provide one intent ID or --internal with a reason")
			}
			if err := rec.validate(ctx, root, cmd); err != nil {
				return err
			}
			if err := saveQAState(root, proofFile, rec); err != nil {
				return err
			}
			if rec.Internal != "" {
				fmt.Fprintln(cmd.OutOrStdout(), "QA not applicable: internal change recorded")
			} else {
				fmt.Fprintln(cmd.OutOrStdout(), "QA proof passed", rec.Spec)
			}
			return nil
		}}
	cmd.Flags().StringVar(&dir, "project-dir", ".", "Project directory")
	cmd.Flags().StringVar(&internal, "internal", "", "Explain why this change has no runnable surface (not accepted for detected entry points or risk)")
	return cmd
}

func (p qaProof) validate(ctx context.Context, root string, cmd *cobra.Command) error {
	if p.Internal != "" {
		b := verifygate.BehaviorChange(ctx, root)
		if b.Unmeasured || verifygate.QASurface(b.Paths) || p.Spec != "" {
			return errors.New("runnable or risky change requires scenario evidence")
		}
		return nil
	}
	if p.Spec == "" {
		return errors.New("missing intent")
	}
	rows, err := intentCriteria(root, []string{p.Spec}, "")
	if err != nil {
		return err
	}
	if _, err := verifyQAExecProof(ctx, root); err != nil {
		return err
	}
	docs, err := testscenario.LoadDir(root)
	if err != nil {
		return err
	}
	covered := map[string]bool{}
	for _, doc := range docs {
		if doc.Spec != p.Spec {
			continue
		}
		for _, c := range doc.Cases {
			if err := checkCaseProof(root, p.Scope, doc.Spec, c); err != nil {
				return fmt.Errorf("%s/%s: %w", c.Ac, c.ID, err)
			}
			covered[c.Ac] = true
			if cmd != nil {
				fmt.Fprintln(cmd.OutOrStdout(), c.Ac, c.ID, "passed")
			}
		}
	}
	for _, r := range rows {
		if !covered[r.AC] || len(r.Issues) > 0 {
			return fmt.Errorf("%s missing or invalid scenario coverage", r.AC)
		}
	}
	return verifyHuntReceipt(root, p.Scope)
}

func checkCaseProof(root, scope, spec string, c testscenario.Case) error {
	switch c.Automation.Type {
	case testscenario.AutomationExec:
		return nil // Every exec job was checked, including its spec and AC.
	case testscenario.AutomationGUI:
		list, err := scenario.LoadDir(root)
		if err != nil {
			return err
		}
		for _, s := range list {
			if s.ID == c.Automation.Scenario {
				var screens []string
				for _, screen := range s.Screens {
					screens = append(screens, screen.ID)
				}
				if len(screens) == 0 {
					return errors.New("no screens to verify")
				}
				return verifyJourneyReceipt(root, scope, s.Journey, s.ID, screens...)
			}
		}
		return errors.New("missing GUI scenario")
	case testscenario.AutomationCommand:
		return verifyJourneyReceipt(root, scope, qacompile.CommandJourneyID(spec, c, root), "")
	default:
		return errors.New("manual scenario remains unverified")
	}
}

func verifyHuntReceipt(root, scope string) error {
	var r huntReceipt
	if err := readQAState(root, huntProofFile, proofSchema, &r); err != nil || r.Scope != scope || !r.Complete {
		return errors.New("missing, stale or unsuccessful exploration: run auto qa hunt verify --explored '<actions and observations>'")
	}
	findings, bad, err := hunt.Load(root)
	if err != nil || len(bad) != 0 || len(findings) != r.Count {
		return errors.New("invalid or changed findings")
	}
	for _, f := range findings {
		if f.Status != hunt.NotReproduced {
			return fmt.Errorf("unresolved finding %s", f.ID)
		}
	}
	return nil
}
