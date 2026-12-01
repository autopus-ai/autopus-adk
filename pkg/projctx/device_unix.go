//go:build unix

package projctx

import (
	"os"
	"syscall"
)

// sameDevice reports whether two paths are on one filesystem; ok is false
// when either cannot be read.
func sameDevice(a, b string) (same, ok bool) {
	ia, err := os.Stat(a)
	if err != nil {
		return false, false
	}
	ib, err := os.Stat(b)
	if err != nil {
		return false, false
	}
	sa, okA := ia.Sys().(*syscall.Stat_t)
	sb, okB := ib.Sys().(*syscall.Stat_t)
	if !okA || !okB {
		return false, false
	}
	return sa.Dev == sb.Dev, true
}
