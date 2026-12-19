package cli

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/insajin/autopus-adk/pkg/privatedir"
	"github.com/insajin/autopus-adk/pkg/verifygate"
)

const changedEvidenceVersion = "autopus.verify.changed/v2"

// Evidence is private to this user, expires quickly and contains no source,
// command output, file names or environment values.
type changedEvidence struct {
	Schema      string
	Plan        string
	Source      string
	Environment string
	PassedAt    time.Time
	Result      string `json:",omitempty"`
	FailureStep string `json:",omitempty"`
}

func changedDigest(value any) string {
	data, _ := json.Marshal(value)
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func digestInput(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func changedIdentity(ctx context.Context, report impactReport) (changedEvidence, error) {
	environment := os.Environ()
	slices.Sort(environment)
	environment = append(environment, runtime.GOOS, runtime.GOARCH, runtime.Version())
	var sources []string
	for _, p := range report.Projects {
		tree := verifygate.TreeHash(ctx, p.Root, "")
		if strings.HasPrefix(tree, "unlisted-") {
			return changedEvidence{}, errors.New("Git snapshot unavailable")
		}
		sources = append(sources, p.Root, tree)
	}
	// Check actual tool identities in addition to PATH. The effective Go
	// toolchain may differ by module, especially under GOTOOLCHAIN=auto.
	seen := map[string]bool{}
	for _, s := range report.Steps {
		if skip, unavailable := verifygate.Precheck(verifygate.Step{Argv: s.Argv, Name: s.Name}); unavailable {
			return changedEvidence{}, errors.New(skip.Reason)
		}

		name := s.Argv[0]
		if name == "go" && !seen["go:"+s.Dir] {
			if err := verifyGoInputs(ctx, s.Dir); err != nil {
				return changedEvidence{}, err
			}
			env := verifygate.EnvDigest(ctx, s.Dir)
			if env == "" {
				return changedEvidence{}, errors.New("Go environment unavailable")
			}
			environment = append(environment, s.Dir, env)
			seen["go:"+s.Dir] = true
		}
		// Script runners can resolve ignored, linked or hoisted dependencies.
		// Neither a lockfile nor the node_modules directory mtime proves
		// those bytes. Classify by executable, independent of display names.
		switch strings.ToLower(strings.TrimSuffix(filepath.Base(name), ".cmd")) {
		case "npm", "npx", "pnpm", "yarn", "bun", "node", "corepack":
			return changedEvidence{}, errors.New("package scripts require a fresh check")
		}
		if !seen[name] {
			path, err := exec.LookPath(name)
			if err != nil {
				return changedEvidence{}, err
			}
			digest, err := digestInput(path)
			if err != nil {
				return changedEvidence{}, err
			}
			environment = append(environment, name, path, digest)
			seen[name] = true
		}
		if !seen["config:"+s.Dir] {
			inputs, err := verificationInputs(s.Dir)
			if err != nil {
				return changedEvidence{}, err
			}
			sources = append(sources, inputs...)
			seen["config:"+s.Dir] = true
		}
	}
	return changedEvidence{Schema: changedEvidenceVersion, Plan: changedDigest(report.Steps), Source: changedDigest(sources), Environment: changedDigest(environment)}, nil
}

func verificationInputs(dir string) ([]string, error) {
	var inputs []string
	for _, pattern := range []string{".env*", "autopus.yaml", "go.mod", "go.sum", "go.work*", "package.json", "package-lock.json", "yarn.lock", "pnpm-lock.yaml", "bun.lock*", "Cargo.lock", "node_modules/.package-lock.json", "node_modules/.modules.yaml", "tsconfig*.json", ".npmrc", ".autopus/qa/test-scenarios/*.yaml"} {
		files, err := filepath.Glob(filepath.Join(dir, pattern))
		if err != nil {
			return nil, err
		}
		for _, file := range files {
			info, err := os.Lstat(file)
			if err != nil || !info.Mode().IsRegular() {
				return nil, errors.New("non-regular verification input")
			}
			digest, err := digestInput(file)
			if err != nil {
				return nil, err
			}
			inputs = append(inputs, file, digest)
		}
	}
	return inputs, nil
}

type changedCache struct{ dir, name string }

func cacheFor(report impactReport) changedCache {
	var roots []string
	for _, p := range report.Projects {
		roots = append(roots, p.Root)
	}
	return changedCacheForRoots(roots)
}

func changedCacheForRoots(roots []string) changedCache {
	return changedCache{dir: privatedir.Path("verification"), name: changedDigest(roots) + ".json"}
}

func (c changedCache) previous() (changedEvidence, error) {
	var prev changedEvidence
	// Refuse links before the private cache helper creates the directory.
	for dir := c.dir; filepath.Dir(dir) != dir; dir = filepath.Dir(dir) {
		if runtime.GOOS == "darwin" && (dir == "/tmp" || dir == "/var") {
			continue
		}
		info, err := os.Lstat(dir)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil || !info.IsDir() {
			return prev, privatedir.ErrUnsafe
		}
	}
	if info, err := os.Lstat(filepath.Join(c.dir, c.name)); err == nil && (!info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 || info.Size() > 4096) {
		return prev, privatedir.ErrUnsafe
	}
	data, err := privatedir.ReadFile(c.dir, c.name)
	if err != nil {
		return prev, err
	}
	if err = json.Unmarshal(data, &prev); err != nil || prev.Schema != changedEvidenceVersion {
		return prev, errors.New("unrecognized verification record")
	}
	return prev, nil
}

func (c changedCache) decision(next changedEvidence, force bool) (bool, string) {
	if force {
		return false, "forced"
	}
	prev, err := c.previous()
	switch {
	case err != nil:
		return false, "no trusted success record"
	case prev.PassedAt.IsZero():
		return false, "previous verification incomplete"
	case prev.Environment != next.Environment:
		return false, "toolchain or environment changed"
	case prev.Plan != next.Plan:
		return false, "verification scope changed"
	case prev.Source != next.Source:
		return false, "source or configuration changed"
	case time.Since(prev.PassedAt) < 0 || time.Since(prev.PassedAt) > time.Hour:
		return false, "record expired"
	default:
		return true, "same checks, source, configuration and environment passed within one hour"
	}
}

func (c changedCache) write(e changedEvidence) error {
	// Leave anything other than our own private record untouched.
	if _, err := c.previous(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	data, err := json.Marshal(e)
	if err != nil {
		return err
	}
	return privatedir.WriteFile(c.dir, c.name, data)
}

// Local replacements and go.work can pull in code outside the selected
// repositories. Run checks normally but never reuse an incomplete snapshot.
func verifyGoInputs(ctx context.Context, dir string) error {
	body, err := os.ReadFile(filepath.Join(dir, "go.mod"))
	if err != nil {
		return err
	}
	if bytes.Contains(body, []byte("=>")) {
		return errors.New("Go module replacements require a fresh check")
	}
	cmd := exec.CommandContext(ctx, "go", "env", "GOWORK")
	cmd.Dir = dir
	work, err := cmd.Output()
	if err != nil {
		return err
	}
	if value := strings.TrimSpace(string(work)); value != "" && value != "off" {
		return errors.New("Go workspace requires a fresh check")
	}
	return nil
}
