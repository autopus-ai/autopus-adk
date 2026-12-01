package projctx

import (
	"fmt"
	"regexp"
	"strings"
)

var ghRunDownload = regexp.MustCompile(`\bgh\s+run\s+download\s+[^-\s]`)

// detectCrossRunArtifacts finds a workflow that downloads an artifact made
// by another run: artifacts expire, so the step works only while that
// run's artifact is kept.
func detectCrossRunArtifacts(r *Repo) []Fact {
	var at []string
	for _, u := range r.CI.Uses {
		if strings.HasPrefix(u.Uses, "actions/download-artifact") && u.With["run-id"] != "" {
			at = append(at, u.Loc.String())
		}
	}
	for _, c := range r.cmds {
		if ghRunDownload.MatchString(c.Text) {
			at = append(at, c.Evidence())
		}
	}
	if len(at) == 0 {
		return nil
	}
	retention := "the repository's artifact retention (at most 90 days)"
	for _, u := range r.CI.Uses {
		if days := u.With["retention-days"]; strings.HasPrefix(u.Uses, "actions/upload-artifact") && days != "" {
			retention = days + " day(s) (retention-days at " + u.Loc.String() + ")"
			at = append(at, u.Loc.String())
			break
		}
	}
	return []Fact{{
		ID: "ci-cross-run-artifact",
		Claim: "CI downloads an artifact produced by another workflow run; artifacts expire after " + retention +
			", so this step breaks once that run's artifact is gone — rebuild the input instead of pinning a run id.",
		Evidence: at[:min(4, len(at))],
	}}
}

var (
	gitleaksRun  = regexp.MustCompile(`\bgitleaks['"]?\s+(detect|git|protect)\b`)
	fingerprintL = regexp.MustCompile(`^[0-9a-f]{40}:`)
)

// detectGitleaksFingerprints finds a secret scan over commit ranges whose
// ignore list pins findings by commit SHA: a squash or rebase merge
// rewrites the SHA, and the entry stops matching on the base branch.
func detectGitleaksFingerprints(r *Repo) []Fact {
	var at []string
	for _, u := range r.CI.Uses {
		if strings.HasPrefix(u.Uses, "gitleaks/gitleaks-action") {
			at = append(at, u.Loc.String())
		}
	}
	for _, c := range r.cmds {
		if gitleaksRun.MatchString(c.Text) {
			at = append(at, c.Evidence())
		}
	}
	if len(at) == 0 {
		return nil
	}
	pinned := r.Grep([]string{".gitleaksignore"}, fingerprintL)
	if len(pinned) == 0 {
		return nil
	}
	return []Fact{{
		ID: "ci-secret-scan-merge-method",
		Claim: fmt.Sprintf("CI scans commit ranges for secrets and .gitleaksignore pins %d finding(s) by commit SHA; a squash or rebase "+
			"merge rewrites that SHA, so the entry stops matching and the scan fails on the base branch — merge such a PR with a merge commit.", len(pinned)),
		Evidence: append(limit(at, 2), pinned[0].Loc.String()),
	}}
}

// commitMsgHooks are the places a project keeps its commit-msg hook.
var commitMsgHooks = []string{".githooks/commit-msg", ".husky/commit-msg", "lefthook.yml", ".lefthook.yml",
	".pre-commit-config.yaml", "commitlint.config.js", "commitlint.config.cjs", "commitlint.config.mjs",
	"commitlint.config.ts", ".commitlintrc", ".commitlintrc.json", ".commitlintrc.yml"}

var (
	commitMsgStage = regexp.MustCompile(`commit-msg`)
	mergeExempt    = regexp.MustCompile(`(?i)\^?Merge\b|merge pull request|ignores\s*:`)
)

// detectCommitMsgHook finds a commit-msg convention the default GitHub
// merge commit ("Merge pull request #N from …") does not follow.
func detectCommitMsgHook(r *Repo) []Fact {
	for _, f := range commitMsgHooks {
		text, ok := r.Read(f)
		if !ok {
			continue
		}
		loc := Loc{f, 1}
		if !strings.Contains(f, "commit-msg") && !strings.Contains(f, "commitlint") {
			ms := r.Grep([]string{f}, commitMsgStage)
			if len(ms) == 0 {
				continue
			}
			loc = ms[0].Loc
		}
		if mergeExempt.MatchString(text) {
			continue // the hook lets merge subjects through
		}
		return []Fact{{
			ID: "commit-msg-merge-subject",
			Claim: "Commit messages must pass the commit-msg convention at " + f + "; GitHub's default merge commit subject " +
				"(\"Merge pull request #N from …\") does not, so give the merge an explicit conforming subject (`gh pr merge --subject …`).",
			Evidence: []string{loc.String()},
		}}
	}
	return nil
}
