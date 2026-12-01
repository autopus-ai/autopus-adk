package projctx

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os/exec"
	"path"
	"sort"
	"strings"

	"github.com/insajin/autopus-adk/pkg/checklist"
	"github.com/insajin/autopus-adk/pkg/harnessfb"
)

// Locations. FactsDir and IndexFile are inside the work tree and are
// committed. Proposals, rejections and machine facts live inside the
// common git directory: no commit writes it and no clone copies it, so they
// stay on this machine and are shared by its linked worktrees.
const (
	FactsDir     = ".autopus/context"
	IndexName    = "index.md"
	IndexFile    = FactsDir + "/" + IndexName
	proposalsDir = "autopus/context/proposals"
	rejectedDir  = "autopus/context/rejected"
	machineDir   = "autopus/context/machine"
)

// Store is one work tree's context: root is the work tree, git its common
// git directory.
type Store struct {
	Root string
	Git  string
}

// ErrNoGit means the directory is not in a git repository, so there is no
// machine-local place for proposals.
var ErrNoGit = errors.New("git 저장소가 아니어서 제안을 기록할 곳이 없습니다")

// Open finds the work tree dir is in and its common git directory.
func Open(ctx context.Context, dir string) (Store, error) {
	top, err := gitOut(ctx, dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return Store{}, ErrNoGit
	}
	git, err := gitOut(ctx, dir, "rev-parse", "--path-format=absolute", "--git-common-dir")
	if err != nil {
		return Store{}, ErrNoGit
	}
	return Store{Root: top, Git: git}, nil
}

func gitOut(ctx context.Context, dir string, args ...string) (string, error) {
	out, err := exec.CommandContext(ctx, "git", append([]string{"-C", dir}, args...)...).Output()
	return strings.TrimSpace(string(out)), err
}

// Approved reads the committed repository facts, sorted by id. Other files
// in the directory (the index, files other tools keep there) are skipped.
func (s Store) Approved() ([]Fact, error) {
	return readFacts(s.Root, FactsDir, ".md")
}

// Machine reads the facts kept for this machine only.
func (s Store) Machine() ([]Fact, error) { return readFacts(s.Git, machineDir, ".md") }

// Pending reads the proposals waiting for a decision.
func (s Store) Pending() ([]Fact, error) {
	names, err := checklist.ListFiles(s.Git, proposalsDir, ".json")
	if err != nil {
		return nil, err
	}
	out := []Fact{}
	for _, name := range names {
		data, err := harnessfb.ReadFile(s.Git, path.Join(proposalsDir, name))
		if err != nil {
			continue
		}
		var f Fact
		if json.Unmarshal(data, &f) == nil && ValidID(f.ID) {
			out = append(out, f.Labelled())
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

func readFacts(root, dir, suffix string) ([]Fact, error) {
	names, err := checklist.ListFiles(root, dir, suffix)
	if err != nil {
		return nil, err
	}
	out := []Fact{}
	for _, name := range names {
		if name == IndexName {
			continue
		}
		data, err := harnessfb.ReadFile(root, path.Join(dir, name))
		if err != nil {
			continue
		}
		if f, err := ParseFact(data); err == nil && f.ID+suffix == name {
			out = append(out, f)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

// Find looks a fact up by id: pending first, then approved, then machine.
// where is "pending", "repo" or "machine".
func (s Store) Find(id string) (f Fact, where string, err error) {
	if !ValidID(id) {
		return f, "", fmt.Errorf("잘못된 사실 id: %q", id)
	}
	for _, l := range s.groups() {
		facts, err := l.load()
		if err != nil {
			return f, "", err
		}
		for _, f := range facts {
			if f.ID == id {
				return f, l.where, nil
			}
		}
	}
	return f, "", fmt.Errorf("%s: %w", id, fs.ErrNotExist)
}

// factGroup is one place facts are kept: pending, repo or machine.
type factGroup struct {
	where string
	load  func() ([]Fact, error)
}

func (s Store) groups() []factGroup {
	return []factGroup{{"pending", s.Pending}, {"repo", s.Approved}, {"machine", s.Machine}}
}

func (s Store) savePending(f Fact) error {
	data, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return err
	}
	return harnessfb.WriteFile(s.Git, path.Join(proposalsDir, f.ID+".json"), append(data, '\n'))
}

func (s Store) dropPending(id string) error {
	return harnessfb.RemoveFile(s.Git, path.Join(proposalsDir, id+".json"))
}

func (s Store) rejected(id string) bool {
	_, err := harnessfb.ReadFile(s.Git, path.Join(rejectedDir, id))
	return err == nil
}
