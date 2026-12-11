package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"time"

	"github.com/spf13/cobra"
)

// inflightStale is the age past which a record is not shown: a session that
// has not stopped for a day is not still working.
const inflightStale = 24 * time.Hour

func newStatuslineCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "statusline",
		Short: "Segments for the Claude Code statusline",
	}
	cmd.AddCommand(newStatuslineInflightCmd())
	return cmd
}

func newStatuslineInflightCmd() *cobra.Command {
	var session string
	cmd := &cobra.Command{
		Use:   "inflight",
		Short: "Print the background work still in flight at the session's last stop",
		Long: "Reads the Claude Code statusLine JSON on stdin (or takes --session) and prints one compact segment " +
			"naming the background tasks and scheduled wakeups the Stop hook recorded for the session, without a " +
			"trailing newline. Each task is checked on every draw: a turning glyph means one is confirmed working, " +
			"'⚠ N stalled' counts tasks that ended without their result being picked up or that wait on nothing, and " +
			"finished work and idle teammates are left out. Prints nothing when there is no record, the record is older than 24 hours, nothing is " +
			"in flight, or anything fails; it always exits 0. AUTOPUS_INFLIGHT=off turns it off.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			fmt.Fprint(cmd.OutOrStdout(), statuslineInflight(cmd.InOrStdin(), session, time.Now()))
			return nil
		},
	}
	cmd.Flags().StringVar(&session, "session", "", "Session id to show (default: session_id from the statusLine JSON on stdin)")
	return cmd
}

// statuslineInflight is the segment for the session, or "".
func statuslineInflight(stdin io.Reader, session string, now time.Time) string {
	if inflightOff() {
		return ""
	}
	var in struct {
		SessionID      string `json:"session_id"`
		Cwd            string `json:"cwd"`
		TranscriptPath string `json:"transcript_path"`
	}
	if session == "" {
		_ = json.NewDecoder(io.LimitReader(stdin, 1<<20)).Decode(&in)
		session = in.SessionID
	}
	rec := loadInflight(session)
	if rec == nil || now.Sub(rec.RecordedAt) > inflightStale {
		return ""
	}
	return inflightSegment(*rec, inflightStates(*rec, in.TranscriptPath, session, now), inflightKorean(in.Cwd), now)
}

// inflightStates checks each recorded task against the files on disk; past
// inflightProbeMax tasks the rest keep the recorded, unknown state.
func inflightStates(rec inflightRecord, transcript, session string, now time.Time) []inflightState {
	probe := newInflightProbe(transcript, session, now)
	for _, t := range rec.Tasks {
		if t.Type == "teammate" {
			probe.teammates = append(probe.teammates, t.Label)
		}
	}
	states := make([]inflightState, len(rec.Tasks))
	for i, t := range rec.Tasks {
		if i < inflightProbeMax {
			states[i] = probe.state(t)
		}
	}
	return states
}
