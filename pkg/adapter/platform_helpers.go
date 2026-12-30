package adapter

import (
	"context"
	"os/exec"
)

// HookCLI describes a hook-capable platform named after its CLI binary.
type HookCLI struct {
	binary  string
	version string
}

// NewHookCLI binds an adapter version to its native CLI.
func NewHookCLI(binary, version string) HookCLI {
	return HookCLI{binary: binary, version: version}
}

func (c HookCLI) Name() string                         { return c.binary }
func (c HookCLI) CLIBinary() string                    { return c.binary }
func (c HookCLI) Version() string                      { return c.version }
func (c HookCLI) SupportsHooks() bool                  { return true }
func (c HookCLI) Detect(context.Context) (bool, error) { return DetectBinary(c.binary) }

// DetectBinary reports whether a platform CLI binary is installed on PATH.
// A missing binary is a negative answer, not an error.
func DetectBinary(binary string) (bool, error) {
	_, err := exec.LookPath(binary)
	return err == nil, nil
}

// ApplyOptions applies each non-nil functional option to target in order.
func ApplyOptions[T any, O ~func(*T)](target *T, options []O) {
	for _, option := range options {
		if option != nil {
			option(target)
		}
	}
}

// JSONStringSlice converts a decoded JSON array ([]any) to its string items,
// dropping non-strings; any other value yields nil.
func JSONStringSlice(v any) []string {
	arr, ok := v.([]any)
	if !ok {
		return nil
	}
	out := make([]string, 0, len(arr))
	for _, item := range arr {
		if s, ok := item.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

// MergeUnique appends the items of add to a copy of base, skipping values
// already present, so order is base first and then add's new values.
func MergeUnique(base, add []string) []string {
	seen := make(map[string]bool, len(base))
	for _, s := range base {
		seen[s] = true
	}
	result := append([]string{}, base...)
	for _, s := range add {
		if !seen[s] {
			result = append(result, s)
			seen[s] = true
		}
	}
	return result
}
