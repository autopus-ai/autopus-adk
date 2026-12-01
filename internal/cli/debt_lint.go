package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/insajin/autopus-adk/pkg/adapter"
	"github.com/insajin/autopus-adk/pkg/debt"
)

// printHelpers names the files that declare themselves safe write helpers:
// each exempts every write in it.
func printHelpers(w io.Writer, items []debt.Item) {
	var names []string
	for _, it := range items {
		if it.Kind == debt.KindSafeHelper {
			names = append(names, fmt.Sprintf("%s:%d", it.File, it.Line))
		}
	}
	if len(names) > 0 {
		fmt.Fprintln(w, "safe write helpers (their writes are exempt): "+strings.Join(names, ", "))
	}
}

// debtSafeWriters are the project's declared safe write helpers
// (lint.safe_write_helpers).
func debtSafeWriters(root string) []string {
	if cfg := nearestConfig(root); cfg != nil {
		return cfg.Lint.SafeWriteHelpers
	}
	return nil
}

// recordFirstBaseline records the debt a project already carries when it
// has no baseline yet (`auto init`, and `auto update` of a project that
// never recorded one), so the ratchet refuses new debt from the first
// session. It leaves no index behind; a problem is returned as a warning.
func recordFirstBaseline(ctx context.Context, dir string) string {
	root := worktreeTop(ctx, dir)
	if _, err := debt.LoadBaseline(root); !errors.Is(err, debt.ErrNoBaseline) {
		return ""
	}
	items, err := debt.ScanWith(ctx, root, debt.Options{MaxLines: debtMaxLines(root), SafeWriteHelpers: debtSafeWriters(root), NoIndex: true})
	if err != nil {
		return ""
	}
	if _, _, err := debt.WriteBaseline(root, items, false); err != nil {
		return "auto debt baseline: " + err.Error()
	}
	return ""
}

// debtBlockReason says what to do with the new items. A new role
// implementation, a new table or a declaration that does not hold is
// resolved in the code, never by recording it: the way out of the baseline
// is for a person, not for the agent the block stops.
func debtBlockReason(where string, mine []debt.Item, undeclared bool) string {
	if undeclared {
		return "This change adds code a check refuses until it is fixed or declared: " + where + ".\n\n" + declareHint(mine)
	}
	return "This change adds technical debt the baseline (" + debt.BaselinePath + ") does not have: " + where + ".\n\n" +
		"Remove each one before finishing: call one shared function instead of repeating a block, extend the existing list or type " +
		"instead of adding a parallel one (a second role list, prompt path or approval queue), and do what a TODO/FIXME/HACK/XXX defers " +
		"(or reference its issue, e.g. TODO(#123), when it must wait). A parallel item that shares only common words (low/medium/high, " +
		"HTTP methods) with another is not a second implementation. If one is deliberate, say why in your reply and record it with " +
		"`auto debt baseline --force`; the baseline is committed, so a person sees it in review."
}

// rerecordRootDocs records, in every platform manifest that tracks them,
// the new checksum of root documents the checklist block just changed: an
// adapter wrote them earlier in this run, and a stale checksum would make
// the next `auto update` rewrite its manifest.
func rerecordRootDocs(root string, docs []string) error {
	paths, _ := filepath.Glob(filepath.Join(root, ".autopus", "*-manifest.json"))
	var errs []error
	for _, p := range paths {
		platform := strings.TrimSuffix(filepath.Base(p), "-manifest.json")
		m, err := adapter.LoadManifest(root, platform)
		if err != nil || m == nil {
			continue
		}
		dirty := false
		for _, doc := range docs {
			f, ok := m.Files[doc]
			data, err := os.ReadFile(filepath.Join(root, doc))
			if !ok || err != nil {
				continue
			}
			f.Checksum, dirty = adapter.Checksum(string(data)), true
			m.Files[doc] = f
		}
		if dirty {
			errs = append(errs, m.Save(root))
		}
	}
	return errors.Join(errs...)
}

// rootDocs are the root documents adapters manage and record in their
// manifests, which other writers add marked blocks to.
var rootDocs = []string{"AGENTS.md", "GEMINI.md"}

// rerecordAfter runs write, then records in the platform manifests the new
// checksum of every root document it changed, so the next `auto update`
// rewrites no manifest.
func rerecordAfter(root string, write func()) error {
	before := map[string]string{}
	for _, doc := range rootDocs {
		data, _ := os.ReadFile(filepath.Join(root, doc))
		before[doc] = string(data)
	}
	write()
	var changed []string
	for _, doc := range rootDocs {
		if data, err := os.ReadFile(filepath.Join(root, doc)); err == nil && string(data) != before[doc] {
			changed = append(changed, doc)
		}
	}
	if len(changed) == 0 {
		return nil
	}
	return rerecordRootDocs(root, changed)
}

// refreshContextRecorded is refreshContext for `auto update`: the context
// block lands after the adapters recorded the root documents' checksums,
// so they are recorded again where it changed one.
func refreshContextRecorded(ctx context.Context, dir string) []string {
	var warnings []string
	if err := rerecordAfter(worktreeTop(ctx, dir), func() { warnings = refreshContext(ctx, dir) }); err != nil {
		warnings = append(warnings, "auto context: "+err.Error())
	}
	return warnings
}
