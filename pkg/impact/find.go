package impact

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/insajin/autopus-adk/pkg/debt"
	"github.com/insajin/autopus-adk/pkg/setup"
	"github.com/insajin/autopus-adk/pkg/verifygate"
)

// Discovery describes possible reuse sites in one project. Text matches
// are leads for the implementer, not proof that two contracts coincide.
type Discovery struct {
	Path        string              `json:"path"`
	Owners      []Owner             `json:"owners"`
	Definitions []DiscoveryLocation `json:"definitions"`
	References  []DiscoveryLocation `json:"references"`
	Tests       []DiscoveryLocation `json:"tests"`
	Truncated   bool                `json:"truncated"`
}

// Owner is a match from the project's existing role registry.
type Owner struct {
	Role  string `json:"role"`
	Path  string `json:"path"`
	Draft bool   `json:"draft"`
}

// DiscoveryLocation identifies a line without copying source text or literals.
// Symbol is the nearby declaration when git grep provides one.
type DiscoveryLocation struct {
	File   string `json:"file"`
	Line   int    `json:"line"`
	Symbol string `json:"symbol,omitempty"`
}

const (
	maxLocations   = 24
	maxSearchBytes = 4 << 20
)

// Find searches the Git index, so an untracked file or a replacement
// symlink in the working tree cannot supply an apparent implementation.
func Find(ctx context.Context, repos []setup.RepoComponent, query string) ([]Discovery, error) {
	if len(query) > 128 || strings.TrimSpace(query) == "" || !utf8.ValidString(query) || strings.IndexFunc(query, func(r rune) bool { return !unicode.IsPrint(r) }) >= 0 {
		return nil, errors.New("--find requires a printable literal of 1 to 128 bytes")
	}
	result := make([]Discovery, 0, len(repos))
	for _, repo := range repos {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		r := Discovery{Path: repo.Path, Owners: []Owner{}, Definitions: []DiscoveryLocation{}, References: []DiscoveryLocation{}, Tests: []DiscoveryLocation{}}
		roles, err := debt.LoadConcepts(repo.AbsPath)
		if err != nil {
			return nil, fmt.Errorf("read roles in %q: %w", repo.Path, err)
		}
		needle := strings.ToLower(query)
		for _, role := range roles.Roles {
			if !strings.Contains(strings.ToLower(role.Name), needle) && !strings.Contains(strings.ToLower(role.Owner), needle) {
				continue
			}
			if len(r.Owners) >= maxLocations {
				r.Truncated = true
				break
			}
			r.Owners = append(r.Owners, Owner{Role: role.Name, Path: role.Owner, Draft: role.Draft || role.Owner == ""})
		}
		if err := r.grep(ctx, repo.AbsPath, query); err != nil {
			return nil, fmt.Errorf("find implementations in %q: %w", repo.Path, err)
		}
		result = append(result, r)
	}
	return result, nil
}

func (r *Discovery) grep(ctx context.Context, dir, query string) error {
	child, cancel := context.WithCancel(ctx)
	defer cancel()
	args := []string{"grep", "--cached", "--no-textconv", "--no-recurse-submodules", "--no-color", "--no-heading", "--no-break", "--no-column", "-InpzFi", "-e", query, "--", "*.go", "*.rs", "*.py"}
	for _, ext := range scriptExtensions {
		args = append(args, "*"+ext)
	}
	// Exclude harness and dependency trees before they can exhaust the
	// byte budget for tracked application code.
	for _, root := range ignoredRoots {
		args = append(args, ":(exclude)"+root+"/**")
	}
	cmd := exec.CommandContext(child, "git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_NO_LAZY_FETCH=1", "GIT_OPTIONAL_LOCKS=0")
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	data, readErr := io.ReadAll(io.LimitReader(stdout, maxSearchBytes+1))
	over := len(data) > maxSearchBytes
	if over || readErr != nil {
		cancel()
	}
	err = cmd.Wait()
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if readErr != nil {
		return readErr
	}
	if over {
		r.Truncated = true
		data = data[:bytes.LastIndexByte(data, '\n')+1]
	} else if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) && exit.ExitCode() == 1 {
			return nil
		}
		return err
	}
	return r.collect(data, strings.ToLower(query))
}

var declaration = regexp.MustCompile(`^(?:(?:export|default|async|pub(?:\([^)]*\))?|unsafe|declare|abstract)\s+)*(?:func(?:\s+\([^)]*\))?|function|fn|def|struct|enum|class|interface|const|var|let|type)\s+([a-zA-Z_$][a-zA-Z_0-9$]*)`)

// With -p -z -n Git emits both declaration context and literal hits as
// filename NUL line NUL text LF. Split the path first: it can contain LF.
func (r *Discovery) collect(data []byte, needle string) error {
	var lastFile, symbol string
	for len(data) > 0 {
		name, rest, fileOK := bytes.Cut(data, []byte{0})
		row, rest, rowOK := bytes.Cut(rest, []byte{0})
		line, tail, lineOK := bytes.Cut(rest, []byte{'\n'})
		data = tail
		n, err := strconv.Atoi(string(row))
		if !fileOK || !rowOK || !lineOK || err != nil || n < 1 {
			return errors.New("malformed git grep output")
		}
		file := string(name)
		if !productFile(file) || !verifygate.IsSource(file) || strings.Contains(file, "/node_modules/") || strings.Contains(file, "/vendor/") {
			continue
		}
		if file != lastFile {
			lastFile, symbol = file, ""
		}
		text := strings.TrimSpace(string(line))
		if strings.HasPrefix(text, "//") || strings.HasPrefix(text, "#") || strings.HasPrefix(text, "/*") {
			continue
		}
		match := declaration.FindStringSubmatch(text)
		if match != nil {
			symbol = match[1]
		}
		if !strings.Contains(strings.ToLower(text), needle) {
			continue
		}
		group := &r.References
		if verifygate.IsTest(file) {
			group = &r.Tests
		} else if match != nil && strings.Contains(strings.ToLower(symbol), needle) {
			group = &r.Definitions
		}
		if len(*group) >= maxLocations {
			r.Truncated = true
			continue
		}
		*group = append(*group, DiscoveryLocation{File: file, Line: n, Symbol: symbol})
	}
	return nil
}
