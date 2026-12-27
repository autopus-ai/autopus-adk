package setup

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

const workspaceConfigPath = ".autopus/workspace.yaml"

// ConfiguredWorkspaceRepositories extends the ordinary shallow scan with
// explicitly declared repositories only. Invalid entries abort the operation
// before any workspace command can update a partial set.
func ConfiguredWorkspaceRepositories(dir string) ([]RepoComponent, error) {
	root, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	paths, err := DeclaredWorkspacePaths(root)
	if err != nil {
		return nil, err
	}
	repos := collectRepoComponents(root)
	seen := map[string]bool{}
	for _, repo := range repos {
		seen[repo.Path] = true
	}
	for _, rel := range paths {
		if seen[rel] {
			continue
		}
		component, err := scanRepoComponent(root, filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			return nil, err
		}
		repos = append(repos, *component)
		seen[rel] = true
	}
	sort.Slice(repos, func(i, j int) bool { return repos[i].Path < repos[j].Path })
	return repos, nil
}

// DeclaredWorkspacePaths returns only the validated paths explicitly listed
// in .autopus/workspace.yaml. A shallow scan is unsuitable for callers that
// run commands in the repositories they discover.
func DeclaredWorkspacePaths(root string) ([]string, error) {
	handle, err := os.OpenRoot(root)
	if err != nil {
		return nil, err
	}
	defer func() { _ = handle.Close() }()
	paths, err := readWorkspaceRepositories(handle)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", workspaceConfigPath, err)
	}
	for _, rel := range paths {
		if !fs.ValidPath(rel) || !filepath.IsLocal(rel) || strings.ContainsAny(rel, "\\,:\r\n") || strings.TrimSpace(rel) != rel {
			return nil, fmt.Errorf("%s: invalid repository path %q", workspaceConfigPath, rel)
		}
		if err := checkWorkspaceComponents(handle, rel); err != nil {
			return nil, fmt.Errorf("%s: repository %q: %w", workspaceConfigPath, rel, err)
		}
	}
	return paths, nil
}

func checkWorkspaceComponents(root *os.Root, rel string) error {
	path := "."
	for _, part := range strings.Split(rel, "/") {
		if part == ".git" || part == ".autopus" {
			return errors.New("repository under metadata directory")
		}
		path = filepath.Join(path, part)
		info, err := root.Lstat(path)
		if err != nil {
			return err
		}
		if !info.IsDir() {
			return errors.New("expected directory without symbolic links")
		}
	}
	info, err := root.Lstat(filepath.Join(path, ".git"))
	if err != nil || (!info.IsDir() && !info.Mode().IsRegular()) {
		return errors.New("expected a Git repository")
	}
	return nil
}

func readWorkspaceRepositories(root *os.Root) ([]string, error) {
	for _, path := range []string{".autopus", workspaceConfigPath} {
		info, err := root.Lstat(filepath.FromSlash(path))
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil
		}
		if err != nil {
			return nil, err
		}
		if path == ".autopus" && !info.IsDir() || path == workspaceConfigPath && (!info.Mode().IsRegular() || info.Size() > 1<<20) {
			return nil, errors.New("expected regular workspace config without symlinks (max 1 MiB)")
		}
	}
	file, err := root.Open(filepath.FromSlash(workspaceConfigPath))
	if err != nil {
		return nil, err
	}
	defer file.Close()
	var cfg struct {
		Repositories []string `yaml:"repositories"`
	}
	decoder := yaml.NewDecoder(io.LimitReader(file, 1<<20))
	decoder.KnownFields(true)
	if err := decoder.Decode(&cfg); err != nil {
		return nil, err
	}
	if decoder.Decode(new(any)) != io.EOF {
		return nil, errors.New("expected a single YAML document")
	}
	return cfg.Repositories, nil
}
