package cli

import (
	"bytes"
	"io"
	"os"

	"github.com/spf13/cobra"

	"github.com/insajin/autopus-adk/pkg/config"
	"github.com/insajin/autopus-adk/pkg/rulecond"
)

// stickyRootMarkers is the directory evidence REQ-STICKYRULE-FIRE-12 accepts as
// a project root: a `.claude` directory and nothing else. The sticky body root
// and the manifest both live under it, so a checkout without one has nothing to
// inject and must say so rather than resolve to a root with no installed
// surface. The shared walk adds one non-directory fallback on top, the regular
// autopus.yaml every configured project has.
var stickyRootMarkers = []string{".claude"}

// stickyPayloadBytes bounds the prompt payload read, as the runtime does.
const stickyPayloadBytes = 1 << 20

// unresolvedRootLine is the single diagnostic the unresolved-root case writes.
// It names no path, so a misconfigured working directory is observable without
// the working directory itself reaching stderr (REQ-STICKYRULE-FIRE-04).
const unresolvedRootLine = "sticky project_root_unresolved"

// newRulesStickyCmd builds the UserPromptSubmit entry point. The generated
// sticky hook invokes this command once before each user turn.
func newRulesStickyCmd() *cobra.Command {
	var event string
	cmd := &cobra.Command{
		Use:           "sticky",
		Short:         "Re-attach sticky rule bodies for a UserPromptSubmit payload read from stdin",
		Args:          cobra.NoArgs,
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			fireStickyRules(event, cmd.InOrStdin(), cmd.OutOrStdout(), cmd.ErrOrStderr())
			// REQ-STICKYRULE-FIRE-03: the runtime is advisory and must exit zero
			// on every path. A returned error becomes a non-zero exit status, and
			// on UserPromptSubmit that erases the prompt the user just typed.
			return nil
		},
	}
	cmd.Flags().StringVar(&event, "event", rulecond.EventUserPromptSubmit,
		"Hook event name the stdin payload belongs to")
	return cmd
}

// fireStickyRules resolves the project root, the effective cadence, and the
// manifest location, then delegates to the sticky runtime.
//
// REQ-STICKYRULE-FIRE-09: no environment variable, command flag, or field of the
// stdin payload may redirect where the manifest is read from. The root is
// derived only from the process working directory.
//
// @AX:ANCHOR [AUTO] @AX:SPEC: SPEC-STICKYRULE-001: the process-exit barrier at the command boundary — everything StickyFire's own recover cannot see (root resolution, config load, cobra plumbing) runs inside this one.
// @AX:REASON: REQ-STICKYRULE-FIRE-11 is an enforced property, not an assertion: an unrecovered Go panic exits with status 2, which is exactly the status that discards the user's prompt on this event.
func fireStickyRules(event string, stdin io.Reader, stdout, stderr io.Writer) {
	defer func() {
		// Nothing is written to stdout before StickyFire, and StickyFire buffers
		// its payload and writes it once, so recovering here can leave no
		// half-written hook payload behind.
		_ = recover()
	}()

	cwd, err := os.Getwd()
	if err != nil {
		// An unreadable working directory is the same observable condition as a
		// missing ancestor: no root could be resolved from it.
		reportUnresolvedRoot(stderr, unresolvedRootLine)
		return
	}
	root, ok := resolveStickyRoot(cwd)
	if !ok {
		reportUnresolvedRoot(stderr, unresolvedRootLine)
		return
	}
	// Any residual error stays swallowed. StickyFire already contracts to return
	// nil, and discarding it here keeps that contract from being one refactor
	// away from a non-zero exit.
	cadence, lang, disk, diskOK := stickySettings(root)
	opts := rulecond.StickyOptions{Language: lang}
	if diskOK {
		opts.Alert = stickyDiskAlert(root, disk)
	}
	opts.Alert = joinStickyAlerts(opts.Alert, stickyStaleSurfaceAlert(root))
	// The payload is read once here, for its session id, and handed on: the
	// runtime reads the same bytes under the same bound.
	payload, _ := io.ReadAll(io.LimitReader(stdin, stickyPayloadBytes))
	stamp, notice, late := ruleVersionNotes(sessionIDOf(payload), cwd, root)
	opts.Stamp, opts.Late = stamp, late
	opts.Alert = joinStickyAlerts(notice, opts.Alert)
	_ = rulecond.StickyFireWithOptions(root, event, cadence, opts, bytes.NewReader(payload), stdout, stderr)
}

// resolveStickyRoot walks up from start to the nearest ancestor holding a
// `.claude` directory or a regular autopus.yaml (REQ-STICKYRULE-FIRE-12).
//
// The walk is the shared one, so the sticky runtime inherits its trust
// decisions unchanged: it refuses `~/.claude` as a project root, because that
// directory exists on most Claude Code installs and accepting it would anchor
// the sticky surface outside any checkout, and it rejects a symlinked marker,
// because a cloned repository can ship `.claude` as a symlink. The config
// fallback keeps a project whose harness is configured but not yet generated
// resolvable instead of reporting an unresolved root at every prompt.
func resolveStickyRoot(start string) (string, bool) {
	return resolveRootWithMarkers(start, stickyRootMarkers)
}

// stickySettings reads the configured prompt cadence, language values, and
// disk budget for the resolved project. diskOK is false when the config did
// not load: the disk alert is then dropped rather than judged against a
// default floor (SPEC-DISK-002 REQ-DISK2-ALERT-02).
//
// A config that fails to load resolves to the shipped default cadence and no
// language values rather than to an error: this runs before every user turn
// under the exit-zero contract, so a malformed autopus.yaml must degrade to the
// default cadence instead of suppressing the rules the SPEC exists to keep
// present. Returning the unset value leaves the default itself stated once, in
// ResolveStickyCadence.
func stickySettings(root string) (int, rulecond.StickyLanguage, config.DiskEffective, bool) {
	// LoadPreview, not Load: a hook that runs before every prompt must not
	// rewrite the project's autopus.yaml as a side effect.
	cfg, err := config.LoadPreview(root)
	if err != nil {
		return 0, rulecond.StickyLanguage{}, config.DiskEffective{}, false
	}
	return config.StickyCadence(cfg), rulecond.StickyLanguage{
		Comments:    cfg.Language.Comments,
		Commits:     cfg.Language.Commits,
		AIResponses: cfg.Language.AIResponses,
	}, cfg.Disk.Effective(), true
}
