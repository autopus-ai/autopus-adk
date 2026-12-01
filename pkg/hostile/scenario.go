package hostile

import (
	"context"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/insajin/autopus-adk/pkg/verifygate"
)

// Scenario names, in the order they run. Normal is the reference.
const (
	Normal         = "normal"
	ShallowClone   = "shallow-clone"
	LinkedWorktree = "linked-worktree"
	SymlinkPath    = "symlink-path"
	NoGH           = "no-gh-on-path"
	IsolatedHome   = "isolated-home"
	Offline        = "offline"
)

// Scenarios lists every scenario name.
var Scenarios = []string{Normal, ShallowClone, LinkedWorktree, SymlinkPath, NoGH, IsolatedHome, Offline}

// scenario is where and with what environment a command runs.
type scenario struct {
	name string
	dir  string
	env  []string
}

// setupTimeout bounds one git clone or worktree add.
const setupTimeout = 2 * time.Minute

// setup prepares every scenario under scratch. A scenario that cannot be
// prepared is returned in skipped with the reason, not run.
func setup(ctx context.Context, root, scratch string) (out []scenario, skipped map[string]string) {
	skipped = map[string]string{}
	base := os.Environ()
	out = append(out, scenario{Normal, root, base})
	shallow := filepath.Join(scratch, "shallow")
	if err := git(ctx, scratch, "clone", "-q", "--depth", "1", fileURL(root), shallow); err != nil {
		skipped[ShallowClone] = err.Error()
	} else {
		out = append(out, scenario{ShallowClone, shallow, base})
	}
	full, linked := filepath.Join(scratch, "full"), filepath.Join(scratch, "linked")
	// The worktree hangs off a private clone, so the user's repository
	// gets no worktree entry.
	if err := git(ctx, scratch, "clone", "-q", fileURL(root), full); err != nil {
		skipped[LinkedWorktree] = err.Error()
	} else if err := git(ctx, full, "worktree", "add", "-q", "--detach", linked, "HEAD"); err != nil {
		skipped[LinkedWorktree] = err.Error()
	} else {
		out = append(out, scenario{LinkedWorktree, linked, base})
	}
	link := filepath.Join(scratch, "link")
	if err := os.Symlink(root, link); err != nil {
		skipped[SymlinkPath] = err.Error()
	} else {
		out = append(out, scenario{SymlinkPath, link, setEnv(base, "PWD", link)})
	}
	if pathDir, err := shadowPath(filepath.Join(scratch, "path"), os.Getenv("PATH")); err != nil {
		skipped[NoGH] = err.Error()
	} else {
		out = append(out, scenario{NoGH, root, setEnv(base, "PATH", pathDir)})
	}
	home := filepath.Join(scratch, "home")
	if err := os.MkdirAll(home, 0o700); err != nil {
		skipped[IsolatedHome] = err.Error()
	} else {
		env := setEnv(setEnv(base, "HOME", home), "USERPROFILE", home)
		// Every XDG base directory falls back to HOME once unset.
		env = slices.DeleteFunc(env, func(kv string) bool {
			k, _, _ := strings.Cut(kv, "=")
			return strings.HasPrefix(k, "XDG_") && strings.HasSuffix(k, "_HOME")
		})
		out = append(out, scenario{IsolatedHome, root, env})
	}
	// Every proxy variable, in both letter cases, points at a closed port;
	// NO_PROXY is dropped so no host bypasses it.
	proxy := "http://" + closedAddr()
	env := base
	for _, scheme := range []string{"http", "https", "all"} {
		env = setEnv(setEnv(env, scheme+"_proxy", proxy), strings.ToUpper(scheme)+"_PROXY", proxy)
	}
	env = unsetEnv(unsetEnv(env, "NO_PROXY"), "no_proxy")
	out = append(out, scenario{Offline, root, env})
	return out, skipped
}

func git(ctx context.Context, dir string, args ...string) error {
	res, err := verifygate.RunCaptured(ctx, verifygate.Step{Name: "git", Argv: append([]string{"git"}, args...), Dir: dir}, nil, setupTimeout)
	if err == nil && (res.Exit != 0 || res.TimedOut) {
		err = fmt.Errorf("git %s: %s", args[0], firstLine(strings.TrimSpace(string(res.Output))))
	}
	return err
}

func fileURL(p string) string {
	p = filepath.ToSlash(p)
	if !strings.HasPrefix(p, "/") {
		p = "/" + p // C:/x on Windows
	}
	return "file://" + p
}

// hiddenTools are left out of the shadow PATH: the GitHub CLI and the git
// extensions people install beside git, never git itself.
func hidden(name string) bool {
	base := strings.TrimSuffix(name, ".exe")
	return base == "gh" || (strings.HasPrefix(base, "git-") && base != "git-upload-pack" && base != "git-receive-pack")
}

// shadowPath makes dir hold a link to the first executable of each name
// on pathList except the hidden ones, and returns dir as the new PATH.
func shadowPath(dir, pathList string) (string, error) {
	if runtime.GOOS == "windows" {
		return "", fmt.Errorf("not supported on Windows (links to executables need privileges)")
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	seen := map[string]bool{}
	for _, d := range filepath.SplitList(pathList) {
		entries, err := os.ReadDir(d)
		if err != nil {
			continue
		}
		for _, e := range entries {
			name := e.Name()
			if seen[name] || hidden(name) || e.IsDir() {
				continue
			}
			seen[name] = true
			_ = os.Symlink(filepath.Join(d, name), filepath.Join(dir, name))
		}
	}
	return dir, nil
}

// closedAddr is a loopback address nothing listens on.
func closedAddr() string {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "127.0.0.1:9"
	}
	addr := l.Addr().String()
	_ = l.Close()
	return addr
}

func setEnv(env []string, key, value string) []string {
	return append(unsetEnv(env, key), key+"="+value)
}

func unsetEnv(env []string, key string) []string {
	out := make([]string, 0, len(env))
	for _, kv := range env {
		if !strings.HasPrefix(kv, key+"=") {
			out = append(out, kv)
		}
	}
	return out
}

func firstLine(s string) string {
	line, _, _ := strings.Cut(s, "\n")
	return line
}
