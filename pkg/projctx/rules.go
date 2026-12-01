package projctx

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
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

// ruleContent is the rule for one work tree: its own committed facts
// (a branch may add some) and this machine's facts; "" when there is
// nothing to say. Machine facts go in only while git ignores the rule
// file: otherwise `git add -A` would commit one machine's facts.
func ruleContent(worktree string, machine []Fact) string {
	repo, _ := readFacts(worktree, FactsDir, ".md")
	if len(machine) > 0 && !ignored(worktree, RuleFile) {
		machine = nil
	}
	if len(repo) == 0 && len(machine) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString(ruleHeader)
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

// SyncRules writes the rule into every work tree of the repository, or
// removes it where nothing is left.
func (s Store) SyncRules() error {
	machine, _ := s.Machine()
	var errs []error
	for _, wt := range harnessfb.Worktrees(s.Root) {
		if _, err := os.Stat(wt); err != nil {
			continue
		}
		if err := syncRule(wt, ruleContent(wt, machine)); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", wt, err))
		}
	}
	return errors.Join(errs...)
}

// SyncRule brings one work tree's rule in line, for a work tree made or
// pulled after the last decision.
func (s Store) SyncRule(worktree string) error {
	machine, _ := s.Machine()
	return syncRule(worktree, ruleContent(worktree, machine))
}

func syncRule(worktree, content string) error {
	return harnessfb.SyncOwnedRule(worktree, RuleFile, "", content)
}

// ignored reports whether git ignores rel in worktree.
func ignored(worktree, rel string) bool {
	return exec.CommandContext(context.Background(), "git", "-C", worktree, "check-ignore", "-q", "--", rel).Run() == nil
}

// RulePath is the rule file's absolute path in a work tree.
func RulePath(worktree string) string {
	return filepath.Join(worktree, filepath.FromSlash(RuleFile))
}
