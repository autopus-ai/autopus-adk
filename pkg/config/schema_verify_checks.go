package config

import (
	"fmt"
	"time"
)

// MutationConf bounds `auto verify mutate` and its Stop hook step. Every
// field is optional; zero values take the command's defaults.
type MutationConf struct {
	// Max caps the mutants one check runs.
	Max int `yaml:"max,omitempty"`
	// Budget is a Go duration for the whole check run by hand.
	Budget string `yaml:"budget,omitempty"`
	// Parallel is how many mutants run at once.
	Parallel int `yaml:"parallel,omitempty"`
	// Stop lets the Stop hook run the check, report-only, after the tests
	// pass. Unset means on; AUTOPUS_MUTATION_STOP=off overrides it.
	Stop *bool `yaml:"stop,omitempty"`
	// StopBudget is a Go duration capping the Stop hook's share (default
	// 60s); the hook never gives it more than what its own budget has left.
	StopBudget string `yaml:"stop_budget,omitempty"`
	// StopMaxLines: the Stop hook runs the check only when the change adds
	// or edits at most this many Go lines (default 40); a larger change
	// gets one line asking the agent to run it.
	StopMaxLines int `yaml:"stop_max_lines,omitempty"`
	// Tags are build tags for go list and go test (e.g. "integration"),
	// so changed tests behind a tag run.
	Tags string `yaml:"tags,omitempty"`
}

// HostileCommand is a command the project declares for the hostile
// environment scenarios.
type HostileCommand struct {
	// Name is the command path below the binary, such as "verify stop".
	Name string `yaml:"name"`
	// Args replace the default read-only arguments (--help).
	Args []string `yaml:"args,omitempty"`
	// Paths are globs; a changed file matching one makes the command
	// touched even when its code did not change.
	Paths []string `yaml:"paths,omitempty"`
}

// HostileConf configures `auto verify hostile`.
type HostileConf struct {
	// Main is the ./dir of the main package to build; empty finds it.
	Main string `yaml:"main,omitempty"`
	// Commands add or refine commands to run.
	Commands []HostileCommand `yaml:"commands,omitempty"`
	// Timeout is a Go duration for one run of one command.
	Timeout string `yaml:"timeout,omitempty"`
	// Budget is a Go duration for the whole scenario set.
	Budget string `yaml:"budget,omitempty"`
}

// IsStopEnabled reports whether the Stop hook runs the mutation check.
func (m MutationConf) IsStopEnabled() bool { return m.Stop == nil || *m.Stop }

// Duration parses a duration field, def when empty or invalid.
func Duration(s string, def time.Duration) time.Duration {
	if d, err := time.ParseDuration(s); err == nil && d > 0 {
		return d
	}
	return def
}

func validateVerifyChecks(v VerifyConf) error {
	for name, s := range map[string]string{"verify.mutation.budget": v.Mutation.Budget,
		"verify.mutation.stop_budget": v.Mutation.StopBudget, "verify.hostile.timeout": v.Hostile.Timeout,
		"verify.hostile.budget": v.Hostile.Budget} {
		if s == "" {
			continue
		}
		if d, err := time.ParseDuration(s); err != nil || d <= 0 {
			return fmt.Errorf("%s: %q is not a positive Go duration", name, s)
		}
	}
	for _, c := range v.Hostile.Commands {
		if c.Name == "" {
			return fmt.Errorf("verify.hostile.commands: every entry needs a name")
		}
	}
	return nil
}
