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

// rewakeTranscript is the session transcript and its size when the wait began.
type rewakeTranscript struct {
	path string
	size int64
}

func transcriptMark(path string) rewakeTranscript {
	at := rewakeTranscript{path: path, size: -1}
	if info, err := os.Stat(path); err == nil {
		at.size = info.Size()
	}
	return at
}

// waitRewake waits until after has passed, the session is idle and this
// wait still owns the session's marker. It reports false as soon as a newer
// stop owns the marker or it is gone, when the session woke up (a prompt,
// a task notification or a reply was written to the transcript after the
// stop), and when the hard stop comes first.
func waitRewake(session, nonce string, transcript rewakeTranscript, after time.Duration, clock rewakeClock) bool {
	start := clock.now()
	deadline, hard := start.Add(after), start.Add(rewakeHardStop)
	poll := min(max(after/10, time.Second), rewakePollMax)
	for {
		if mark, err := privatedir.ReadFile(inflightDir, session+".rewake"); err != nil || string(mark) != nonce {
			return false
		}
		if transcriptWoke(transcript) {
			return false
		}
		now := clock.now()
		if !now.Before(deadline) {
			if !transcriptActive(transcript.path, now) {
				return true
			}
			if !now.Before(hard) {
				return false
			}
			deadline = now.Add(rewakeActiveWindow)
			if deadline.After(hard) {
				deadline = hard
			}
			continue
		}
		clock.sleep(min(poll, deadline.Sub(now)))
	}
}

// transcriptWoke reports whether the main session wrote a user or assistant
// entry after the stop: something woke it, and its next stop decides again.
// A long foreground tool call writes nothing for many minutes, so the
// modification time alone cannot tell that the session is working. Hook
// attachments and system entries do not count. A transcript that shrank or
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
		}
		if json.Unmarshal(line, &entry) == nil && !entry.IsSidechain && (entry.Type == "user" || entry.Type == "assistant") {
			return true
		}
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
