package verifyci

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/insajin/autopus-adk/pkg/cireport"
	"github.com/insajin/autopus-adk/pkg/verifygate"
)

// Restrict input to relative package patterns. A .go file list compiles an
// ad-hoc subset, and flags after a package can filter the test binary too.
var packagePattern = regexp.MustCompile(`^\./([a-zA-Z0-9_][a-zA-Z0-9._-]*/)*([a-zA-Z0-9_][a-zA-Z0-9._-]*|\.\.\.)$`)

// Produce runs full Go package tests once in a clean Actions checkout. It
// returns a receipt only after verifying the checkout and environment again.
func Produce(ctx context.Context, root string, patterns []string, stderr io.Writer) (GoTestReceipt, error) {
	if len(patterns) == 0 {
		patterns = []string{"./..."}
	}
	for _, p := range patterns {
		if p != "." && (!packagePattern.MatchString(p) || strings.HasSuffix(p, ".go") || strings.Contains(strings.TrimSuffix(p, "/..."), "...")) {
			return GoTestReceipt{}, fmt.Errorf("invalid Go package pattern %q", p)
		}
	}
	before, err := producerState(ctx, root)
	if err != nil {
		return GoTestReceipt{}, err
	}
	packages, err := testPackages(ctx, root, patterns, stderr)
	if err != nil {
		return GoTestReceipt{}, err
	}
	after, err := producerState(ctx, root)
	if err != nil {
		return GoTestReceipt{}, err
	}
	if before != after {
		return GoTestReceipt{}, errors.New("CI checkout or Go environment changed during tests")
	}
	return GoTestReceipt{
		Schema: Schema, Repository: before.repository, SHA: before.SHA, Tree: before.Tree,
		RunID: before.ID, Attempt: before.Attempt, Environment: before.environment, Packages: packages,
	}, nil
}

type checkoutState struct {
	VerifiedRun
	repository, environment string
}

func producerState(ctx context.Context, root string) (checkoutState, error) {
	var state checkoutState
	state.repository = os.Getenv("GITHUB_REPOSITORY")
	if !cireport.ValidRepo(state.repository) {
		return state, errors.New("invalid GITHUB_REPOSITORY")
	}
	var err error
	if state.ID, err = producerID("GITHUB_RUN_ID"); err != nil {
		return state, err
	}
	if state.Attempt, err = producerID("GITHUB_RUN_ATTEMPT"); err != nil {
		return state, err
	}

	local, err := producerOutput(ctx, root, "git", "rev-parse", "--local-env-vars")
	if err != nil {
		return state, err
	}
	for _, key := range strings.Fields(local) {
		if os.Getenv(key) != "" {
			return state, fmt.Errorf("isolated CI checkout required: unset %s", key)
		}
	}
	ref, err := producerOutput(ctx, root, "git", "rev-parse", "--show-prefix", "HEAD", "HEAD^{tree}")
	if err != nil {
		return state, err
	}
	head := strings.Fields(ref)
	if len(head) != 2 || !githubObjectID.MatchString(head[1]) {
		return state, errors.New("run from the Git checkout root")
	}
	if head[0] != os.Getenv("GITHUB_SHA") {
		return state, errors.New("GITHUB_SHA does not match HEAD")
	}
	state.SHA, state.Tree = head[0], head[1]
	status, err := producerOutput(ctx, root, "git", "status", "--porcelain=v1", "--untracked-files=normal", "--ignored=matching", "--ignore-submodules=none")
	if err != nil {
		return state, err
	}
	if status != "" {
		return state, errors.New("clean checkout required, including ignored files; redirect stdout outside it to $RUNNER_TEMP/receipt.json")
	}
	// Sparse or assume-unchanged entries can hide a test file from status.
	index, err := producerOutput(ctx, root, "git", "ls-files", "-v", "-z")
	if err != nil {
		return state, err
	}
	for entry := range strings.SplitSeq(index, "\x00") {
		if entry != "" && !strings.HasPrefix(entry, "H ") {
			return state, errors.New("Git index must contain a complete checkout without hidden changes")
		}
	}
	state.environment, err = GoEnvironment(ctx, root)
	return state, err
}

// GoEnvironment checks the common inputs for both producing and consuming
// whole-package evidence, then identifies them with the Stop gate's digest.
func GoEnvironment(ctx context.Context, root string) (string, error) {
	flags, err := producerOutput(ctx, root, "go", "env", "GOFLAGS")
	if err != nil {
		return "", fmt.Errorf("read GOFLAGS: %w", err)
	}
	// go env also sees defaults persisted via go env -w.
	if flags != "" {
		duration, ok := strings.CutPrefix(flags, "-timeout=")
		if _, err := time.ParseDuration(duration); !ok || err != nil {
			return "", errors.New("GOFLAGS may only set -timeout=<duration> for whole-package evidence")
		}
	}
	// EnvDigest identifies a module environment, not workspace replacements.
	workspace, err := producerOutput(ctx, root, "go", "env", "GOWORK")
	if err != nil {
		return "", fmt.Errorf("read GOWORK: %w", err)
	}
	if workspace != "" && workspace != "off" {
		return "", errors.New("Go workspace is active; run with GOWORK=off")
	}

	mod, err := producerOutput(ctx, root, "go", "mod", "edit", "-json")
	var file struct {
		Replace []struct{ New struct{ Version string } }
	}
	if err != nil || json.Unmarshal([]byte(mod), &file) != nil {
		return "", errors.New("cannot verify Go module replacements")
	}
	for _, r := range file.Replace {
		if r.New.Version == "" {
			return "", errors.New("Go module uses a local replace directive")
		}
	}
	digest := verifygate.EnvDigest(ctx, root)
	if digest == "" {
		return "", errors.New("cannot identify Go environment at module root")
	}
	return digest, nil
}

func producerOutput(ctx context.Context, root, name string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("%s %s: %w", name, args[0], err)
	}
	return strings.TrimSpace(string(out)), nil
}

func producerID(key string) (int64, error) {
	raw := os.Getenv(key)
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 || strconv.FormatInt(id, 10) != raw {
		return 0, fmt.Errorf("invalid %s", key)
	}
	return id, nil
}
