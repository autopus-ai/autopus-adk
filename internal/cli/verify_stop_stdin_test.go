package cli

import (
	"bytes"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestVerifyStopStdin(t *testing.T) {
	// Use a real pipe and leave the writer open. The hook protocol is one
	// JSON object, not a stream that ends when its sender closes the pipe.
	for _, tc := range []struct {
		name, data string
	}{
		{"silent", ""},
		{"delayed", `{"session_id":"delayed","agent_id":"worker"}`},
		{"partial", `{"session_id":"incomplete"`},
		{"malformed", `{"session_id":!}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			isolateStop(t)
			t.Setenv("AUTOPUS_VERIFY_STOP", "off")
			r, w, err := os.Pipe()
			require.NoError(t, err)
			defer r.Close()
			defer w.Close()
			cmd := newVerifyStopCmd()
			cmd.SetIn(r)
			var out, notices bytes.Buffer
			cmd.SetOut(&out)
			cmd.SetErr(&notices)
			cmd.SetArgs([]string{})
			if tc.name == "delayed" {
				cmd.SetArgs([]string{"--subagent", "start"})
			}
			done := make(chan error, 1)
			go func() { done <- cmd.Execute() }()
			if tc.data != "" {
				time.Sleep(50 * time.Millisecond)
				_, err = w.WriteString(tc.data)
				require.NoError(t, err)
			}
			select {
			case err = <-done:
			case <-time.After(4 * time.Second):
				w.Close()
				<-done
				t.Fatal("verify stop waited for EOF on an open pipe")
			}
			if tc.name == "partial" || tc.name == "malformed" {
				require.ErrorContains(t, err, "stdin")
				return
			}
			require.NoError(t, err)
			require.JSONEq(t, "{}", out.String())
			if tc.name == "silent" {
				require.Contains(t, notices.String(), "stdin")
			} else {
				require.Empty(t, notices.String())
				require.Equal(t, 1, runningSubagents("delayed"))
			}
		})
	}
}
