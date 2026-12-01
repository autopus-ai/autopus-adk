package hostile

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"
)

func setEnv(env []string, key, value string) []string {
	return append(unsetEnv(env, key), key+"="+value)
}

func unsetEnv(env []string, key string) []string {
	return slices.DeleteFunc(slices.Clone(env), func(kv string) bool { return strings.HasPrefix(kv, key+"=") })
}

func envValue(env []string, key string) string {
	for i := len(env) - 1; i >= 0; i-- {
		if v, ok := strings.CutPrefix(env[i], key+"="); ok {
			return v
		}
	}
	return ""
}

// homeScoped reports whether a variable points a tool at a directory of
// its own under the user's home (CODEX_HOME, CLAUDE_CONFIG_DIR,
// XDG_CONFIG_HOME, an ORCA_* setting, ...). With HOME isolated they must
// go too, or the tool still reads and writes the real one.
func homeScoped(key string) bool {
	return strings.HasSuffix(key, "_HOME") || strings.HasSuffix(key, "_CONFIG_DIR") ||
		strings.HasSuffix(key, "_CONFIG_HOME") || strings.HasPrefix(key, "ORCA_")
}

// isolatedEnv is base with HOME (and USERPROFILE) at home, TMPDIR at tmp,
// and every home-scoped variable removed so tools fall back to that HOME.
// The Go toolchain variables (GOROOT, GOPATH, GOCACHE, ...) stay: they
// hold caches, not user data.
func isolatedEnv(base []string, home, tmp string) []string {
	env := slices.DeleteFunc(slices.Clone(base), func(kv string) bool {
		k, _, _ := strings.Cut(kv, "=")
		return homeScoped(k) && !strings.HasPrefix(k, "GO")
	})
	return setEnv(setEnv(setEnv(env, "HOME", home), "USERPROFILE", home), "TMPDIR", tmp)
}

// hidden are the tools left out of the shadow PATH: the GitHub CLI and the
// git extensions people install beside git, never git itself.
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

// proxyEnv points every proxy variable, in both letter cases, at a closed
// port and drops NO_PROXY so no host bypasses it.
func proxyEnv(env []string) []string {
	proxy := "http://" + closedAddr()
	for _, scheme := range []string{"http", "https", "all"} {
		env = setEnv(setEnv(env, scheme+"_proxy", proxy), strings.ToUpper(scheme)+"_PROXY", proxy)
	}
	return unsetEnv(unsetEnv(env, "NO_PROXY"), "no_proxy")
}

// sandboxProfile denies every network operation to the process tree.
const sandboxProfile = "(version 1)(allow default)(deny network*)"

// offlineWrap is the command prefix that cuts the network off, and what it
// covers: sandbox-exec on macOS, a new network namespace (unshare -rn) on
// Linux, each used only when a probe shows it works here. Without either,
// only the proxy variables are set, and raw TCP and DNS still reach the
// network; the mode says so.
func offlineWrap(ctx context.Context) (prefix []string, mode string) {
	candidates := map[string][]string{
		"darwin": {"sandbox-exec", "-p", sandboxProfile},
		"linux":  {"unshare", "-rn"},
	}
	if p, ok := candidates[runtime.GOOS]; ok {
		if probe(ctx, append(slices.Clone(p), "true")) {
			return p, "network denied (" + p[0] + ") and proxy variables at a closed port"
		}
	}
	return nil, "proxy variables at a closed port only: raw TCP and DNS still reach the network"
}

func probe(ctx context.Context, argv []string) bool {
	if _, err := exec.LookPath(argv[0]); err != nil {
		return false
	}
	cctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	return exec.CommandContext(cctx, argv[0], argv[1:]...).Run() == nil
}
