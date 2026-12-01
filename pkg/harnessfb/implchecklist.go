package harnessfb

import (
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
	Name  string
	Check string // what to do before calling the work done
	Lint  bool   // `auto debt check` catches the mechanical part
}

// DefectClasses are the built-in classes, shown in every project: each
// was found again and again by review after an implementer's tests passed.
var DefectClasses = []DefectClass{
	{"Writes that follow symbolic links", "Write, rename and delete files only through the project's safe write helper " +
		"(an os.Root-style API that refuses a symlink anywhere on the path and keeps the file's mode); try a symlinked " +
		"target and a symlinked parent directory yourself.", true},
	{"Overwriting tracked or human-written files", "Never overwrite or delete a file git tracks or a person wrote: " +
		"generated files carry an ownership marker, and a file without one is left alone (write next to it instead).", false},
	{"Misreading external formats", "When code reads or writes YAML, Makefiles, SQL migrations, CI configuration, " +
		"shell, git output or another program's format, run the real program on your fixtures and compare; a fixture " +
		"you did not run proves nothing.", false},
	{"Vacuous checks", "Every \"none / 0 / no error / passes\" assertion needs a positive control in the same setup " +
		"showing the thing is reported when present; a check that re-runs the detector it checks always passes. " +
		"Break the implementation once and watch the test fail.", true},
}

// ChecklistText is the implementation checklist: the built-in classes, then
// the review findings this project's sessions kept repeating (with the
// approved lesson when there is one). A project with no lessons gets the
// built-in classes alone.
func ChecklistText(cands []Candidate) string {
	var b strings.Builder
	b.WriteString("# Implementation checklist\n\n")
	b.WriteString("Read before writing code. Independent reviews keep finding these after the tests pass; check each " +
		"one before calling the work done.\n\n")
	for i, c := range DefectClasses {
		fmt.Fprintf(&b, "%d. **%s.** %s", i+1, c.Name, c.Check)
		if c.Lint {
			b.WriteString(" `auto debt check` blocks the mechanical part.")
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

// SyncChecklist writes the implementation checklist into worktree's
// generated rule files (the omp one only where .omp/ exists). A rule file
// git tracks or a person edited is left alone. Missing or unreadable
// lessons leave the built-in classes; they are never an error.
func SyncChecklist(root, worktree string) error {
	cands, _ := LoadCandidates(root)
	content := ChecklistText(cands)
	var errs []error
	for i, rel := range ChecklistFiles {
		if i > 0 {
			if _, err := os.Stat(filepath.Join(worktree, ".omp")); err != nil {
				continue
			}
		}
		if err := SyncOwnedRule(worktree, rel, "", content); err != nil {
			errs = append(errs, err)
		}
	}
	if len(errs) > 0 {
		return errs[0]
	}
	return nil
}
