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
const uxStopHelp = "A change that adds or largely rewrites a screen file (or touches a started `auto ux` record's screens) without " +
	"references to real product UI, a waiver or an `autopus:ux-exempt <reason>` comment blocks the stop, at most 3 times a session " +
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

// uxGate blocks a change that adds or largely rewrites a screen (or touches a
// started record's screens) without references to real product UI. It reads only the work tree and
// git: no network, no model.
func uxGate(ctx context.Context, in stopHookInput, root string, changed []string) (block *stopHookOutput, warning string) {
	mode, globs := uxGateMode(root)
	if mode == config.UXGateOff || writersPresent(in) || !uxfirst.MayApply(root, changed, globs) {
		return nil, ""
	}
	now := uxNow()
	v := uxfirst.Evaluate(root, changed, uxfirst.NewFiles(ctx, root, changed), uxfirst.Rewritten(ctx, root, changed), globs)
	for _, ex := range v.Exempt {
		uxfirst.RecordEvents(root, uxfirst.Event(uxfirst.KindWaived, ex.File, "exempt:"+ex.File, now))
	}
	if len(v.Missing) == 0 {
		return nil, ""
	}
	for _, f := range v.Missing {
		uxfirst.RecordEvents(root, uxfirst.Event(uxfirst.KindBlock, f.File, in.SessionID+":"+f.File, now))
	}
	if mode == config.UXGateWarn {
		return nil, "auto verify stop (ux.gate: warn): " + uxMissingLine(v.Missing)
	}
	n, _ := strconv.Atoi(readStopState(in.SessionID, "ux-blocks"))
	if n >= uxMaxBlocks {
		return nil, fmt.Sprintf("auto verify stop: screens still have no references after %d UX blocks; ending anyway. %s", uxMaxBlocks, uxMissingLine(v.Missing))
	}
	writeStopState(in.SessionID, "ux-blocks", strconv.Itoa(n+1))
	return &stopHookOutput{Decision: "block", Reason: describeUXMissing(v.Missing)}, ""
}

// uxMissingLine names the screens in one line, for the messages that do not
// block.
func uxMissingLine(missing []uxfirst.Uncovered) string {
	var parts []string
	for i, f := range missing {
		if i == maxUXFilesShown {
			parts = append(parts, fmt.Sprintf("and %d more", len(missing)-i))
			break
		}
		parts = append(parts, f.File+" ("+f.Why+")")
	}
	return fmt.Sprintf("Screens need %d product references each: %s", uxfirst.MinRefs, strings.Join(parts, ", "))
}

func describeUXMissing(missing []uxfirst.Uncovered) string {
	var b strings.Builder
	b.WriteString("UX first: these screens were designed without references to real product UI:\n")
	for i, f := range missing {
		if i == maxUXFilesShown {
			fmt.Fprintf(&b, "- and %d more\n", len(missing)-i)
			break
		}
		where := ""
		if f.Record != "" {
			where = " (record " + f.Record + ")"
		}
		fmt.Fprintf(&b, "- %s%s: %s\n", f.File, where, f.Why)
	}
	fmt.Fprintf(&b, "\nResearch them yourself now, without asking (ux-first skill):\n"+
		"1. `auto ux start <id> --flow \"<the user flow>\" --screen \"<glob of the screen files>\"`\n"+
		"2. look at real products that solve the same task, save a screenshot of each to .autopus/ux/<id>/refs/, open the images, and record at least "+
		"%d per screen (at most %d): `auto ux refs <id> --screen <glob> --kind product --url ... --screenshot <file> --observed ... --pattern ... --why ... --adaptation ...`\n"+
		"3. compare the screen with them and rework what falls short: a reference recorded without changing or confirming the design is worth nothing\n"+
		"4. show a screenshot of the result in the chat\n"+
		"If references make no sense for a screen (a spike, a mechanical move or reformat), record why: "+
		"`auto ux waive <id> --reason \"...\" --screen <glob>`, or `autopus:ux-exempt <reason>` in the file's first lines.", uxfirst.MinRefs, uxfirst.MaxRefs)
	return b.String()
}
