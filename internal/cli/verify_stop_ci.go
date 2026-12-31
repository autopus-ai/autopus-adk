package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/insajin/autopus-adk/pkg/processprobe"
	"github.com/insajin/autopus-adk/pkg/verifyci"
	"github.com/insajin/autopus-adk/pkg/verifygate"
)

// A proof substitutes for the whole Go package command only. Keep the local
// build, edited tests, other toolchains, QA and the subsequent red comparison.
type stopCIResult struct {
	note string
	tree string
}

func (ci stopCIResult) key() string {
	if ci.tree == "" {
		return ""
	}
	return "\n" + ci.note
}

func stopCI(ctx context.Context, root string, changed []string, steps []verifygate.Step, budget time.Duration) ([]verifygate.Step, stopCIResult) {
	if len(steps) == 0 {
		return steps, stopCIResult{}
	}
	last := steps[len(steps)-1]
	if !last.GoTestJSON || last.CoveredLater || len(last.GoPackages) == 0 {
		return steps, stopCIResult{}
	}
	ctx, cancel := context.WithTimeout(ctx, min(20*time.Second, budget/10))
	defer cancel()
	local := func(reason string) ([]verifygate.Step, stopCIResult) {
		return steps, stopCIResult{note: "auto verify stop: using local Go packages: " + terminalSafe(reason)}
	}
	policy, on, err := verifyci.LocalPolicy(ctx, root)
	if err != nil {
		return local(err.Error())
	}
	if !on {
		return steps, stopCIResult{}
	}
	hidden, err := hiddenTrackedPaths(root)
	if err != nil || len(hidden) > 0 {
		return local("cannot establish all tracked file contents")
	}
	// Ignored Go sources and package inputs do not participate in ContentTree.
	ignored, err := gitBytes(root, "ls-files", "--others", "--ignored", "--exclude-standard", "-z", "--", "*.go", "go.mod", "go.sum", "go.work", "go.work.sum", "**/testdata/**")
	if err != nil || len(ignored) > 0 {
		return local("untracked ignored Go inputs or unknown inventory")
	}
	names, _ := verifygate.ChangedGoTests(root, changed)
	hasFocused := false
	for _, step := range steps {
		if step.GoTestJSON && step.CoveredLater {
			hasFocused = true
		}
	}
	if len(names) > 0 && !hasFocused {
		return local("local changed-test selection is unavailable")
	}
	tree := verifygate.ContentTree(ctx, root)
	if tree == "" {
		return local("local tree unavailable")
	}
	environment, err := verifyci.GoEnvironment(ctx, root)
	if err != nil {
		return local("cannot establish matching Go environment: " + err.Error())
	}
	if err := checkGoInputs(ctx, root, last.GoPackages); err != nil {
		return local(err.Error())
	}
	evidence, err := verifyci.Verify(ctx, policy, tree, environment, last.GoPackages)
	if err != nil {
		return local(err.Error())
	}
	if verifygate.ContentTree(ctx, root) != tree {
		return local("tree changed during CI verification")
	}
	kept := steps[:len(steps)-1]
	for i := range kept {
		if kept[i].GoTestJSON {
			kept[i].CoveredLater = false
		}
	}
	if len(names) > 0 {
		evidence += fmt.Sprintf("; local changed tests: %s", strings.Join(names, ", "))
	}
	return kept, stopCIResult{note: terminalSafe(evidence), tree: tree}
}

// Go can compile ignored assets through go:embed, including in imported
// packages. Ask Go for the selected inputs rather than guessing extensions.
func checkGoInputs(ctx context.Context, root string, packages []string) error {
	args := []string{"list", "-deps", "-test", "-json=Dir,Standard,EmbedFiles,TestEmbedFiles,XTestEmbedFiles"}
	cmd := exec.CommandContext(ctx, "go", append(args, packages...)...)
	cmd.Dir = root
	output, err := processprobe.OutputLimited(cmd, 16<<20)
	if err != nil || len(output) == 0 {
		return errors.New("Go package inputs unavailable")
	}
	tracked, err := gitBytes(root, "ls-files", "--cached", "-z")
	if err != nil {
		return errors.New("cannot verify tracked inputs")
	}
	known := map[string]bool{}
	for _, f := range strings.Split(string(tracked), "\x00") {
		known[f] = true
	}
	dec := json.NewDecoder(bytes.NewReader(output))
	for {
		var pkg struct {
			Dir                                         string
			Standard                                    bool
			EmbedFiles, TestEmbedFiles, XTestEmbedFiles []string
		}
		err := dec.Decode(&pkg)
		if err == io.EOF {
			break
		}
		if err != nil {
			return errors.New("Go package inventory incomplete")
		}
		if pkg.Standard || len(pkg.EmbedFiles)+len(pkg.TestEmbedFiles)+len(pkg.XTestEmbedFiles) == 0 {
			continue
		}
		rel, err := filepath.Rel(root, pkg.Dir)
		if err != nil {
			return errors.New("unknown package directory")
		}
		if !filepath.IsLocal(rel) {
			continue
		}
		for _, group := range [][]string{pkg.EmbedFiles, pkg.TestEmbedFiles, pkg.XTestEmbedFiles} {
			for _, asset := range group {
				name := filepath.ToSlash(filepath.Join(rel, asset))
				if !known[name] {
					return fmt.Errorf("untracked Go embed input %q", name)
				}
			}
		}
	}
	return nil
}

// CI proves only package tests. A completed follow-up for another worktree
// (or a deduplicated review) cannot discharge this checkout's QA obligation.
func armCIProof(ctx context.Context, in stopHookInput, root string) error {
	key := followupTreeKey(root)
	if readStopState(in.SessionID, "qa-pending") == key || followupTierFor(verifygate.BehaviorChange(ctx, root)) != followupFull {
		return nil
	}
	if err := saveStopState(in.SessionID, "qa-reminders", "0"); err != nil {
		return err
	}
	return saveStopState(in.SessionID, "qa-pending", key)
}
