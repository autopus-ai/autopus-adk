package release

import (
	"path/filepath"
	"time"

	"github.com/google/uuid"

	"github.com/insajin/autopus-adk/pkg/qa/desktopobserve"
)

type Options struct {
	// Pin journeys by lane/id even when their pack is missing.
	RequiredJourneys []string
	// CheckExec lets the CLI verify the full regression receipt after lanes finish.
	CheckExec func() (string, error)

	ProjectDir      string
	Profile         string
	Output          string
	RunOutputRoot   string
	Command         string
	DryRun          bool
	Roadmap         bool
	RuntimeProvider desktopobserve.RuntimeProvider
	Runner          LaneRunner
	Now             func() time.Time
	NewID           func() string
}

// @AX:NOTE [AUTO] @AX:SPEC: SPEC-QAMESH-004: default release paths stay under project .autopus QA roots to avoid generated surface writes.
func normalizeOptions(opts Options) Options {
	if opts.ProjectDir == "" {
		opts.ProjectDir = "."
	}
	if opts.Profile == "" {
		opts.Profile = ProfilePrelaunch
	}
	if opts.Output == "" {
		opts.Output = filepath.Join(opts.ProjectDir, ".autopus", "qa", "releases")
	}
	if opts.RunOutputRoot == "" {
		opts.RunOutputRoot = filepath.Join(opts.ProjectDir, ".autopus", "qa", "runs")
	}
	if opts.Command == "" {
		opts.Command = "auto qa release"
	}
	if opts.Now == nil {
		opts.Now = func() time.Time { return time.Now().UTC() }
	}
	if opts.NewID == nil {
		opts.NewID = func() string { return "release-" + uuid.NewString() }
	}
	return opts
}
