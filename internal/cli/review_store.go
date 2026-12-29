package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os/exec"
	"path"
	"strings"
	"time"

	"github.com/insajin/autopus-adk/pkg/harnessfb"
)

type reviewFailure struct {
	Structure string `json:"structure"`
	Class     string `json:"class,omitempty"`
	Cause     string `json:"cause"`
}

// reviewRecord ties the one independent review of a change to the commit
// it reviewed, so a check at merge time, in any worktree of the repository,
// can tell which head was reviewed, the verdict, and the verification run
// the verdict relied on.
type reviewRecord struct {
	Head       string          `json:"head"`
	Tree       string          `json:"tree"`
	Verdict    string          `json:"verdict"`
	Evidence   string          `json:"evidence"`
	Reviewer   string          `json:"reviewer,omitempty"`
	RecordedAt time.Time       `json:"recorded_at"`
	Failures   []reviewFailure `json:"failures,omitempty"`
	Resolves   []string        `json:"resolves,omitempty"`
	// Verification is the Stop hook run a pass relied on.
	Verification *reviewVerification `json:"verification,omitempty"`
}

// reviewVerification identifies a recorded `auto verify stop` run (see lastRun).
type reviewVerification struct {
	TestFirstGap      string    `json:"test_first_gap,omitempty"`
	TestFirstEvidence string    `json:"test_first_evidence,omitempty"`
	TreeHash          string    `json:"tree_hash"`
	ContentTree       string    `json:"content_tree"`
	Kind              string    `json:"kind"`
	At                time.Time `json:"at"`
	Session           string    `json:"session,omitempty"`
}

const (
	verdictPass    = "pass"
	verdictChanges = "changes"
)

// reviewsRel is where the records live inside the git common dir, shared by
// every worktree of the repository and never part of a commit.
const reviewsRel = "autopus/reviews"

// reviewRepo is the repository a review command runs in.
type reviewRepo struct {
	root   string // the work tree's top level, the Stop hook's key
	common string // the git common dir
}

func openReviewRepo(ctx context.Context, dir string) (reviewRepo, error) {
	root, err := reviewGit(ctx, dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return reviewRepo{}, fmt.Errorf("%s is not inside a git work tree: %w", dir, err)
	}
	common, err := reviewGit(ctx, root, "rev-parse", "--path-format=absolute", "--git-common-dir")
	if err != nil {
		return reviewRepo{}, err
	}
	return reviewRepo{root: root, common: common}, nil
}

// commit resolves rev to a full commit id.
func (r reviewRepo) commit(ctx context.Context, rev string) (string, error) {
	sha, err := reviewGit(ctx, r.root, "rev-parse", "--verify", "--end-of-options", rev+"^{commit}")
	if err != nil {
		return "", fmt.Errorf("%q is not a commit: %w", rev, err)
	}
	return sha, nil
}

// tree is the tree object id of a full commit id.
func (r reviewRepo) tree(ctx context.Context, sha string) (string, error) {
	return reviewGit(ctx, r.root, "rev-parse", "--verify", "--end-of-options", sha+"^{tree}")
}

func reviewRecordRel(sha string) string { return path.Join(reviewsRel, sha+".json") }

func (r reviewRepo) write(rec reviewRecord) error {
	data, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		return err
	}
	return harnessfb.WritePrivateFile(r.common, reviewRecordRel(rec.Head), append(data, '\n'))
}

// read returns the record of a full commit id; found is false when the
// commit has none. A record that cannot be read or does not name its commit
// is an error, never "not reviewed" or a pass.
func (r reviewRepo) read(sha string) (rec reviewRecord, found bool, err error) {
	data, err := harnessfb.ReadFile(r.common, reviewRecordRel(sha))
	if errors.Is(err, fs.ErrNotExist) {
		return reviewRecord{}, false, nil
	}
	if err != nil {
		return reviewRecord{}, false, err
	}
	if err := json.Unmarshal(data, &rec); err != nil {
		return reviewRecord{}, false, fmt.Errorf("review record for %s: %w", shortSHA(sha), err)
	}
	if rec.Head != sha || (rec.Verdict != verdictPass && rec.Verdict != verdictChanges) {
		return reviewRecord{}, false, fmt.Errorf("review record for %s does not describe that commit", shortSHA(sha))
	}
	return rec, true, nil
}

func reviewGit(ctx context.Context, dir string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) && len(exit.Stderr) > 0 {
			return "", fmt.Errorf("git %s: %s", args[0], strings.TrimSpace(string(exit.Stderr)))
		}
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

// reviewExit ends a review command with exit status 3 (refused, or not
// mergeable) after the command wrote its own report.
type reviewExit struct{ msg string }

func (e *reviewExit) Error() string    { return e.msg }
func (e *reviewExit) ExitCode() int    { return 3 }
func (e *reviewExit) alreadyReported() {}
