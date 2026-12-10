package debt

import (
	"strings"
	"testing"
	"time"
)

func TestLists_LongBraceLineIsLinear(t *testing.T) {
	// Linear means four times the line takes about four times as long; a
	// quadratic scan takes about sixteen. The fastest of three runs drops a
	// run the shared runner preempted.
	took := func(n int) time.Duration {
		return fastestOfThree(func() {
			lists("a.ts", []string{"const xs = [" + strings.Repeat(`{a: 1, b: 2}, `, n) + "]"})
		})
	}
	took(500) // warm up
	small, large := took(4000), took(16000)
	if large > 10*small+50*time.Millisecond {
		t.Fatalf("4x the line of objects took %v vs %v: not linear", large, small)
	}
}

// fastestOfThree times run three times and returns the shortest.
func fastestOfThree(run func()) time.Duration {
	best := time.Duration(1<<63 - 1)
	for range 3 {
		start := time.Now()
		run()
		if d := time.Since(start); d < best {
			best = d
		}
	}
	return best
}
