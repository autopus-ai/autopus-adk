package workstate

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/insajin/autopus-adk/pkg/adapter"
	"github.com/insajin/autopus-adk/pkg/harnessfb"
	"github.com/insajin/autopus-adk/pkg/orchestra"
	"github.com/insajin/autopus-adk/pkg/qa/agentexec"
	"github.com/insajin/autopus-adk/pkg/telemetry"
)

func canonicalAgent(name string) string {
	switch name {
	case "agy", "gemini", "antigravity-cli", "antigravity":
		return "agy"
	default:
		return name
	}
}

// The agy headless permission policy can be widened by user settings. Give
// this runner a disposable copy, with no Git metadata or runtime state.
func agyRunner(r agentexec.Runner, u *telemetry.UsageInput) agentexec.Runner {
	run := r.Exec
	r.Exec = func(ctx context.Context, args []string, dir, stdin string) (string, string, int, error) {
		if len(args) != 2 || args[0] != "agy" || !strings.HasPrefix(args[1], "-p=") {
			return "", "", 1, errors.New("unexpected agy command")
		}
		scratch, err := os.MkdirTemp("", "autopus-agy-")
		if err != nil {
			return "", "", 1, err
		}
		// autopus:allow unsafe-write Only the private temporary copy created above.
		defer func() { _ = os.RemoveAll(scratch) }()
		if err := copyAgyInputs(ctx, dir, scratch); err != nil {
			return "", "", 1, err
		}
		argv := []string{"agy", "--sandbox", "--disable-slash-commands", "--output-format", "stream-json", args[1]}
		raw, stderr, code, err := run(ctx, argv, scratch, stdin)
		answer, diagnostic, denied := orchestra.ReadAgyTurn(raw, u)
		if denied || strings.Contains(stderr, "auto-denied") {
			return "", "permission denied", 1, errors.New("agy denied a requested action")
		}
		if diagnostic != "" {
			if code == 0 {
				code = 1
			}
			return "", stderr + "\n" + diagnostic, code, err
		}
		return answer, stderr, code, err
	}
	return r
}

func copyAgyInputs(ctx context.Context, dir, scratch string) error {
	cmd := exec.CommandContext(ctx, "git", "-C", dir, "ls-files", "-z", "--cached", "--others", "--exclude-standard")
	names, err := cmd.Output()
	if err != nil {
		return err
	}
	for name := range strings.SplitSeq(string(names), "\x00") {
		if err := ctx.Err(); err != nil {
			return err
		}
		if name == "" || excludeAgyInput(name) {
			continue
		}
		path, err := adapter.SafeWorkspacePath(dir, name)
		if err != nil {
			return err
		}
		info, err := os.Lstat(path)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			continue
		}
		body, err := harnessfb.ReadFile(dir, name)
		if err != nil {
			return err
		}
		if err := harnessfb.WritePrivateFile(scratch, name, body); err != nil {
			return err
		}
	}
	return nil
}

func excludeAgyInput(name string) bool {
	for _, part := range strings.Split(strings.ToLower(name), "/") {
		switch part {
		case ".git", ".agents", ".gemini", ".antigravity", ".mcp.json", ".npmrc", ".netrc", ".autopus":
			return true
		}
	}
	base := strings.ToLower(filepath.Base(name))
	return base == ".env" || strings.HasPrefix(base, ".env.") || strings.HasSuffix(base, ".pem") || strings.HasSuffix(base, ".key")
}
