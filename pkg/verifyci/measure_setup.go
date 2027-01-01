package verifyci

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"go/token"
	"go/version"
	"io"
	"maps"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/insajin/autopus-adk/pkg/processprobe"
	"github.com/insajin/autopus-adk/pkg/verifygate"
)

// MeasureSetup replays only the local tests identified by FindSetup. Keep the
// input report intact until every package and every expected observation passes.
func (r *TimingReport) MeasureSetup(ctx context.Context, root string) error {
	if len(r.Candidates) == 0 {
		return nil
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		return err
	}
	byPackage := map[string][]SetupCandidate{}
	for _, c := range r.Candidates {
		byPackage[c.Package] = append(byPackage[c.Package], c)
	}
	measured := map[setupKey]*setupObservations{}
	rows := []SetupTiming{}
	for _, pkg := range slices.Sorted(maps.Keys(byPackage)) {
		group := byPackage[pkg]
		observed, err := replaySetup(ctx, abs, pkg, group)
		if err != nil {
			return fmt.Errorf("measure setup in %q: %w", pkg, err)
		}
		for _, candidate := range group {
			key := setupKey{pkg, candidate.Name}
			o := observed[key]
			if o == nil || !slices.Equal(candidate.Tests, slices.Sorted(maps.Keys(o.tests))) {
				return fmt.Errorf("incomplete setup observations for %s.%s", pkg, candidate.Name)
			}
			measured[key] = o
			rows = append(rows, SetupTiming{Package: pkg, Name: candidate.Name, Evidence: "measured_replay", Calls: o.calls, Tests: candidate.Tests, Seconds: o.elapsed.Seconds()})
		}
	}
	if r.measured == nil {
		r.measured = measured
	} else {
		maps.Copy(r.measured, measured)
	}
	r.Setup = append(r.Setup, rows...)
	slices.SortStableFunc(r.Setup, func(a, b SetupTiming) int { return cmp.Compare(b.Seconds, a.Seconds) })
	r.Candidates = []SetupCandidate{}
	return nil
}

func replaySetup(ctx context.Context, root, pkg string, group []SetupCandidate) (map[setupKey]*setupObservations, error) {
	rel, ok := verifygate.LocalGoPackage(root, pkg)
	if !ok || pkg != path.Clean(pkg) || strings.Contains(rel, "...") || (rel != "." && !packagePattern.MatchString("./"+rel)) {
		return nil, errors.New("expected a single local Go package")
	}
	tests, helpers := map[string]bool{}, map[string]string{}
	for _, c := range group {
		if !token.IsIdentifier(c.Name) || !setupName.MatchString(c.Name) || helpers[c.Name] != "" || len(c.Tests) < 2 {
			return nil, errors.New("invalid or duplicate setup helper")
		}
		helpers[c.Name] = "pending"
		for _, name := range c.Tests {
			if !token.IsIdentifier(name) || !strings.HasPrefix(name, "Test") {
				return nil, errors.New("invalid Go test name")
			}
			tests[name] = true
		}
	}
	// Never trust a log to identify a runnable test or helper on its own.
	calls := setupCalls(root, rel, tests)
	for _, c := range group {
		if !slices.Equal(c.Tests, slices.Sorted(slices.Values(calls[c.Name]))) {
			return nil, fmt.Errorf("unmatched setup calls for %s", c.Name)
		}
	}
	flags, err := producerOutput(ctx, root, "go", "env", "GOFLAGS")
	if err != nil {
		return nil, err
	}
	if flags != "" {
		duration, ok := strings.CutPrefix(flags, "-timeout=")
		if _, err := time.ParseDuration(duration); !ok || err != nil {
			return nil, errors.New("setup replay cannot use filtered GOFLAGS")
		}
	}
	v, err := producerOutput(ctx, root, "go", "env", "GOVERSION")
	if err != nil {
		return nil, err
	}
	if version.Compare(v, "go1.25") < 0 {
		return nil, errors.New("setup replay requires Go 1.25+ for testing.T.Attr")
	}
	scratch, err := os.MkdirTemp("", "autopus-setup-")
	if err != nil {
		return nil, err
	}
	// autopus:allow unsafe-write removes only the private overlay directory just created by MkdirTemp.
	defer func() { _ = os.RemoveAll(scratch) }()
	// Private labels keep ordinary test attributes from being charged to a
	// helper when the input log was stale or a same-named call was shadowed.
	for i, c := range group {
		helpers[c.Name] = fmt.Sprintf("%s.%d", filepath.Base(scratch), i)
	}
	overlay, err := setupOverlay(root, rel, scratch, helpers, tests)
	if err != nil {
		return nil, err
	}
	pattern := "^(" + strings.Join(slices.Sorted(maps.Keys(tests)), "|") + ")$"
	target := "."
	if rel != "." {
		target = "./" + rel
	}
	cmd := exec.CommandContext(ctx, "go", "test", "-json", "-count=1", "-overlay", overlay, "-run", pattern, target)
	cmd.Dir = root
	processprobe.KillProcessGroupOnCancel(cmd)
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err = cmd.Start(); err != nil {
		return nil, err
	}
	report := TimingReport{measured: map[setupKey]*setupObservations{}}
	passed, parseErr := scanPackages(out, io.Discard, &report)
	if parseErr != nil {
		_, _ = io.Copy(io.Discard, out)
	}
	if err = cmd.Wait(); err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, fmt.Errorf("go test replay failed: %w", err)
	}
	if parseErr != nil {
		return nil, parseErr
	}
	if !slices.Equal(passed, []string{pkg}) {
		return nil, errors.New("setup replay failed or skipped tests")
	}
	for _, row := range report.Tests {
		if strings.Contains(row.Test, "/") {
			continue
		}
		if !tests[row.Test] || row.Package != pkg || row.Status != "pass" {
			return nil, errors.New("unexpected test in setup replay")
		}
		delete(tests, row.Test)
	}
	if len(tests) != 0 {
		return nil, errors.New("setup replay missed tests")
	}
	result := map[setupKey]*setupObservations{}
	for name, label := range helpers {
		key := setupKey{pkg, name}
		if report.measured[key] != nil {
			return nil, fmt.Errorf("duplicate setup attribute for %s", name)
		}
		result[key] = report.measured[setupKey{pkg, label}]
	}
	return result, nil
}
