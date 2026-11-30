package adapter

import (
	"strings"

	"github.com/insajin/autopus-adk/pkg/config"
)

// GeneratedMapping maps generated content to targetPath. The file is fully
// owned by the adapter, so every run overwrites it.
func GeneratedMapping(targetPath, content string) FileMapping {
	return FileMapping{
		TargetPath:      targetPath,
		OverwritePolicy: OverwriteAlways,
		Checksum:        Checksum(content),
		Content:         []byte(content),
	}
}

// MappingSet accumulates mappings from several preparation steps.
type MappingSet struct {
	Files []FileMapping
}

// Add appends items unless err is set, which it returns unchanged so a caller
// can write `if err := set.Add(prepare()); err != nil`.
func (s *MappingSet) Add(items []FileMapping, err error) error {
	if err != nil {
		return err
	}
	s.Files = append(s.Files, items...)
	return nil
}

// JoinMappings runs each preparation step against cfg in order and
// concatenates the results, stopping at the first error.
func JoinMappings(cfg *config.HarnessConfig, steps ...func(*config.HarnessConfig) ([]FileMapping, error)) ([]FileMapping, error) {
	var set MappingSet
	for _, step := range steps {
		if err := set.Add(step(cfg)); err != nil {
			return nil, err
		}
	}
	return set.Files, nil
}

// EachMapping calls fn for every mapping, stopping at the first error.
func EachMapping(files []FileMapping, fn func(FileMapping) error) error {
	for _, file := range files {
		if err := fn(file); err != nil {
			return err
		}
	}
	return nil
}

// WorkflowMappings renders every spec and places the result at target(spec).
func WorkflowMappings(
	specs []WorkflowSpec,
	render func(WorkflowSpec) (string, error),
	target func(WorkflowSpec) string,
) ([]FileMapping, error) {
	files := make([]FileMapping, 0, len(specs))
	for _, spec := range specs {
		rendered, err := render(spec)
		if err != nil {
			return nil, err
		}
		files = append(files, GeneratedMapping(target(spec), rendered))
	}
	return files, nil
}

// IsWorkflowName reports whether name is the skill name of one of specs.
func IsWorkflowName(specs []WorkflowSpec, name string) bool {
	for _, spec := range specs {
		if spec.Name == name {
			return true
		}
	}
	return false
}

// RejectSymlinkRoots applies RejectSymlinkComponents to every path.
func RejectSymlinkRoots(root string, paths []string) error {
	for _, path := range paths {
		if err := RejectSymlinkComponents(root, path); err != nil {
			return err
		}
	}
	return nil
}

// UnsupportedClaudeTeamSurface renames Claude-only team primitives and the
// team skill references so a platform without them exposes nothing callable.
func UnsupportedClaudeTeamSurface(body string) string {
	return strings.NewReplacer(
		"TeamCreate", "unsupported_claude_team_create",
		"TeamDelete", "unsupported_claude_team_delete",
		"SendMessage", "unsupported_claude_team_message",
		"agent-teams/SKILL.md", "unsupported-team-mode.md",
		"skills/autopus/agent-teams.md", "unsupported-team-mode.md",
	).Replace(body)
}

// RewriteMappings returns a copy of files whose content is replaced by
// rewrite(file, body), with the checksum recomputed.
func RewriteMappings(files []FileMapping, rewrite func(file FileMapping, body string) string) []FileMapping {
	rewritten := make([]FileMapping, len(files))
	for i, file := range files {
		file.Content = []byte(rewrite(file, string(file.Content)))
		file.Checksum = Checksum(string(file.Content))
		rewritten[i] = file
	}
	return rewritten
}
