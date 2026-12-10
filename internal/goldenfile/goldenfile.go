// Package goldenfile is the one way this repository's golden tests compare
// output with a recorded file and record it again.
//
// Every golden test re-records with the same switch, so one command updates
// them all: `UPDATE_GOLDEN=1 go test -tags e2e ./...` (or `make golden`). A per-package
// `-update` flag cannot do that, because `go test ./... -update` fails in
// every package that does not define the flag. CI only compares: a run with
// CI set refuses to record and fails the test instead. A recording writes a
// file only when its bytes changed, so the diff to review is exactly what
// moved.
package goldenfile

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// Env is the environment variable that makes golden tests record.
const Env = "UPDATE_GOLDEN"

// ciAtStart is CI as the test binary started. A test that clears CI for the
// code under test (t.Setenv("CI", "")) must not turn a CI run into one that
// records, so the refusal never reads CI later.
var ciAtStart = os.Getenv("CI")

// Updating reports whether this run records goldens instead of comparing:
// UPDATE_GOLDEN=1, or a deprecated per-test switch passed in aliases (kept so
// existing commands still work). A run under CI that asks to record fails
// the test and reports false: CI compares only.
func Updating(t testing.TB, aliases ...bool) bool {
	t.Helper()
	on := truthy(os.Getenv(Env))
	for _, a := range aliases {
		on = on || a
	}
	if on && inCI() {
		t.Fatalf("goldenfile: refusing to record golden files under CI (CI=%q); record locally with %s=1 and commit the diff",
			ciAtStart, Env)
		return false
	}
	return on
}

// Write records got at path when the file's bytes differ, creating the
// parent directory, and reports whether it wrote. A file whose bytes are
// already got is left untouched, mode and modification time included.
func Write(t testing.TB, path string, got []byte) bool {
	t.Helper()
	if old, err := os.ReadFile(path); err == nil && bytes.Equal(old, got) {
		return false
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("goldenfile: %v", err)
		return false
	}
	// autopus:allow unsafe-write test-only recorder of golden files a person reviews in the diff
	if err := os.WriteFile(path, got, 0o644); err != nil {
		t.Fatalf("goldenfile: %v", err)
		return false
	}
	t.Logf("goldenfile: recorded %s", path)
	return true
}

// Assert compares got with the golden file at path. When the run records
// (see Updating), it first writes got there if it changed.
func Assert(t testing.TB, path string, got []byte, aliases ...bool) {
	t.Helper()
	if Updating(t, aliases...) {
		Write(t, path, got)
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("goldenfile: missing golden %s (%v); record it with %s=1", path, err, Env)
		return
	}
	assert.Equal(t, string(want), string(got), "golden %s differs; if the change is intended, record it with %s=1 and review the diff", path, Env)
}

func truthy(v string) bool {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "1", "true", "yes":
		return true
	}
	return false
}

// inCI follows the CI variable that GitHub Actions, GitLab and most other
// services set, as the test binary started; an explicit false or 0 does not
// count.
func inCI() bool {
	v := strings.ToLower(strings.TrimSpace(ciAtStart))
	return v != "" && v != "false" && v != "0"
}
