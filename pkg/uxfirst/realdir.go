package uxfirst

import (
	"fmt"
	"os"
	"strings"
)

// realDir checks every component of the slash-separated dir inside r with
// Lstat: each must be a real directory, never a link. os.Root follows links
// that stay inside the root, so a committed `refs -> ../../..` would
// otherwise let any project image pass as a reference screenshot. A missing component is reported as
// os.ErrNotExist.
func realDir(r *os.Root, dir string) error {
	cur := ""
	for _, part := range strings.Split(dir, "/") {
		if part == "" || part == "." {
			continue
		}
		if cur == "" {
			cur = part
		} else {
			cur += "/" + part
		}
		info, err := r.Lstat(cur)
		if err != nil {
			return err
		}
		if !info.IsDir() {
			return fmt.Errorf("%s is not a real directory (a link is not followed)", cur)
		}
	}
	return nil
}
