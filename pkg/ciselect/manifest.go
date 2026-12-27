// Package ciselect predicts tests for a Git change and audits that prediction
// against a full run. It never makes the prediction a replacement for CI.
package ciselect

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strings"

	"github.com/insajin/autopus-adk/pkg/setup"
	"github.com/insajin/autopus-adk/pkg/verifygate"
)

// SelectionIndex binds one producer's inventory to the commit that ran it.
// Complete is an explicit attestation by that producer, not inferred.
type SelectionIndex struct {
	Commit   string            `json:"commit"`
	Complete bool              `json:"complete"`
	Shared   []string          `json:"shared,omitempty"`
	Tests    []TestObservation `json:"tests"`
}

type TestObservation struct {
	ID        string   `json:"id"`
	Status    string   `json:"status"`
	File      string   `json:"file,omitempty"`
	Inputs    []string `json:"inputs,omitempty"`
	Mandatory bool     `json:"mandatory,omitempty"`
	Discovery bool     `json:"discovery,omitempty"`
}

// Decode reads data only. Unknown fields, including commands, are invalid.
func Decode(r io.Reader) (SelectionIndex, error) {
	var m SelectionIndex
	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&m); err != nil {
		return m, err
	}
	if dec.Decode(new(any)) != io.EOF {
		return m, errors.New("expected one manifest")
	}
	return m, nil
}

func git(ctx context.Context, root string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", append([]string{"-C", root}, args...)...)
	b, err := cmd.Output()
	return strings.TrimSuffix(string(b), "\n"), err
}

func clean(ctx context.Context, root string) bool {
	_, paths, ok := verifygate.ChangedFiles(ctx, root)
	if !ok || len(paths) > 0 {
		return false
	}
	// ChangedFiles omits deletions and harness state. Tracked changes to
	// either invalidate a claim that this was the committed source.
	_, err := git(ctx, root, "diff", "--quiet", "--no-ext-diff", "HEAD", "--")
	return err == nil
}

func (m SelectionIndex) validate(index bool) error {
	if !m.Complete || len(m.Tests) == 0 {
		return errors.New("incomplete test inventory")
	}
	seen := map[string]bool{}
	for _, o := range m.Tests {
		if strings.TrimSpace(o.ID) == "" || seen[o.ID] {
			return errors.New("missing or duplicate test ID")
		}
		seen[o.ID] = true
		if o.Status != "pass" && o.Status != "fail" && o.Status != "skip" {
			return fmt.Errorf("missing or invalid outcome for %q", o.ID)
		}
		if index && !validPath(o.File) {
			return fmt.Errorf("missing or invalid file for %q", o.ID)
		}
		for _, f := range o.Inputs {
			if !validPath(f) {
				return fmt.Errorf("invalid input for %q", o.ID)
			}
		}
	}
	for _, f := range m.Shared {
		if !validPath(f) {
			return errors.New("invalid shared input")
		}
	}
	return nil
}

func validPath(f string) bool {
	return fs.ValidPath(f) && f != "." && !strings.ContainsAny(f, "\\\x00")
}

// Record imports per-test observations. An optional Go profile must be
// collected for just that test. No path named by a profile is opened.
func Record(ctx context.Context, root string, m *SelectionIndex, profiles []string) error {
	if err := m.validate(true); err != nil {
		return err
	}
	commit, err := git(ctx, root, "rev-parse", "--verify", "HEAD")
	if err != nil || commit == "" || commit != m.Commit || !clean(ctx, root) {
		return errors.New("observations need a clean checkout of their commit")
	}
	if len(profiles) > 0 {
		repo, err := setup.ScanRepoComponent(root)
		if err != nil {
			return err
		}
		if repo.ModulePath == "" {
			return errors.New("Go coverage requires a root go.mod")
		}
		for _, profile := range profiles {
			id, file, ok := strings.Cut(profile, "=")
			i := slices.IndexFunc(m.Tests, func(o TestObservation) bool { return o.ID == id })
			if !ok || i < 0 || !strings.HasSuffix(m.Tests[i].File, ".go") {
				return fmt.Errorf("expected Go test ID=profile, got %q", profile)
			}
			inputs, err := coveredFiles(file, repo.ModulePath)
			if err != nil {
				return err
			}
			m.Tests[i].Inputs = append(m.Tests[i].Inputs, inputs...)
		}
	}
	for i, o := range m.Tests {
		slices.Sort(o.Inputs)
		m.Tests[i].Inputs = slices.Compact(o.Inputs)
	}
	return m.checkPaths(ctx, root)
}

func (m SelectionIndex) checkPaths(ctx context.Context, root string) error {
	list, err := git(ctx, root, "ls-tree", "-rz", "--name-only", m.Commit, "--")
	if err != nil {
		return err
	}
	known := map[string]bool{}
	for _, name := range strings.Split(list, "\x00") {
		known[name] = true
	}
	check := func(f string) error {
		if !known[f] {
			return fmt.Errorf("untracked baseline path %q", f)
		}
		return nil
	}
	for _, f := range m.Shared {
		if err := check(f); err != nil {
			return err
		}
	}
	for _, o := range m.Tests {
		if err := check(o.File); err != nil {
			return err
		}
		for _, f := range o.Inputs {
			if err := check(f); err != nil {
				return err
			}
		}
	}
	return nil
}

var block = regexp.MustCompile(`^(.+):[0-9]+\.[0-9]+,[0-9]+\.[0-9]+ [0-9]+ ([0-9]+)$`)

func coveredFiles(file, module string) ([]string, error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	s := bufio.NewScanner(f)
	if !s.Scan() || !slices.Contains([]string{"mode: set", "mode: count", "mode: atomic"}, s.Text()) {
		return nil, errors.New("invalid Go coverage mode")
	}
	seen := map[string]bool{}
	var paths []string
	for s.Scan() {
		parts := block.FindStringSubmatch(s.Text())
		if parts == nil {
			return nil, errors.New("invalid Go coverage block")
		}
		name, local := strings.CutPrefix(parts[1], module+"/")
		if local && strings.Trim(parts[2], "0") != "" && !seen[name] {
			seen[name] = true
			paths = append(paths, name)
		}
	}
	if err := s.Err(); err != nil {
		return nil, err
	}
	if len(paths) == 0 {
		return nil, errors.New("Go profile has no executed local statements")
	}
	return paths, nil
}
