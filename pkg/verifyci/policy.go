package verifyci

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"regexp"
	"strings"

	"github.com/insajin/autopus-adk/pkg/cireport"
	"github.com/insajin/autopus-adk/pkg/processprobe"
)

var workflowFile = regexp.MustCompile(`^\.github/workflows/[A-Za-z0-9_.-]+\.ya?ml$`)
var digestPattern = regexp.MustCompile(`^[a-f0-9]{64}$`)

// LocalPolicy reads only the operator's private Git config. A checkout or
// repository-controlled include must never switch on remote verification.
func LocalPolicy(ctx context.Context, root string) (WorkflowTrust, bool, error) {
	var p WorkflowTrust
	cmd := exec.CommandContext(ctx, "git", "-C", root, "config", "--local", "--no-includes", "--get-all", "autopus.stopCI")
	data, err := processprobe.OutputLimited(cmd, 32<<10)
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() == 1 {
		return p, false, nil
	}
	if err != nil {
		return p, false, errors.New("cannot read local CI trust policy")
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if dec.Decode(&p) != nil || dec.Decode(new(any)) != io.EOF || !cireport.ValidRepo(p.Repository) || !workflowFile.MatchString(p.Workflow) || !digestPattern.MatchString(p.WorkflowSHA256) || p.Branch == "" || len(p.Checks) == 0 {
		return p, true, errors.New("invalid autopus.stopCI trust policy")
	}
	seen := map[string]bool{}
	for _, name := range p.Checks {
		if name == "" || strings.TrimSpace(name) != name || seen[name] || strings.ContainsAny(name, "\r\n\x00") {
			return p, true, errors.New("invalid trusted check name")
		}
		seen[name] = true
	}
	origin, err := exec.CommandContext(ctx, "git", "-C", root, "remote", "get-url", "origin").Output()
	repo, parseErr := cireport.ParseGitHubRemote(string(origin))
	if err != nil || parseErr != nil || repo != p.Repository {
		return p, true, errors.New("local origin does not match trusted GitHub repository")
	}
	return p, true, nil
}

// Verify requires a successful run, not just a commit status or workflow name.
func Verify(ctx context.Context, p WorkflowTrust, tree, env string, packages []string) (string, error) {
	return verify(ctx, githubReader{}, p, tree, env, packages)
}

func verify(ctx context.Context, api cireport.API, p WorkflowTrust, tree, env string, packages []string) (string, error) {
	run, err := Latest(ctx, api, p)
	if err != nil {
		return "", err
	}
	if tree == "" || run.Tree != tree {
		return "", fmt.Errorf("tree mismatch: local %s, CI %s", tree, run.Tree)
	}
	// Check the workflow bytes at the actual CI commit, not a mutable local
	// path or the current default-branch copy.
	var file struct {
		Type, Encoding string
		Content        []byte
	}
	if err := githubRead(ctx, api, "repos/"+p.Repository+"/contents/"+p.Workflow+"?ref="+run.SHA, "workflow file", &file); err != nil {
		return "", err
	}
	if file.Type != "file" || file.Encoding != "base64" || len(file.Content) == 0 || fmt.Sprintf("%x", sha256.Sum256(file.Content)) != p.WorkflowSHA256 {
		return "", errors.New("workflow content does not match trusted SHA-256")
	}
	if err := checkReceipt(ctx, api, p.Repository, run, env, packages); err != nil {
		return "", err
	}
	return fmt.Sprintf("Go whole-package tests verified by CI: %s run %d attempt %d, workflow %s, checks %q, commit %s, tree %s, Go env %s, packages %q", p.Repository, run.ID, run.Attempt, p.Workflow, p.Checks, run.SHA, tree, env, packages), nil
}
