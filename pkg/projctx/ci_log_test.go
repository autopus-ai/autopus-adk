package projctx

import (
	"bytes"
	"testing"
)

func TestFailureLogReusesLineStorage(t *testing.T) {
	var w FailureLog
	for _, p := range []string{"a long first record\nshort\nx", "y\n", "final"} {
		if n, err := w.Write([]byte(p)); err != nil || n != len(p) {
			t.Fatalf("write: %d, %v", n, err)
		}
	}
	for range 2 {
		if got := string(w.Bytes()); got != "a long first record\nshort\nxy\nfinal\n" {
			t.Fatalf("records: %q", got)
		}
	}
}

func BenchmarkFailureLog(b *testing.B) {
	input := bytes.Repeat([]byte("ordinary line with no message...........................\n"), 40000)
	input = append(input, []byte("--- FAIL: TestLate (0.1s)\n")...)
	b.ReportAllocs()
	b.SetBytes(int64(len(input)))
	for b.Loop() {
		var w FailureLog
		for i := 0; i < len(input); i += 4093 {
			_, _ = w.Write(input[i:min(i+4093, len(input))])
		}
		out := w.Bytes()
		if len(out) > ciLogBytes || !bytes.HasPrefix(out, input[:ciLogBytes/2]) || !bytes.HasSuffix(out, []byte("--- FAIL: TestLate (0.1s)\n")) {
			b.Fatal("diagnostic loss")
		}
	}
}
