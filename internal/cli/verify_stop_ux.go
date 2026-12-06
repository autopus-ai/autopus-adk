package cli

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/insajin/autopus-adk/pkg/config"
	"github.com/insajin/autopus-adk/pkg/uxfirst"
)

// uxMaxBlocks caps the UX blocks of one session: after them the session
// ends with a warning, so a person who chose to go on is never looped.
const uxMaxBlocks = 3

// uxStopHelp is the UX gate's part of `auto verify stop --help`.
const uxStopHelp = "A change that adds a screen file (or touches a started `auto ux` record's screens) without an approved " +
	"prototype, a waiver or an `autopus:ux-exempt <reason>` comment blocks the stop, at most 3 times a session " +
	"(ux.gate: block|warn|off; AUTOPUS_UX_STOP=off turns it off)."

// maxUXFilesShown keeps the block reason short.
const maxUXFilesShown = 8

// uxGateMode resolves ux.gate, with AUTOPUS_UX_STOP=off turning it off.
func uxGateMode(root string) (mode string, globs []string) {
	if strings.EqualFold(os.Getenv("AUTOPUS_UX_STOP"), "off") {
		return config.UXGateOff, nil
	}
	if cfg := nearestConfig(root); cfg != nil {
		globs, err := uxfirst.NormalizeGlobs(cfg.UX.ScreenGlobs)
		if err != nil {
			globs = cfg.UX.ScreenGlobs
		}
		return cfg.UX.GateMode(), globs
	}
	return config.UXGateBlock, nil
}

// uxGate blocks a change that adds a screen (or touches a started record's
// screens) without an approved prototype. It reads only the work tree and
// git: no network, no model.
func uxGate(ctx context.Context, in stopHookInput, root string, changed []string) (block *stopHookOutput, warning string) {
	mode, globs := uxGateMode(root)
	if mode == config.UXGateOff || writersPresent(in) || !uxfirst.MayApply(root, changed, globs) {
		return nil, ""
	}
	now := uxNow()
	v := uxfirst.Evaluate(root, changed, uxfirst.NewFiles(ctx, root, changed), globs, now)
	for _, ex := range v.Exempt {
		uxfirst.RecordEvents(root, uxfirst.Event(uxfirst.KindWaived, ex.File, "exempt:"+ex.File, now))
	}
	if len(v.Missing) == 0 {
		return nil, ""
	}
	for _, f := range v.Missing {
		uxfirst.RecordEvents(root, uxfirst.Event(uxfirst.KindBlock, f.File, in.SessionID+":"+f.File, now))
	}
	reason := describeUXMissing(v.Missing)
	if mode == config.UXGateWarn {
		return nil, "auto verify stop (ux.gate: warn): " + firstLine(reason)
	}
	n, _ := strconv.Atoi(readStopState(in.SessionID, "ux-blocks"))
	if n >= uxMaxBlocks {
		return nil, fmt.Sprintf("auto verify stop: still no approved prototype after %d UX blocks; ending anyway. %s", uxMaxBlocks, firstLine(reason))
	}
	writeStopState(in.SessionID, "ux-blocks", strconv.Itoa(n+1))
	return &stopHookOutput{Decision: "block", Reason: reason}, ""
}

func describeUXMissing(missing []uxfirst.Uncovered) string {
	var b strings.Builder
	b.WriteString("UX first: these screens have no approved prototype:\n")
	records := map[string]bool{}
	for i, f := range missing {
		if i == maxUXFilesShown {
			fmt.Fprintf(&b, "- and %d more\n", len(missing)-i)
			break
		}
		where := ""
		if f.Record != "" {
			where = " (record " + f.Record + ")"
			records[f.Record] = true
		}
		fmt.Fprintf(&b, "- %s%s: %s\n", f.File, where, f.Why)
	}
	b.WriteString("\nBefore implementing a new screen, design it with the person (ux-first skill):\n" +
		"1. `auto ux start <id> --flow \"<the user flow>\" --screen \"<glob of the new screen files>\"`\n" +
		"2. research at most 8 references and record each with `auto ux refs <id> --url ... --pattern ... --why ...`\n" +
		"3. write .autopus/ux/<id>/proto/index.html (at most 2 variants) with the tokens from `auto design context`\n" +
		"4. run `auto ux serve <id>` and give the person the URL: they leave notes and press Approve; " +
		"read notes with `auto ux notes <id>` and revise\n" +
		"You cannot approve it yourself. If this screen deliberately needs no prototype, ask the person, then run " +
		"`auto ux waive <id> --reason \"...\" --screen <glob>` or put `autopus:ux-exempt <reason>` in the new file's first lines. " +
		"Stop and hand the URL to the person instead of continuing the implementation.")
	return b.String()
}
