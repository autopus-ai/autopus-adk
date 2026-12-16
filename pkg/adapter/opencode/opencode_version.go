package opencode

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/insajin/autopus-adk/pkg/processprobe"
)

// Option customizes runtime-specific generation without changing project config.
type Option func(*Adapter)

// WithCLIVersion pins the version response for reproducible offline generation.
// Empty or unreadable versions retain the legacy V1 generation contract.
func WithCLIVersion(version string) Option {
	return func(a *Adapter) { a.pinnedVersion = &version }
}

var openCodeVersionPattern = regexp.MustCompile(`\bv?([0-9]+)\.[0-9]+\.[0-9]+\b`)

func probeVersion(ctx context.Context) string {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	output, err := processprobe.OutputLimited(exec.CommandContext(ctx, cliBinary, "--version"), 8192)
	if err != nil {
		return ""
	}
	return string(output)
}

// DriftVersion freezes the CLI input for both isolated doctor roots. If the
// probe fails, only the read-only comparison may infer the installed contract
// from the managed plugin. Updates still refuse to overwrite an unprobed V2.
func DriftVersion(ctx context.Context, dir string) string {
	version := probeVersion(ctx)
	if openCodeVersionPattern.MatchString(version) {
		return version
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return ""
	}
	defer func() { _ = root.Close() }()
	body, err := root.ReadFile(filepath.Join(".opencode", "plugins", "autopus-hooks.js"))
	if err == nil && isV2Plugin(string(body)) {
		return "2.0.0" // Select the V2 rendering contract, not an installed version.
	}
	return ""
}

func isV2Plugin(body string) bool {
	return strings.Contains(body, "Plugin.define") || strings.Contains(body, "// Autopus OpenCode V2 native plugin")
}

func (a *Adapter) runtimeMajor() int {
	a.versionOnce.Do(func() {
		version := ""
		if a.pinnedVersion != nil {
			version = *a.pinnedVersion
		} else {
			version = probeVersion(context.Background())
		}
		a.major = 1
		if match := openCodeVersionPattern.FindStringSubmatch(version); len(match) == 2 {
			if major, err := strconv.Atoi(match[1]); err == nil {
				a.major = major
				a.versionKnown = true
			}
		}
	})
	return a.major
}

func (a *Adapter) isV2() bool { return a.runtimeMajor() == 2 }

func (a *Adapter) validateRuntime() error {
	major := a.runtimeMajor()
	if !a.versionKnown {
		body, err := os.ReadFile(filepath.Join(a.root, ".opencode", "plugins", "autopus-hooks.js"))
		if err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("existing OpenCode plugin unreadable: %w", err)
		}
		if isV2Plugin(string(body)) {
			return fmt.Errorf("unknown OpenCode runtime: cannot replace existing V2 plugin")
		}
	}
	if major != 1 && major != 2 {
		return fmt.Errorf("unsupported OpenCode major version: %d", major)
	}
	return nil
}
