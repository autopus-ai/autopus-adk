package projctx

import (
	"bytes"
)

// FailureLog retains a bounded prefix plus diagnostic lines from later
// jobs. An early job can print megabytes before the next job even starts.
type FailureLog struct {
	data      bytes.Buffer
	line      []byte
	truncated bool
}

func (w *FailureLog) Write(p []byte) (int, error) {
	n := len(p)
	for len(p) > 0 {
		i := bytes.IndexByte(p, '\n')
		if i < 0 {
			i = len(p)
		} else {
			i++
		}
		if !w.truncated {
			end := min(i, 65536-len(w.line))
			w.line = append(w.line, p[:end]...)
			w.truncated = end < i
		}
		if p[i-1] == '\n' {
			w.flush()
		}
		p = p[i:]
	}
	return n, nil
}

func (w *FailureLog) flush() {
	line := w.line
	if w.data.Len() < ciLogBytes/2 || diagnostic(line) {
		if w.data.Len()+len(line)+1 <= ciLogBytes {
			w.data.Write(line)
			if len(line) > 0 && line[len(line)-1] != '\n' {
				w.data.WriteByte('\n')
			}
		}
	}
	w.line = w.line[:0]
	w.truncated = false
}

func diagnostic(line []byte) bool {
	return bytes.Contains(line, []byte("--- FAIL:")) || bytes.Contains(line, []byte("FAIL\t")) || bytes.Contains(line, []byte("##[error]")) || testTimer.Match(line) || jobTimeout.Match(line)
}

func (w *FailureLog) Bytes() []byte { w.flush(); return w.data.Bytes() }
