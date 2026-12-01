package debt

import (
	"context"
	"errors"
	"os"
	"path/filepath"

	"github.com/insajin/autopus-adk/pkg/harnessfb"
)

// RuleFiles are the generated session rules that show the role owners: the
// Claude Code rule, and the omp one where the project uses omp.
var RuleFiles = []string{".claude/rules/capabilities.md", ".omp/rules/capabilities.md"}

// SyncRule writes the confirmed owners into worktree's generated rule files
// (or removes them when nothing is confirmed). A rule file git tracks or a
// person edited is left alone; the omp one only where .omp/ exists.
func SyncRule(worktree string, reports []RoleReport) error {
	content := RuleText(reports)
	var errs []error
	for i, rel := range RuleFiles {
		if i > 0 {
			if _, err := os.Stat(filepath.Join(worktree, ".omp")); err != nil {
				continue
			}
		}
		errs = append(errs, harnessfb.SyncOwnedRule(worktree, rel, "", content))
	}
	return errors.Join(errs...)
}

// SyncRules brings root's capability rule in line with its registry,
// without reading the tree when the project has no registry.
func SyncRules(ctx context.Context, root string) error {
	if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(ConceptsPath))); err != nil {
		return SyncRule(root, nil)
	}
	reports, _, err := Roles(ctx, root)
	if err != nil {
		return err
	}
	return SyncRule(root, reports)
}
