// Package security provides security policy types and validation for worker task execution.
package security

import (
	"regexp"
	"strings"
)

// SecurityPolicy defines extended security constraints for task execution.
// This extends the basic a2a.SecurityPolicy with command validation and directory restrictions.
//
// What the legacy `auto worker` loop enforces: TimeoutSec bounds a task's
// execution, and a Codex task runs in Codex's own OS sandbox. A Claude task
// runs with permission prompts bypassed and no tool-call hook, so
// AllowedCommands, DeniedPatterns, and AllowedDirs are checked only when
// ValidateCommand is called, for example by `auto worker validate`; they do
// not confine the tools a provider runs. The A2A cache does not carry those
// fields either, so a cached policy holds no command allowlist.
type SecurityPolicy struct {
	AllowNetwork    bool     `json:"allow_network"`
	AllowFS         bool     `json:"allow_fs"`
	AllowedPaths    []string `json:"allowed_paths,omitempty"`
	AllowedCommands []string `json:"allowed_commands,omitempty"`
	DeniedPatterns  []string `json:"denied_patterns,omitempty"`
	AllowedDirs     []string `json:"allowed_dirs,omitempty"`
	TimeoutSec      int      `json:"timeout_sec,omitempty"`
}

// normalizeForValidation strips null bytes and trims whitespace from a command.
func normalizeForValidation(cmd string) string {
	cmd = strings.ReplaceAll(cmd, "\x00", "")
	return strings.TrimSpace(cmd)
}

// ValidateCommand checks whether a command is permitted under this policy.
// Returns (true, "") if allowed, or (false, reason) if denied.
// Fail-closed: empty AllowedCommands means deny all.
func (p *SecurityPolicy) ValidateCommand(command, workDir string) (bool, string) {
	command, ok, reason := p.screenCommand(command, "invalid denied pattern: ")
	if !ok {
		return false, reason
	}
	return p.checkAllowed(command, workDir)
}

// screenCommand applies the fail-closed checks every validator starts with:
// an empty allow list denies everything, the command is normalized BEFORE any
// pattern matching (so null bytes cannot bypass it), and a denied pattern
// takes precedence over the allow lists. A denied pattern that does not
// compile denies with badPatternPrefix. It returns the normalized command.
func (p *SecurityPolicy) screenCommand(command, badPatternPrefix string) (string, bool, string) {
	if len(p.AllowedCommands) == 0 {
		return command, false, "no allowed commands configured (fail-closed)"
	}
	command = normalizeForValidation(command)
	for _, pattern := range p.DeniedPatterns {
		re, err := regexp.Compile(pattern)
		if err != nil {
			return command, false, badPatternPrefix + pattern
		}
		if re.MatchString(command) {
			return command, false, "command matches denied pattern: " + pattern
		}
	}
	return command, true, ""
}

// checkAllowed applies the allow lists after the denied patterns passed: the
// command must be listed, and a non-empty workDir must sit inside a listed
// directory when any are configured.
func (p *SecurityPolicy) checkAllowed(command, workDir string) (bool, string) {
	if !p.commandListed(command) {
		return false, "command not in allowed list"
	}
	if len(p.AllowedDirs) > 0 && workDir != "" && !p.workDirListed(workDir) {
		return false, "working directory not in allowed list"
	}
	return true, ""
}

// commandListed reports a word-boundary match against AllowedCommands.
// Supports both "go " (trailing space) and "go" (no trailing space) conventions.
func (p *SecurityPolicy) commandListed(command string) bool {
	for _, allowed := range p.AllowedCommands {
		trimmed := strings.TrimRight(allowed, " ")
		if command == trimmed || strings.HasPrefix(command, trimmed+" ") {
			return true
		}
	}
	return false
}

// workDirListed reports whether workDir is a listed directory or inside one.
func (p *SecurityPolicy) workDirListed(workDir string) bool {
	for _, dir := range p.AllowedDirs {
		if strings.HasPrefix(workDir, dir+"/") || workDir == dir {
			return true
		}
	}
	return false
}
