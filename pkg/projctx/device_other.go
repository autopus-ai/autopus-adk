//go:build !unix

package projctx

// sameDevice cannot tell filesystems apart here.
func sameDevice(a, b string) (same, ok bool) { return false, false }
