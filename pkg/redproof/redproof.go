// Package redproof checks that a deliberately broken implementation makes a
// Go test fail for the reason the test exists. A red test alone proves
// little: a fixture that no longer loads or a tree that does not build is
// red too.
package redproof

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// Verdict is the result of the isolated regression check.
type Verdict string

const (
	Proven       Verdict = "proven"       // failed, and said the expected phrase
	Survived     Verdict = "survived"     // still passes on the broken code
	WrongReason  Verdict = "wrong_reason" // failed without the expected phrase
	BuildFailed  Verdict = "build_failed" // the broken code or its test does not compile
	Inconclusive Verdict = "inconclusive" // the unbroken run is no reference
)

// ExitUsage is the status of a call that cannot be run at all.
const ExitUsage = 2

// ExitCode tells the verdicts apart for a script.
func (v Verdict) ExitCode() int {
	switch v {
	case Proven:
		return 0
	case Survived:
		return 3
	case WrongReason:
		return 4
	case BuildFailed:
		return 5
	}
	return 6
}

// ErrUsage marks a request that cannot be run.
var ErrUsage = errors.New("usage")

// Options describe one check.
type Options struct {
	Dir      string   // where go runs
	Test     string   // the test's name, subtest path included
	Package  string   // one package pattern
	Overlays []string // <file in the tree>=<broken copy>
	Expect   string   // literal phrase the failure must print
	Tags     string
	Timeout  time.Duration // per run
}

// Report is the outcome of a check.
type Report struct {
	Verdict Verdict  `json:"verdict"`
	Test    string   `json:"test"`
	Expect  string   `json:"expect"`
	Reason  string   `json:"reason"`
	Output  []string `json:"output,omitempty"` // what the broken run's test printed
}

var testName = regexp.MustCompile(`^Test[\pL\pN_]*(/\S+)*$`)

// Check runs the test on the tree as it is, then with the broken files laid
// over it (go test -overlay; the tree is never written).
func Check(ctx context.Context, o Options) (Report, error) {
	r := Report{Test: o.Test, Expect: o.Expect}
	// go matches overlay entries against the directory it runs in, so both
	// are spelled without symbolic links.
	dir, err := filepath.Abs(o.Dir)
	if err == nil {
		dir, err = filepath.EvalSymlinks(dir)
	}
	if err != nil {
		return r, fmt.Errorf("%w: %v", ErrUsage, err)
	}
	o.Dir = dir
	overlay, err := o.overlay()
	if err != nil {
		return r, err
	}
	scratch, err := os.MkdirTemp("", "autopus-red-")
	if err != nil {
		return r, err
	}
	defer func() { _ = os.RemoveAll(scratch) }() // autopus:allow unsafe-write the directory made above
	file := filepath.Join(scratch, "overlay.json")
	if err := writeOverlay(file, overlay); err != nil {
		return r, err
	}
	before, err := o.run(ctx, "")
	if err != nil {
		return r, err
	}
	switch {
	case before.timedOut:
		return r.with(Inconclusive, "the test did not finish on the unbroken tree within "+o.Timeout.String()), nil
	case before.build:
		return r.with(Inconclusive, "the unbroken tree does not build", before.lines...), nil
	case before.action == "":
		return r.with(Inconclusive, "no test named "+o.Test+" ran in "+o.Package, before.lines...), nil
	case before.action != "pass" || before.unsuccessful:
		return r.with(Inconclusive, "the test does not pass on the unbroken tree ("+before.action+")", before.lines...), nil
	case before.says(o.Expect):
		return r.with(Inconclusive, "the passing run prints the expected phrase too, so it does not name the failure"), nil
	}
	after, err := o.run(ctx, file)
	if err != nil {
		return r, err
	}
	switch {
	case after.timedOut:
		return r.with(WrongReason, "the broken run did not finish within "+o.Timeout.String(), after.lines...), nil
	case after.build:
		return r.with(BuildFailed, "the broken code does not compile, so the test never ran", after.lines...), nil
	case after.crashed:
		return r.with(WrongReason, "the broken run crashed", after.lines...), nil
	case after.action == "pass" && !after.unsuccessful:
		if unused, err := o.unused(ctx, scratch, overlay); err != nil {
			return r, err
		} else if unused != "" {
			return r.with(Inconclusive, "the test does not build "+unused+", so breaking it shows nothing"), nil
		}
		return r.with(Survived, "the test passes on the broken code: it does not check this"), nil
	case after.action != "fail" || !after.unsuccessful:
		return r.with(WrongReason, "the test did not fail on the broken code ("+cmpOr(after.action, "it never finished")+")", after.lines...), nil
	case !after.says(o.Expect):
		return r.with(WrongReason, "the test failed without the expected phrase", after.lines...), nil
	}
	// A change to the fixture or environment can outlive the overlay.
	// Recheck only a prospective proof, without charging surviving mutants.
	restored, err := o.run(ctx, "")
	if err != nil {
		return r, err
	}
	if restored.action != "pass" || restored.unsuccessful || restored.timedOut || restored.build || restored.says(o.Expect) {
		return r.with(Inconclusive, "the original test did not pass cleanly after the overlay", restored.lines...), nil
	}
	return r.with(Proven, "the intended assertion failed on the broken code and the original passed before and after", after.lines...), nil
}

func writeOverlay(file string, replace map[string]string) error {
	data, err := json.Marshal(map[string]map[string]string{"Replace": replace})
	if err != nil {
		return err
	}
	return os.WriteFile(file, data, 0o600) // autopus:allow unsafe-write inside the scratch directory
}

// unused names a replaced file the test binary is not built from: text that
// is not Go in its place goes unnoticed.
func (o Options) unused(ctx context.Context, scratch string, overlay map[string]string) (string, error) {
	junk, file := filepath.Join(scratch, "junk.txt"), filepath.Join(scratch, "junk.json")
	// autopus:allow unsafe-write inside the scratch directory
	if err := os.WriteFile(junk, []byte("not go\n"), 0o600); err != nil {
		return "", err
	}
	for name := range overlay {
		if err := writeOverlay(file, map[string]string{name: junk}); err != nil {
			return "", err
		}
		res, err := o.run(ctx, file)
		if err != nil {
			return "", err
		}
		if res.action == "pass" {
			return name, nil
		}
	}
	return "", nil
}

func (r Report) with(v Verdict, reason string, lines ...string) Report {
	r.Verdict, r.Reason, r.Output = v, reason, lines[:min(len(lines), 40)]
	return r
}

func cmpOr(s, fallback string) string {
	if s == "" {
		return fallback
	}
	return s
}

// overlay resolves the replaced files; each must exist, and its broken copy
// must differ, or the second run repeats the first.
func (o Options) overlay() (map[string]string, error) {
	switch {
	case !testName.MatchString(o.Test):
		return nil, fmt.Errorf("%w: --test takes one test name such as TestRetry or TestRetry/empty, got %q", ErrUsage, o.Test)
	case strings.TrimSpace(o.Expect) == "" || strings.Contains(o.Expect, "\n"):
		return nil, fmt.Errorf("%w: --expect takes one line of the failure message the broken rule must print", ErrUsage)
	case strings.HasPrefix(o.Package, "-") || strings.Contains(o.Package, "..."):
		return nil, fmt.Errorf("%w: --package takes one package, got %q", ErrUsage, o.Package)
	case len(o.Overlays) == 0:
		return nil, fmt.Errorf("%w: --overlay <file>=<broken copy> is required", ErrUsage)
	}
	out := map[string]string{}
	for _, pair := range o.Overlays {
		name, broken, ok := strings.Cut(pair, "=")
		if !ok || name == "" || broken == "" {
			return nil, fmt.Errorf("%w: --overlay takes <file>=<broken copy>, got %q", ErrUsage, pair)
		}
		if strings.HasSuffix(name, "_test.go") {
			return nil, fmt.Errorf("%w: %s is a test; break the code it checks", ErrUsage, name)
		}
		var err error
		if name, err = o.abs(name); err != nil {
			return nil, err
		}
		if broken, err = o.abs(broken); err != nil {
			return nil, err
		}
		now, err := os.ReadFile(name)
		if err != nil {
			return nil, fmt.Errorf("%w: %v", ErrUsage, err)
		}
		then, err := os.ReadFile(broken)
		if err != nil {
			return nil, fmt.Errorf("%w: %v", ErrUsage, err)
		}
		if bytes.Equal(now, then) {
			return nil, fmt.Errorf("%w: %s is identical to the file it replaces", ErrUsage, broken)
		}
		out[name] = broken
	}
	return out, nil
}

// abs resolves the directory's symbolic links: go matches overlay entries
// against the paths it finds, not the ones the caller spelled.
func (o Options) abs(p string) (string, error) {
	if !filepath.IsAbs(p) {
		p = filepath.Join(o.Dir, p)
	}
	dir, err := filepath.EvalSymlinks(filepath.Dir(p))
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrUsage, err)
	}
	if dir, err = filepath.Abs(dir); err != nil {
		return "", err
	}
	return filepath.Join(dir, filepath.Base(p)), nil
}
