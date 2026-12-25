package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/insajin/autopus-adk/pkg/changecheck"
	"github.com/insajin/autopus-adk/pkg/config"
	"github.com/insajin/autopus-adk/pkg/debt"
	"github.com/insajin/autopus-adk/pkg/verifygate"
)

// sharedComponents are the project's declared shared UI components
// (lint.shared_components). A configuration that declares some and does not
// load is an error: the check would be off without a word.
func sharedComponents(root string) ([]config.SharedComponent, error) {
	if cfg := nearestConfig(root); cfg != nil {
		return cfg.Lint.SharedComponents, nil
	}
	for dir := root; ; dir = filepath.Dir(dir) {
		data, err := os.ReadFile(filepath.Join(dir, "autopus.yaml"))
		if err == nil {
			if !strings.Contains(string(data), "shared_components") {
				return nil, nil
			}
			_, err = config.LoadPreview(dir)
			return nil, fmt.Errorf("lint.shared_components is not checked, autopus.yaml does not load: %w", err)
		}
		if dir == filepath.Dir(dir) {
			return nil, nil
		}
	}
}

// changeItems are the faults on the lines added since the branch the change
// started from. Without a base they are not checked, and a warning says so;
// an explicit base or log that cannot be read is an error.
func changeItems(ctx context.Context, out io.Writer, root, ref, testLog string) ([]debt.Item, error) {
	base, err := debtBase(ctx, root, ref)
	if err != nil {
		if ref != "" || testLog != "" {
			return nil, err
		}
		fmt.Fprintln(out, "warning: "+err.Error()+": skipped tests, partial copies and bypassed shared components in this change are not checked; pass --base <ref>")
		return nil, nil
	}
	items, err := changecheck.Check(ctx, root, base)
	if err != nil {
		return nil, err
	}
	shared, err := sharedComponents(root)
	if err != nil {
		return nil, err
	}
	items = append(items, changecheck.Bypasses(ctx, root, base, shared)...)
	if testLog == "" {
		for _, at := range changecheck.MaySkip(ctx, root, base) {
			fmt.Fprintln(out, "report only: "+at+" can skip itself; prove it ran with --test-log <go test -json output>")
		}
		return items, nil
	}
	log, err := os.ReadFile(testLog)
	if err != nil {
		return nil, err
	}
	outcomes := verifygate.GoTestOutcomes(log)
	if len(outcomes) == 0 {
		return nil, fmt.Errorf("%s holds no finished test: pass the output of go test -json", testLog)
	}
	skipped, absent := verifygate.Unproven(root, verifygate.ChangedTests(root, verifygate.AddedLinesSince(ctx, root, base)), outcomes)
	var names []string
	for _, t := range absent {
		names = append(names, t.Dir+"."+t.Name)
	}
	if len(names) > 0 {
		fmt.Fprintf(out, "warning: %d changed test(s) are not in %s: %s\n", len(names), testLog, strings.Join(firstN(names, 10), ", "))
	}
	// For a test in the log, what ran decides over how its source reads.
	items = slices.DeleteFunc(items, func(it debt.Item) bool {
		return it.Kind == debt.KindSkippedTest && strings.HasSuffix(it.File, "_test.go") &&
			!slices.ContainsFunc(absent, func(t verifygate.ChangedTest) bool { return t.File == it.File && t.Skips == it.Line })
	})
	for _, s := range skipped {
		text := s.Key + " is not proven: it was skipped"
		if s.Reason != "" {
			text += " (" + clip(terminalSafe(s.Reason), 160) + ")"
		}
		items = append(items, debt.Item{Kind: debt.KindSkippedTest, Key: string(debt.KindSkippedTest) + "\x00run\x00" + s.Key,
			File: s.File, Line: s.Line, Lines: 1, Text: text})
	}
	return items, nil
}
