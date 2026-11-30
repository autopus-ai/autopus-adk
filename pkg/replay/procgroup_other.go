//go:build !unix

package replay

import "os/exec"

func ownGroup(*exec.Cmd) {}
