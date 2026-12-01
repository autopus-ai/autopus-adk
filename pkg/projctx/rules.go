package projctx

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"

	"github.com/insajin/autopus-adk/pkg/harnessfb"
)

// RuleFile is how the index reaches an agent session: Claude Code loads
// every .claude/rules file at session start, and `auto update` neither
// writes nor prunes this one. It carries only the index lines and this
// machine's facts, never a fact's body; the body is read when a line's
// subject matches the change.
const RuleFile = ".claude/rules/project-context.md"

const ruleHeader = `---
name: project-context
description: Index of this project's context facts (auto context); read a fact's file when your change touches it
---

# Project context

` + "`auto context`" + ` writes this file from ` + IndexFile + ` and this machine's local facts; do not edit it.
Each line is a fact that changes what you do here. Before acting on a line, read its file for the
evidence and the check.

`

// ruleBody is the index lines of the work tree's own committed facts (a
// branch may add some) and this machine's facts; "" when there is nothing
// to say. Machine facts go in only while git ignores rel, the file the body
// is written to: otherwise `git add -A` would commit one machine's facts.
func ruleBody(worktree, rel string, repo, machine []Fact) string {
	if len(machine) > 0 && !ignored(worktree, rel) {
		machine = nil
	}
	if len(repo) == 0 && len(machine) == 0 {
		return ""
	}
	var b strings.Builder
	if len(repo) > 0 {
		b.WriteString(indexLines(repo, FactsDir+"/"))
	}
	if len(machine) > 0 {
		b.WriteString("\n## This machine only\n\nTrue on this machine, not in the repository or on CI:\n\n")
		for _, f := range machine {
			fmt.Fprintf(&b, "- %s: %s\n", f.ID, oneLine(f.Claim))
		}
	}
	return b.String()
}

// SyncRules brings every work tree's untracked rule files in line with its
// facts, and this work tree's root documents (committed, so only here).
func (s Store) SyncRules() error {
	var errs []error
	for _, wt := range harnessfb.Worktrees(s.Root) {
		if _, err := os.Stat(wt); err != nil {
			continue
		}
		if err := s.syncWorktree(wt, wt == s.Root); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", wt, err))
		}
	}
	return errors.Join(errs...)
}

// SyncRule brings one work tree's untracked rule files in line, for a work
// tree made or pulled after the last decision. The committed root documents
// change only with a decision (approve, reject, retire), never on a stop.
func (s Store) SyncRule(worktree string) error { return s.syncWorktree(worktree, false) }

func (s Store) syncWorktree(wt string, docs bool) error {
	machine, _ := s.Machine()
	repo, _ := readFacts(wt, FactsDir, ".md")
	content := ruleBody(wt, RuleFile, repo, machine)
	if content != "" {
		content = ruleHeader + content
	}
	err := harnessfb.SyncOwnedRule(wt, RuleFile, "", content)
	return errors.Join(err, syncPlatforms(wt, repo, machine, docs))
}

// ignored reports whether git ignores rel in worktree.
func ignored(worktree, rel string) bool {
	return exec.CommandContext(context.Background(), "git", "-C", worktree, "check-ignore", "-q", "--", rel).Run() == nil
}

// RulePath is the rule file's absolute path in a work tree.
func RulePath(worktree string) string {
	return filepath.Join(worktree, filepath.FromSlash(RuleFile))
}

// Refresh brings what the facts feed in line after an explicit command
// (list, check, `auto update`): fact files written before ladder labels get
// theirs, and the rule files and this work tree's root-document blocks
// follow the facts. The Stop hook does not call it: it never edits a
// committed document.
func (s Store) Refresh() error {
	facts, err := s.Approved()
	if err != nil {
		return err
	}
	var errs []error
	for _, f := range facts {
		rel := path.Join(FactsDir, f.ID+".md")
		data, err := harnessfb.ReadFile(s.Root, rel)
		if err != nil || strings.Contains(string(data), "\nrung: ") {
			continue
		}
		if out, err := f.Marshal(); err == nil {
			errs = append(errs, harnessfb.WriteFile(s.Root, rel, out))
		}
	}
	return errors.Join(append(errs, s.SyncRules())...)
}
