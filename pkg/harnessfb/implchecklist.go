package harnessfb

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// ChecklistFiles are the generated rules that put the implementation
// checklist in front of every session before it writes code: the Claude
// Code rule, and the omp one where the project uses omp.
var ChecklistFiles = []string{".claude/rules/implementation-checklist.md", ".omp/rules/implementation-checklist.md"}

// DefectClass is a kind of defect independent reviews keep finding after
// the tests pass.
type DefectClass struct {
	// ID is the short name a reviewer tags a finding with ("class: <id>"),
	// so findings can be counted per class without guessing from words.
	ID    string
	Name  string
	Check string // what to do before calling the work done
	Lint  string // what `auto debt check` and the Stop hook block, if anything
}

// DefectClasses are the built-in classes, shown in every project: each
// was found again and again by review after an implementer's tests passed.
var DefectClasses = []DefectClass{
	{"symlink-write", "Writes that follow symbolic links", "Write, rename and delete files only through the project's safe write helper " +
		"(an os.Root-style API that refuses a symlink anywhere on the path and keeps the file's mode); try a symlinked " +
		"target and a symlinked parent directory yourself.",
		"`auto debt check` and the Stop hook block a new raw file write, rename or removal, but only in a project that " +
			"declares its safe write helper: a comment `autopus:safe-write-helper <reason>` in the helper's file, or its path " +
			"under `lint.safe_write_helpers` in autopus.yaml. A raw call that must stay says why: `autopus:allow unsafe-write <reason>`."},
	{"tracked-overwrite", "Overwriting tracked or human-written files", "Never overwrite or delete a file git tracks or a person wrote: " +
		"generated files carry an ownership marker, and a file without one is left alone (write next to it instead).", ""},
	{"external-format", "Misreading external formats", "When code reads or writes YAML, Makefiles, SQL migrations, CI configuration, " +
		"shell, git output or another program's format, run the real program on your fixtures and compare; a fixture " +
		"you did not run proves nothing.", ""},
	{"vacuous-check", "Vacuous checks", "Every \"none / 0 / no error / passes\" assertion needs a positive control in the same setup " +
		"showing the thing is reported when present; a check that re-runs the detector it checks always passes, and so " +
		"does a test of a mapping, decision or allow-list whose expected result comes from the constant or function the " +
		"code under test reads: it passes when the mapping is wrong. " +
		"Break the implementation once and watch the test fail for the reason it exists, not in its setup (`auto verify red`). A one-off shell check for \"nothing found\" or a zero count " +
		"runs through `auto verify absent --detector '<cmd with {}>' --control <input that has it> --target <input>`: " +
		"it runs the detector on the control first and exits 3 when the control is missed, 0 only for a proven absence.",
		"`auto debt check` and the Stop hook block a new Go or TypeScript test that asserts nothing, or only that a function " +
			"returns nothing while no test shows it returning something; a deliberate one says why: `autopus:allow vacuous-test <reason>`."},
	{"change-detector-test", "Tests that pin what is free to change", "Add tests only for the behavior this change makes, and one " +
		"regression test per confirmed bug a user can hit. A test fails only when behavior a user relies on changes: do not pin " +
		"the count of a registry, the exact wording of a message, a version or release coordinate, or a whole generated surface. " +
		"Derive a value that is free to change (a count, a version, a list that grows) from its source of truth (the registry, " +
		"the constant), but never the expected result of a mapping, decision or allow-list the test checks: write that as " +
		"an independent literal, compare an allow-list as an equal set in both directions (an entry is behavior users rely " +
		"on, so adding or dropping one must fail the test), and break the mapping once to " +
		"watch the test fail. Compare an error's kind, code or one " +
		"key phrase, keep whole-output comparisons in golden files re-recorded by the project's one update command, and never " +
		"mock what you can run.", ""},
	{"symptom-fix", "Fixing only one caller", "For bugs, reproduce the failure and trace the input to the first violated rule to confirm the root cause. " +
		"Before editing, run `auto impact --find <symbol-or-role>` and inspect the owners and callers. Find all affected entry points and the code that owns the rule. Route callers with the same contract through one implementation. " +
		"Reuse the existing owner, remove redundant workarounds, and keep distinct contracts separate. Explain any necessary differences. " +
		"Run the same case through each affected path and check that intentional differences still hold. Add a Fix-Path trailer per entry point to fix commits (name followed by fixed, verified, or excluded with a reason). For Go use auto debt check --coverprofile with --entrypoint to verify the regression path. " +
		"Before review, simplify redundant branches within scope, preserve intentional boundaries and rerun affected tests on the final diff. Report the cause, shared fix and evidence. If a path still fails, revisit the cause before adding an exception.", ""},
}

// ChecklistText is the implementation checklist: the built-in classes, then
// the review findings this project's sessions kept repeating (with the
// approved lesson when there is one). A project with no lessons gets the
// built-in classes alone.
func ChecklistText(cands []Candidate) string {
	var b strings.Builder
	b.WriteString("# Implementation checklist\n\n")
	b.WriteString("Before adding a test, name the behavior and the lowest layer that can reproduce its failure. Run `auto verify test-plan <symbol> --layer <layer>` and inspect the matches. " +
		"Reuse or extend a test that already catches it. If none does, add one regression per confirmed bug. A second layer must prove a distinct contract. " +
		"Never turn a failed command into an empty result. Check a positive control and distinguish a documented no-match exit from an execution error.\n\n")
	b.WriteString("Read before writing code. Independent reviews keep finding these after the tests pass; check each " +
		"one before calling the work done. Apply approved lessons in `" + RuleFile + "` when present. When a user points out a missed defect, give the reviewer its reproduction and affected paths. Once a user correction or review finding is fixed, record its sanitized summary with `auto checklist record --source user --cause <stable-id> --pattern <defect> --resolution <verified-fix> --missed-by <check> --when-path <glob>`. For review findings use `--source review`. Include `--commit <fix-sha> --expected <expected> --actual <observed>` for reproduced incidents so successful CI can quarantine an Eval candidate. Never copy conversation text or credentials. After CI passes, run `auto review check` before merge to surface recurring issues.\n\n")
	b.WriteString("For an explicit optimization, a measured bottleneck or a recurring defect, question the current design and state the trade-offs. Set a measurable goal and protect existing behavior. Use `auto experiment compare` on isolated alternatives, then reimplement the useful idea from the baseline and measure that final revision separately. Never merge a trial or delete tests just to meet a target. Ordinary fixes stay inline.\n\n")
	for i, c := range DefectClasses {
		fmt.Fprintf(&b, "%d. **%s.** %s", i+1, c.Name, c.Check)
		if c.Lint != "" {
			b.WriteString(" " + c.Lint)
		}
		b.WriteString("\n")
	}
	var repeated []string
	for _, c := range cands {
		if !isReviewArea(c.Pattern) || c.State == StateRejected || c.State == StateRetired {
			continue
		}
		line := fmt.Sprintf("- %s: review findings in %d sessions", strings.TrimPrefix(c.Pattern, reviewAreaPrefix), len(c.Evidence))
		if c.State == StateApproved && strings.TrimSpace(c.Lesson) != "" {
			line += ". " + strings.Join(strings.Fields(c.Lesson), " ")
		}
		repeated = append(repeated, line)
	}
	if len(repeated) > 0 {
		sort.Strings(repeated)
		b.WriteString("\nReviews of this project kept finding problems here:\n\n" + strings.Join(repeated, "\n") + "\n")
	}
	return b.String()
}

// The checklist's other surfaces: an alwaysApply rule for omp, and a block
// in the root documents the adapters manage for Codex, OpenCode (AGENTS.md)
// and Antigravity (GEMINI.md). The root documents are committed, so they
// carry the built-in classes only, not this project's review areas.
const (
	checklistBegin = "<!-- AUTOPUS:CHECKLIST:BEGIN -->"
	checklistEnd   = "<!-- AUTOPUS:CHECKLIST:END -->"
	ompChecklist   = `---
description: Defects independent reviews keep finding after the tests pass; check each before calling work done
alwaysApply: true
---

`
)

var checklistDocs = []string{"AGENTS.md", "GEMINI.md"}

// SyncChecklist writes the implementation checklist into worktree's
// surfaces: the Claude Code rule, the omp rule where .omp/ exists, and the
// adapter-managed root documents. A Claude rule git tracks or a person
// wrote is refused with ErrNotOwned (the caller reports it); a root
// document block a person edited is left alone. Missing or unreadable
// lessons leave the built-in classes; they are never an error.
func SyncChecklist(root, worktree string) error {
	cands, _ := LoadCandidates(root)
	// Never publish lesson text based solely on an editable candidate file.
	approved := map[string]bool{}
	for _, c := range Approved(root, cands) {
		approved[c.ID] = true
	}
	for i, c := range cands {
		if c.State == StateApproved && !approved[c.ID] {
			cands[i].Lesson = ""
		}
	}
	content := ChecklistText(cands)
	var errs []error
	if err := WriteOwned(worktree, ChecklistFiles[0], content); err != nil {
		errs = append(errs, err)
	}
	if info, err := os.Lstat(filepath.Join(worktree, ".omp")); err == nil && info.IsDir() {
		errs = append(errs, SyncOwnedRule(worktree, ChecklistFiles[1], "", ompChecklist+content))
	}
	_, err := SyncChecklistDocs(worktree)
	errs = append(errs, err)
	return errors.Join(errs...)
}

// SyncChecklistDocs writes the checklist block into the adapter-managed
// root documents only and returns the documents it changed. An adapter
// records each root document's checksum in its manifest, so `auto update`
// calls it before the adapters run, and records the new checksum of a
// document it changed after them (one an adapter created in this run).
func SyncChecklistDocs(worktree string) ([]string, error) {
	var changed []string
	var errs []error
	for _, doc := range checklistDocs {
		before, _ := ReadFile(worktree, doc)
		errs = append(errs, SyncDocBlock(worktree, doc, checklistBegin, checklistEnd, ChecklistText(nil)))
		if after, err := ReadFile(worktree, doc); err == nil && string(after) != string(before) {
			changed = append(changed, doc)
		}
	}
	return changed, errors.Join(errs...)
}
