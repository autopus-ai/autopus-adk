package cli

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"io"
	"math"
	"os"
	"strconv"
	"time"

	"github.com/insajin/autopus-adk/pkg/privatedir"
)

// rewakeWokeTail bounds how much of the transcript written since the stop
// one poll reads.
const rewakeWokeTail = 8 << 20

// rewakeTranscript is the session transcript, its size when the wait began,
// and the time of the stop.
type rewakeTranscript struct {
	path  string
	size  int64
	since time.Time
}

func transcriptMark(path string, since time.Time) rewakeTranscript {
	at := rewakeTranscript{path: path, size: -1, since: since}
	if info, err := os.Stat(path); err == nil {
		at.size = info.Size()
	}
	return at
}

// rewakeWait is what one wait watches: the session's own work (own, due
// after the wait) and its stalled teammates (team, checked from teamAfter on).
type rewakeWait struct {
	own       bool
	after     time.Duration
	team      func(now time.Time) bool
	teamAfter time.Duration
}

// waitRewake waits until the session's own work is due and the session is
// idle, or a teammate is due while the session is idle, and reports which
// one fired. It reports ok false as soon as a newer stop owns the marker or
// it is gone, when the session woke up (a prompt, a task notification or a
// reply was written to the transcript after the stop), and at the hard stop.
func waitRewake(session, nonce string, transcript rewakeTranscript, w rewakeWait, clock rewakeClock) (byTeam, ok bool) {
	start := clock.now()
	hard := start.Add(rewakeHardStop)
	ownDue, teamDue := start.Add(w.after), start.Add(w.teamAfter)
	poll := rewakePollMax
	if w.own {
		poll = min(max(w.after/10, time.Second), rewakePollMax)
	}
	for {
		if mark, err := privatedir.ReadFile(inflightDir, session+".rewake"); err != nil || string(mark) != nonce {
			return false, false
		}
		if transcriptWoke(transcript) {
			return false, false
		}
		now := clock.now()
		if w.own && !now.Before(ownDue) {
			if !transcriptActive(transcript.path, now) {
				return false, true
			}
			ownDue = earlier(now.Add(rewakeActiveWindow), hard)
		}
		if w.team != nil && !now.Before(teamDue) {
			if !transcriptActive(transcript.path, now) && w.team(now) {
				return true, true
			}
			teamDue = now.Add(rewakeTeamPoll)
		}
		if !now.Before(hard) {
			return false, false
		}
		next := hard
		if w.own {
			next = earlier(next, ownDue)
		}
		if w.team != nil {
			next = earlier(next, teamDue)
		}
		clock.sleep(max(min(poll, next.Sub(now)), time.Millisecond))
	}
}

func earlier(a, b time.Time) time.Time {
	if b.Before(a) {
		return b
	}
	return a
}

// transcriptWoke reports whether the main session wrote a user or assistant
// entry after the stop: something woke it, and its next stop decides again.
// A long foreground tool call writes nothing for many minutes, so the
// modification time alone cannot tell that the session is working. Hook
// attachments and system entries do not count, nor does an entry stamped
// before the stop: Claude Code writes its transcript in batches every 100
// ms, so the turn's own last reply often lands after the hook measured the
// file, and counting it ended such waits at their first poll (#482). An
// entry without a readable timestamp counts. A transcript that shrank or
// cannot be read counts as woken, which ends the wait without a wake.
func transcriptWoke(at rewakeTranscript) bool {
	if at.size < 0 {
		return false
	}
	f, err := os.Open(at.path)
	if err != nil {
		return true
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || info.Size() < at.size {
		return true
	}
	from := max(at.size, info.Size()-rewakeWokeTail)
	data, err := io.ReadAll(io.NewSectionReader(f, from, info.Size()-from))
	if err != nil {
		return true
	}
	for _, line := range bytes.Split(data, []byte("\n")) {
		var entry struct {
			Type        string `json:"type"`
			IsSidechain bool   `json:"isSidechain"`
			Timestamp   string `json:"timestamp"`
		}
		if json.Unmarshal(line, &entry) != nil || entry.IsSidechain || (entry.Type != "user" && entry.Type != "assistant") {
			continue
		}
		if stamp, err := time.Parse(time.RFC3339Nano, entry.Timestamp); err == nil && stamp.Before(at.since) {
			continue
		}
		return true
	}
	return false
}

// transcriptActive reports whether the transcript changed within the active
// window before now.
func transcriptActive(path string, now time.Time) bool {
	info, err := os.Stat(path)
	return err == nil && now.Sub(info.ModTime()) < rewakeActiveWindow
}

// rewakeAfter reads the wait from AUTOPUS_REWAKE_AFTER (a duration) or
// AUTOPUS_REWAKE_MINUTES, capped below the hook timeout.
func rewakeAfter() time.Duration {
	after := rewakeDefaultAfter
	if d, err := time.ParseDuration(os.Getenv("AUTOPUS_REWAKE_AFTER")); err == nil && d > 0 {
		after = d
	} else if m, err := strconv.ParseFloat(os.Getenv("AUTOPUS_REWAKE_MINUTES"), 64); err == nil && m > 0 && !math.IsNaN(m) {
		// Clamped before the conversion: a float beyond int64 converts to
		// a negative duration on amd64.
		after = time.Duration(math.Min(m, rewakeMaxAfter.Minutes()) * float64(time.Minute))
	}
	return min(after, rewakeMaxAfter)
}

func rewakeNonce() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return ""
	}
	return hex.EncodeToString(b)
}
